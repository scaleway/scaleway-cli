package core

import (
	"context"
	"fmt"
	"sort"
	"strings"

	"github.com/spf13/cobra"
)

func init() {
	// we disable cobra command sorting to position important commands at the top when looking at the usage.
	cobra.EnableCommandSorting = false
	cobra.AddTemplateFunc("orderCommands", orderCobraCommands)
	cobra.AddTemplateFunc("deprecatedSummary", deprecatedSummary)
	cobra.AddTemplateFunc("orderGroups", orderCobraGroups)
	cobra.AddTemplateFunc("getCommandsGroups", getCobraCommandsGroups)
}

// cobraBuilder will transform a []*Command to a valid Cobra root command.
// Cobra root command is a tree data struct. During the build process we
// use an index to attache leaf command to their parent.
type cobraBuilder struct {
	commands *Commands
	meta     *Meta

	// verbVariants collects every registered variant per verb key, so that
	// duplicate paths (e.g. instance server create in API v1 and v2alpha1)
	// can be dispatched at execution time instead of silently dropping one.
	verbVariants map[string][]*Command
}

// build creates the cobra root command.
func (b *cobraBuilder) build() *cobra.Command {
	groups := map[string]*cobra.Group{
		"available": {ID: "available", Title: "AVAILABLE"},
		"config":    {ID: "config", Title: "CONFIGURATION"},
		"utility":   {ID: "utility", Title: "UTILITY"},
	}

	commands := b.commands.GetAll()

	index := make(map[string]*cobra.Command, len(commands))
	commandsIndex := make(map[string]*Command, len(commands))
	verbVariants := make(map[string][]*Command, len(commands))

	rootCmd := &cobra.Command{
		Use: b.meta.BinaryName,

		// Do not display error with cobra, we handle it in bootstrap.
		SilenceErrors: true,

		// Do not display usage on error.
		SilenceUsage: true,
	}

	b.verbVariants = verbVariants

	// Disable autocomplete commands from Cobra we should study whether or not we could use instead of our own logic
	rootCmd.CompletionOptions.DisableDefaultCmd = true

	rootCmd.SetOut(b.meta.stdout)
	rootCmd.SetErr(b.meta.stderr)

	for _, cmd := range commands {
		// If namespace command has not yet been created. We create an empty cobra command to allow leaf to be attached.
		if _, namespaceExist := index[cmd.Namespace]; !namespaceExist {
			cobraCmd := &cobra.Command{Use: cmd.Namespace}
			index[cmd.Namespace] = cobraCmd
			commandsIndex[cmd.Namespace] = cmd
			rootCmd.AddCommand(cobraCmd)
		}

		// If Resource is empty, the command represent a namespace directly.
		// Prefer this command for namespace metadata, but only set it once (first root command wins).
		if cmd.Resource == "" {
			existing := commandsIndex[cmd.Namespace]
			// Only update if the existing command is not already a root command
			if existing.Resource != "" {
				commandsIndex[cmd.Namespace] = cmd
			}

			continue
		}

		// Same as namespace but with resource.
		resourceKey := strings.Join([]string{cmd.Namespace, cmd.Resource}, indexCommandSeparator)
		if _, resourceExist := index[resourceKey]; !resourceExist {
			cobraCmd := &cobra.Command{Use: cmd.Resource}
			index[resourceKey] = cobraCmd
			commandsIndex[resourceKey] = cmd
			index[cmd.Namespace].AddCommand(cobraCmd)
		}

		// Prefer commands with no verb for the resource metadata (parent resource command).
		// Only update if the existing command is not already a parent resource command.
		if cmd.Verb == "" {
			existing := commandsIndex[resourceKey]
			if existing.Verb != "" {
				commandsIndex[resourceKey] = cmd
			}

			continue
		}

		// Same as namespace but with verbs.
		verbKey := strings.Join(
			[]string{cmd.Namespace, cmd.Resource, cmd.Verb},
			indexCommandSeparator,
		)
		// Collect every variant so the active one can be chosen at execution time.
		verbVariants[verbKey] = append(verbVariants[verbKey], cmd)
		if _, verbExist := index[verbKey]; !verbExist {
			cobraCmd := &cobra.Command{Use: cmd.Verb}
			index[verbKey] = cobraCmd
			commandsIndex[verbKey] = cmd
			index[resourceKey].AddCommand(cobraCmd)
		}
	}

	for k := range index {
		b.hydrateCobra(index[k], commandsIndex[k], groups)
	}

	b.hydrateCobra(rootCmd, &Command{}, groups)

	return rootCmd
}

