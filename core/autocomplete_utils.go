package core

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"unicode"

	"github.com/scaleway/scaleway-cli/v2/internal/args"
	"github.com/scaleway/scaleway-cli/v2/internal/cache"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/scaleway/scaleway-sdk-go/strcase"
)

var autoCompleteCache *cache.Cache

// getGlobalFlags returns the list of flags that should be added to all commands
func getGlobalFlags(ctx context.Context) []FlagSpec {
	printerTypes := []string{
		string(PrinterTypeHuman),
		string(PrinterTypeJSON),
		string(PrinterTypeYAML),
		string(PrinterTypeTemplate),
	}
	profiles := []string(nil)
	cfg := extractConfig(ctx)
	if cfg != nil {
		for profile := range cfg.Profiles {
			profiles = append(profiles, profile)
		}
	}

	return []FlagSpec{
		{Name: "-c"},
		{Name: "--config"},
		{Name: "-D"},
		{Name: "--debug"},
		{Name: "-h"},
		{Name: "--help"},
		{
			Name:       "-o",
			EnumValues: printerTypes,
		},
		{
			Name:       "--output",
			EnumValues: printerTypes,
		},
		{
			Name:             "-p",
			HasVariableValue: true,
			EnumValues:       profiles,
		},
		{
			Name:             "--profile",
			HasVariableValue: true,
			EnumValues:       profiles,
		},
	}
}

func AutocompleteProfileName() AutoCompleteArgFunc {
	return func(ctx context.Context, prefix string, _ any) AutocompleteSuggestions {
		res := AutocompleteSuggestions{}
		configPath := ExtractConfigPath(ctx)
		config, err := scw.LoadConfigFromPath(configPath)
		if err != nil {
			return res
		}

		for profileName := range config.Profiles {
			if strings.HasPrefix(profileName, prefix) {
				res = append(res, Suggestion{Value: profileName})
			}
		}

		if strings.HasPrefix(scw.DefaultProfileName, prefix) { //nolint:gocritic
			res = append(res, Suggestion{Value: scw.DefaultProfileName})
		}

		return res
	}
}

var autocompleteResourceToNamespace = map[string]string{
	"private-network": "vpc",
}

// isSafeSuggestionValue rejects values that would be split into multiple arguments or inject control characters when inserted unquoted into a command line.
func isSafeSuggestionValue(value string) bool {
	for _, r := range value {
		if unicode.IsSpace(r) || unicode.IsControl(r) {
			return false
		}
	}

	return true
}

// AutocompleteGetArg tries to complete an argument by using the list verb if it exists for the same resource
// It will search for the same field in the response of the list
// Field name will be stripped of the resource name (ex: cluster-id -> id)
// The suggestions are values, with the resource name as description when completing an id, empty otherwise.
func AutocompleteGetArg(
	ctx context.Context,
	cmd *Command,
	argSpec *ArgSpec,
	completedArgs map[string]string,
) AutocompleteSuggestions {
	commands := ExtractCommands(ctx)

	// The argument we want to find (ex: server-id)
	argName := argSpec.Name
	argResource := cmd.Resource

	// if arg name does not start with resource
	// ex with "scw instance private-nic list server-id=<tab>"
	// we get server as resource instead of private-nic to find command "scw instance server list"
	if !strings.HasPrefix(argName, cmd.Resource) {
		// Use last index as resource name might contain a dash (ex: security-group-id)
		dashIndex := strings.LastIndex(argName, "-")
		if dashIndex > 0 {
			argResource = argName[:dashIndex]
		}
	}

	// skip if creating a resource and the arg to complete is from the same resource
	// does not complete name in "scw instance server create name=<tab>"
	// but still complete for different resources ex: "scw container container create namespace-id=<tab>"
	if cmd.Verb == "create" && argResource == cmd.Resource {
		return nil
	}

	// remove resource from arg name (ex: server-id -> id)
	argName = strings.TrimPrefix(argName, argResource)
	argName = strings.TrimLeft(argName, "-")

	listCmd, hasList := commands.find(cmd.Namespace, argResource, "list")

	if !hasList {
		namespace, ok := autocompleteResourceToNamespace[argResource]
		if ok {
			listCmd, hasList = commands.find(namespace, argResource, "list")
		}
		if !hasList {
			return nil
		}
	}

	// Build empty arguments and run command
	// Has to use interceptor if it exists as ArgsType could be handled by interceptor
	listCmdArgs := reflect.New(listCmd.ArgsType).Interface()

	// Keep zone/region and required arguments already provided by the user
	listRawArgs := listRawArgsFromCompletedArgs(completedArgs, listCmd)

	// Apply default arguments
	listRawArgs = ApplyDefaultValues(ctx, listCmd.ArgSpecs, listRawArgs)

	// Unmarshal args.
	// After that we are done working with rawArgs
	// and will be working with cmdArgs.
	err := args.UnmarshalStruct(listRawArgs, listCmdArgs)
	if err != nil {
		return nil
	}

	if listCmd.Interceptor == nil {
		listCmd.Interceptor = func(ctx context.Context, argsI any, runner CommandRunner) (any, error) {
			return runner(ctx, argsI)
		}
	}

	rawCommand := fmt.Sprintf(
		"%s %s %s",
		ExtractProfileName(ctx),
		listCmd.getPath(),
		strings.Join(listRawArgs, " "),
	)
	resp := autoCompleteCache.Get(rawCommand)
	if resp == nil {
		resp, err = listCmd.Interceptor(ctx, listCmdArgs, listCmd.Run)
		if err != nil {
			return nil
		}
		autoCompleteCache.Set(rawCommand, resp)
	}

	// As we run the "list" verb instead of using the sdk ListResource, response is already the slice
	// ex: ListServersResponse -> ListServersResponse.Servers
	resources := reflect.ValueOf(resp)
	if resources.Kind() != reflect.Slice {
		return nil
	}
	values := AutocompleteSuggestions{}
	// Let's iterate over the struct in the response slice and get the searched field
	for i := range resources.Len() {
		resource := resources.Index(i)
		if resource.Kind() == reflect.Pointer {
			resource = resource.Elem()
		}
		resourceField := resource.FieldByName(strcase.ToPublicGoName(argName))
		if resourceField.Kind() != reflect.String {
			continue
		}
		value := resourceField.String()
		if !isSafeSuggestionValue(value) {
			continue
		}
		description := ""
		if argName == "id" {
			if nameField := resource.FieldByName("Name"); nameField.Kind() == reflect.String {
				description = nameField.String()
			}
		}
		values = append(values, Suggestion{Value: value, Description: description})
	}

	return values
}