// hydrateCobra hydrates a cobra command from a *Command.
// Field like Short, Long will be copied over.
// More complex field like PreRun or Run will also be generated if needed.
// printAllSubCommands prints all subcommands of a given cobra command in a hierarchical format
func printAllSubCommands(cmd *cobra.Command, level int) {
	indent := strings.Repeat("  ", level)

	// Format the command name and description
	var desc string
	if cmd.Short != "" {
		desc = " - " + cmd.Short
	}
	fmt.Printf("%s%s%s\n", indent, cmd.Name(), desc)

	// Collect and sort subcommands alphabetically
	var subCommands []*cobra.Command
	for _, subCmd := range cmd.Commands() {
		if !subCmd.IsAvailableCommand() || subCmd.Annotations["Deprecated"] == "true" {
			continue
		}
		subCommands = append(subCommands, subCmd)
	}

	// Sort subcommands by name
	sort.Slice(subCommands, func(i, j int) bool {
		return subCommands[i].Name() < subCommands[j].Name()
	})

	// Recursively print all subcommands
	for _, subCmd := range subCommands {
		printAllSubCommands(subCmd, level+1)
	}
}

func (b *cobraBuilder) hydrateCobra(
	cobraCmd *cobra.Command,
	cmd *Command,
	groups map[string]*cobra.Group,
) {
	// If the path has several registered variants (e.g. instance server create in v1
	// and v2alpha1), the representative used for help/metadata reflects the active API
	// version; the cobra Run still re-selects the variant at execution time.
	variants := []*Command{cmd}
	if cmd != nil && cmd.Verb != "" {
		verbKey := strings.Join(
			[]string{cmd.Namespace, cmd.Resource, cmd.Verb},
			indexCommandSeparator,
		)
		if v := b.verbVariants[verbKey]; len(v) > 0 {
			variants = v
			cmd = selectCommandVariant(InjectMeta(context.Background(), b.meta), v)
		}
	}

	cobraCmd.Short = cmd.Short
	cobraCmd.Long = cmd.Long
	cobraCmd.Hidden = cmd.Hidden
	cobraCmd.Aliases = cmd.Aliases

	cobraCmd.SetUsageTemplate(usageTemplate)

	// Use a custom function to print usage
	// This function will build usage to avoid building it for each commands
	cobraCmd.SetUsageFunc(usageFuncBuilder(cobraCmd, func(ctx context.Context) {
		if cobraCmd.Annotations == nil {
			cobraCmd.Annotations = make(map[string]string)
		}

		if len(cmd.Aliases) > 0 {
			cobraCmd.Annotations["Aliases"] = buildUsageAliases(ctx, cmd)
		}

		if cmd.ArgsType != nil {
			cobraCmd.Annotations["UsageArgs"] = BuildUsageArgs(ctx, cmd, false)
		}

		if cmd.ArgSpecs != nil {
			cobraCmd.Annotations["UsageDeprecatedArgs"] = BuildUsageArgs(ctx, cmd, true)
		}

		if cmd.Examples != nil {
			cobraCmd.Annotations["Examples"] = buildExamples(b.meta.BinaryName, cmd)
		}

		if cmd.SeeAlsos != nil {
			cobraCmd.Annotations["SeeAlsos"] = cmd.seeAlsosAsStr()
		}

		cobraCmd.Annotations["CommandUsage"] = cmd.GetUsage(ExtractBinaryName(ctx), b.commands)
	}))

	if cmd.Run != nil {
		cobraCmd.RunE = cobraRunVariants(variants)
	} else {
		// If command is not runnable we create a default run function that
		// will print usage of the parent command and exit with code 1
		cobraCmd.RunE = cobraRunHelp(cmd)
	}

	// If a command has no groups, we add it to the available group.
	if len(cmd.Groups) == 0 && len(cobraCmd.Groups()) == 0 {
		cobraCmd.AddGroup(groups["available"])
	} else {
		for _, groupID := range cmd.Groups {
			if _, ok := groups[groupID]; !ok {
				groups[groupID] = &cobra.Group{
					ID:    groupID,
					Title: strings.ToUpper(groupID),
				}
			}

			cobraCmd.AddGroup(groups[groupID])
		}
	}

	if cmd.WaitFunc != nil {
		waitUsage := "wait until the " + cmd.Resource + " is ready"
		if cmd.WaitUsage != "" {
			waitUsage = cmd.WaitUsage
		}
		cobraCmd.PersistentFlags().BoolP("wait", "w", false, waitUsage)
	}

	if cmd.Deprecated {
		if cobraCmd.Annotations == nil {
			cobraCmd.Annotations = make(map[string]string)
		}
		cobraCmd.Annotations["Deprecated"] = "true"
		// Cobra writes its built-in deprecation warning to stdout.
		warnDeprecated := func(command *cobra.Command) {
			message := fmt.Sprintf("Command %q is deprecated", command.Name())
			if cmd.DeprecationMessage != "" {
				message += ", " + cmd.DeprecationMessage
			}
			command.PrintErrln(message)
		}
		cobraCmd.PreRun = func(command *cobra.Command, _ []string) {
			warnDeprecated(command)
		}
		help := cobraCmd.HelpFunc()
		cobraCmd.SetHelpFunc(func(command *cobra.Command, args []string) {
			helpRequested, _ := command.Flags().GetBool("help")
			if command == cobraCmd && helpRequested {
				warnDeprecated(command)
			}
			help(command, args)
		})
	}

	if commandHasWeb(cmd) {
		cobraCmd.PersistentFlags().Bool("web", false, "open console page for the current resource")
	}

	// Add --list-sub-commands flag to list all subcommands
	cobraCmd.PersistentFlags().Bool("list-sub-commands", false, "List all subcommands")
}

const usageTemplate = `USAGE:
  {{.Annotations.CommandUsage}}
{{- if gt (len .Aliases) 0}}

ALIASES:
{{.Annotations.Aliases}}
{{- end}}
{{- if .Annotations.Examples}}

EXAMPLES:
{{.Annotations.Examples}}
{{- end }}
{{- if .Annotations.UsageArgs}}

ARGS:
{{.Annotations.UsageArgs}}
{{- end}}
{{- if .Annotations.UsageDeprecatedArgs}}

DEPRECATED ARGS:
{{.Annotations.UsageDeprecatedArgs}}
{{- end}}
{{- if .HasAvailableSubCommands}}

{{- range $_, $group := orderGroups (getCommandsGroups .Commands) }}

{{ $group.Title }} COMMANDS:
  {{- range $_, $command := orderCommands $.Commands }}
  {{- if or $command.IsAvailableCommand $command.Annotations.Deprecated }}
  {{- if or ($command.ContainsGroup $group.ID) (and (eq $group.ID "utility") (eq $command.Name "help")) }}
  {{ rpad $command.Name .NamePadding }}
  {{- if $command.Annotations.Deprecated }} {{ if $command.Short }}{{ deprecatedSummary $command.Short }}{{ end }}
  {{- else }} {{ if $command.Short }}{{ $command.Short }}{{ end }}
{{- end }}
{{- end }}
{{- end }}
{{- end }}
{{- end }}
{{- end }}

{{- if .HasAvailableLocalFlags }}

FLAGS:
{{ .LocalFlags.FlagUsages | trimTrailingWhitespaces }}
{{- end}}
{{- if .HasAvailableInheritedFlags }}

GLOBAL FLAGS:
{{ .InheritedFlags.FlagUsages | trimTrailingWhitespaces}}
{{- end}}
{{- if .Annotations.SeeAlsos}}

SEE ALSO:
{{.Annotations.SeeAlsos}}
{{- end}}
{{- if .HasHelpSubCommands}}

Additional help topics:
{{- range .Commands}}
{{- if .IsAdditionalHelpTopicCommand}}
  {{rpad .CommandPath .CommandPathPadding}} {{.Short}}
{{- end}}
{{- end}}

{{- end}}
{{- if .HasAvailableSubCommands}}

Use "{{.CommandPath}} [command] --help" for more information about a command.
{{- end}}
`