// listRawArgsFromCompletedArgs builds raw args for a list command from already completed args
// It forwards zone/region localities and any argument that is required by the list command
func listRawArgsFromCompletedArgs(completedArgs map[string]string, cmd *Command) []string {
	listRawArgs := []string(nil)
	specs := cmd.ArgSpecs
	for arg, value := range completedArgs {
		argName := strings.TrimSuffix(arg, "=")

		if strings.HasPrefix(arg, "zone") {
			if specs.GetByName("region") != nil {
				zone, _ := scw.ParseZone(value)
				region, _ := zone.Region()
				listRawArgs = append(listRawArgs, "region="+region.String())
			}
			if specs.GetByName("zone") != nil {
				listRawArgs = append(listRawArgs, arg+value)
			}

			continue
		}
		if strings.HasPrefix(arg, "region") && specs.GetByName("region") != nil {
			listRawArgs = append(listRawArgs, arg+value)

			continue
		}

		if spec := specs.GetByName(argName); spec != nil && spec.Required {
			listRawArgs = append(listRawArgs, arg+value)
		}
	}

	sort.Strings(listRawArgs)

	return listRawArgs
}

// ProfileFlagFromWords returns the value of the last -p/--profile flag found in the words surrounding the word to complete
func ProfileFlagFromWords(leftWords []string, rightWords []string) string {
	profile := ""

	for _, words := range [][]string{leftWords, rightWords} {
		for i, word := range words {
			switch {
			case word == "-p" || word == "--profile":
				if i+1 < len(words) && !strings.HasPrefix(words[i+1], "-") {
					profile = words[i+1]
				}
			case strings.HasPrefix(word, "-p="):
				profile = strings.TrimPrefix(word, "-p=")
			case strings.HasPrefix(word, "--profile="):
				profile = strings.TrimPrefix(word, "--profile=")
			}
		}
	}

	return profile
}

// ApplyProfileFlagFromWords reloads the client using the profile given in the completed command line
// The current client is kept if the profile cannot be loaded
func ApplyProfileFlagFromWords(ctx context.Context, leftWords []string, rightWords []string) {
	meta := ExtractMeta(ctx)
	if meta == nil || meta.isClientFromBootstrapConfig {
		return
	}

	profile := ProfileFlagFromWords(leftWords, rightWords)
	if profile == "" || profile == meta.ProfileFlag {
		return
	}

	previousProfile, previousClient := meta.ProfileFlag, meta.Client
	meta.ProfileFlag = profile

	if err := ReloadClient(ctx); err != nil {
		meta.ProfileFlag, meta.Client = previousProfile, previousClient
	}
}

func flattenCompleteArgs(completedArgs map[string]string) []string {
	rawArgs := make([]string, 0, len(completedArgs))
	for arg, value := range completedArgs {
		rawArgs = append(rawArgs, arg+value) // "region=" + "nl-ams"
	}

	return rawArgs
}

func requestFromCompletedArgs(cmd *Command, completedArgs map[string]string) any {
	request := reflect.New(cmd.ArgsType).Interface()
	_ = args.UnmarshalStruct(flattenCompleteArgs(completedArgs), request)

	return request
}
