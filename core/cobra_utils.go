package core

import (
	"context"
	"errors"
	"fmt"
	"os/signal"
	"reflect"
	"strings"

	"github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-cli/v2/internal/args"
	"github.com/scaleway/scaleway-cli/v2/internal/sentry"
	"github.com/scaleway/scaleway-sdk-go/logger"
	"github.com/spf13/cobra"
)

// cobraRun returns a cobraRun command that wrap a CommandRunner function.
func cobraRun(cmd *Command) func(*cobra.Command, []string) error {
	return func(cobraCmd *cobra.Command, rawArgsStr []string) error {
		// Get context from cobra command, which should have been set during bootstrap
		ctx := cobraCmd.Context()

		rawArgs := args.RawArgs(rawArgsStr)

		meta := ExtractMeta(ctx)
		meta.command = cmd
		// Debugf already guards on the log level; this explicit check only avoids
		// the redactArgs cost on every command when debug is off.
		if meta.Logger.ShouldLog(logger.LogLevelDebug) {
			meta.Logger.Debugf(
				"running: %s %q\n",
				cmd.GetCommandLine(meta.BinaryName),
				redactArgs(cmd.ArgSpecs, rawArgsStr),
			)
		}

		// Check if --list-sub-commands flag is set
		listSubCommandsFlag, err := cobraCmd.PersistentFlags().GetBool("list-sub-commands")
		if err == nil && listSubCommandsFlag {
			printAllSubCommands(cobraCmd, 0)

			return nil
		}

		sentry.AddCommandContext(cmd.GetCommandLine("scw"))

		// If command requires authentication and the client was not directly provided in the bootstrap config, we create a new client and overwrite the existing one
		if !cmd.AllowAnonymousClient && !meta.isClientFromBootstrapConfig {
			client, err := meta.Platform.CreateClient(
				meta.httpClient,
				ExtractConfigPath(ctx),
				ExtractProfileName(ctx),
			)
			if err != nil {
				return createClientError(err)
			}
			meta.Client = client
		}

		// If command has no Run method there is nothing to do.
		if cmd.Run == nil {
			return nil
		}

		// Apply default values on missing args.
		rawArgs = ApplyDefaultValues(ctx, cmd.ArgSpecs, rawArgs)

		positionalArgSpec := cmd.ArgSpecs.GetPositionalArg()

		// If this command has no positional argument or the positional arg is already passed, we execute the run
		if positionalArgSpec == nil || rawArgs.Has(positionalArgSpec.Name) {
			if positionalArgSpec != nil && rawArgs.Has(positionalArgSpec.Name) {
				rawArgs = rawArgs.RemoveAllPositional()
			}
			data, err := run(ctx, cobraCmd, cmd, rawArgs)
			if err != nil {
				return err
			}

			meta.result = data

			return nil
		}

		positionalArgs := rawArgs.GetPositionalArgs()

		// Return an error if a positional argument was provide using `key=value` syntax.
		value, exist := rawArgs.Get(positionalArgSpec.Name)
		if exist {
			otherArgs := rawArgs.Remove(positionalArgSpec.Name)

			return &CliError{
				Err: errors.New("a positional argument is required for this command"),
				Hint: positionalArgHint(
					meta.BinaryName,
					cmd,
					value,
					otherArgs,
					len(positionalArgs) > 0,
				),
			}
		}

		// If no positional arguments were provided, return an error
		if len(positionalArgs) == 0 {
			return &CliError{
				Err: errors.New("a positional argument is required for this command"),
				Hint: positionalArgHint(
					meta.BinaryName,
					cmd,
					"<"+positionalArgSpec.Name+">",
					rawArgs,
					false,
				),
			}
		}

		results := MultiResults(nil)
		rawArgs = rawArgs.RemoveAllPositional()

		if cmd.AcceptMultiplePositionalArgs {
			argNameWithIndex := fmt.Sprintf("%s.%d", positionalArgSpec.Name, 0)
			rawArgsWithPositional := rawArgs.Add(argNameWithIndex, positionalArgs[0])
			for i := 1; i < len(positionalArgs); i++ {
				argNameWithIndex = fmt.Sprintf("%s.%d", positionalArgSpec.Name, i)
				rawArgsWithPositional = rawArgsWithPositional.Add(
					argNameWithIndex,
					positionalArgs[i],
				)
			}

			result, err := run(ctx, cobraCmd, cmd, rawArgsWithPositional)
			if err != nil {
				return err
			}

			results = append(results, result)
		} else {
			for _, positionalArg := range positionalArgs {
				rawArgsWithPositional := rawArgs.Add(positionalArgSpec.Name, positionalArg)

				result, err := run(ctx, cobraCmd, cmd, rawArgsWithPositional)
				if err != nil {
					return err
				}

				results = append(results, result)
			}
		}
		// If only one positional parameter was provided we return the result directly instead of
		// an array of results
		if len(results) == 1 {
			meta.result = results[0]
		} else {
			meta.result = &results
		}

		return nil
	}
}

func run(
	ctx context.Context,
	cobraCmd *cobra.Command,
	cmd *Command,
	rawArgs []string,
) (any, error) {
	var err error

	// create a new Args interface{}
	// unmarshalled arguments will be store in this interface
	argsType := cmd.ArgsType
	if argsType == nil {
		// Zero-argument commands may have no ArgsType (e.g. generated
		// commands wrapping an API method without a request type).
		argsType = reflect.TypeFor[struct{}]()
	}
	cmdArgs := reflect.New(argsType).Interface()

	sentry.AddArgumentsContext(args.SplitRaw(rawArgs))

	// Unmarshal args.
	// After that we are done working with rawArgs
	// and will be working with cmdArgs.
	err = args.UnmarshalStruct(rawArgs, cmdArgs)
	if err != nil {
		if unmarshalError, ok := errors.AsType[*args.UnmarshalArgError](err); ok {
			return nil, handleUnmarshalErrors(cmd, unmarshalError)
		}

		return nil, err
	}

	// Load args file imports.
	err = loadArgsFileContent(cmd, cmdArgs)
	if err != nil {
		return nil, err
	}

	// PreValidate hook.
	if cmd.PreValidateFunc != nil {
		err = cmd.PreValidateFunc(ctx, cmdArgs)
		if err != nil {
			return nil, err
		}
	}

	// Validate
	validateFunc := DefaultCommandValidateFunc()
	if cmd.ValidateFunc != nil {
		validateFunc = cmd.ValidateFunc
	}
	err = validateFunc(ctx, cmd, cmdArgs, rawArgs)
	if err != nil {
		return nil, err
	}

	webFlag, err := cobraCmd.PersistentFlags().GetBool("web")
	if err == nil && webFlag {
		return runWeb(cmd, cmdArgs)
	}

	// execute the command
	interceptor := CombineCommandInterceptor(
		sdkStdErrorInterceptor,
		sdkStdTypeInterceptor,
		cmd.Interceptor,
	)

	data, err := interceptor(
		ctx,
		cmdArgs,
		func(ctx context.Context, argsI any) (i any, err error) {
			if cmd.StreamFunc != nil && streamRequested(argsI) {
				return runStream(ctx, cmd, argsI)
			}

			return cmd.Run(ctx, argsI)
		},
	)
	if err != nil {
		return nil, err
	}
	waitFlag, err := cobraCmd.PersistentFlags().GetBool("wait")
	if err == nil && cmd.WaitFunc != nil && waitFlag {
		data, err = cmd.WaitFunc(ctx, cmdArgs, data)
		if err != nil {
			return nil, err
		}
	}

	return data, nil
}

// streamRequested is true when args expose Stream=true (see StreamArgSpec).
func streamRequested(argsI any) bool {
	v := reflect.ValueOf(argsI)
	if v.Kind() == reflect.Pointer {
		v = v.Elem()
	}
	if !v.IsValid() || v.Kind() != reflect.Struct {
		return false
	}
	f := v.FieldByName("Stream")

	return f.IsValid() && f.Kind() == reflect.Bool && f.Bool()
}

// runStream prints each batch emitted by cmd.StreamFunc as soon as it is received.
func runStream(ctx context.Context, cmd *Command, argsI any) (any, error) {
	ctx, stop := signal.NotifyContext(ctx, followStopSignals...)
	defer stop()

	printer := ExtractMeta(ctx).printer
	var table human.StreamTable
	err := cmd.StreamFunc(ctx, argsI, func(data any) error {
		if rows, ok := data.(HumanTable); ok &&
			(printer.printerType == PrinterTypeHuman || printer.printerType == PrinterTypeWide) {
			layout := cmd.getHumanLayout()
			if layout == nil {
				layout = &human.Layout{}
			}
			if len(printer.humanFields) > 0 {
				printer.selectHumanFields(layout)
			}
			layout.NoHeaders = printer.noHeaders

			return table.Write(printer.stdout, rows.HumanTable(), *layout)
		}

		return printer.Print(data, cmd.getHumanLayout())
	})
	if err != nil && !errors.Is(err, context.Canceled) {
		return nil, err
	}

	// Everything was already printed.
	return RawResult(nil), nil
}

// positionalArgHint formats the positional argument error hint.
func positionalArgHint(
	binaryName string,
	cmd *Command,
	hintValue string,
	otherArgs []string,
	positionalArgumentFound bool,
) string {
	suggestedArgs := []string{}

	// If no positional argument exists, suggest one.
	if !positionalArgumentFound {
		suggestedArgs = append(suggestedArgs, hintValue)
	}

	// Suggest to use the other arguments, with sensitive values redacted so the
	// hint never echoes a secret back to the user.
	suggestedArgs = append(suggestedArgs, redactArgs(cmd.ArgSpecs, otherArgs)...)

	suggestedCommand := append([]string{cmd.GetCommandLine(binaryName)}, suggestedArgs...)

	return "Try running: " + strings.Join(suggestedCommand, " ")
}

func handleUnmarshalErrors(cmd *Command, unmarshalErr *args.UnmarshalArgError) error {
	// A sensitive argument's value must never be echoed back in a parse error
	// (e.g. date/number parsing reports the offending value). Return a value-free
	// error for any unmarshal failure on a sensitive argument.
	if argIsSensitive(cmd.ArgSpecs, unmarshalErr.ArgName) {
		return &CliError{
			Err:  fmt.Errorf("invalid value for '%s' argument", unmarshalErr.ArgName),
			Hint: "the value is hidden because the argument is marked sensitive",
		}
	}

	wrappedErr := errors.Unwrap(unmarshalErr)

	cannotUnmarshalErr, ok := errors.AsType[*args.CannotUnmarshalError](wrappedErr)
	if ok {
		if _, ok := errors.AsType[*args.CannotParseBoolError](cannotUnmarshalErr.Err); ok {
			return &CliError{
				Err: errors.New(""),
				Message: fmt.Sprintf(
					"invalid value for '%s' argument: invalid boolean value",
					unmarshalErr.ArgName,
				),
				Hint: "Possible values: true, false",
			}
		}

		if cannotParseDateErr, ok := errors.AsType[*args.CannotParseDateError](
			cannotUnmarshalErr.Err,
		); ok {
			return &CliError{
				Err: fmt.Errorf("date parsing error: %s", cannotParseDateErr.ArgValue),
				Message: fmt.Sprintf(
					"could not parse %s as either an absolute time (RFC3339) nor a relative time (+/-)RFC3339",
					cannotParseDateErr.ArgValue,
				),
				Details: fmt.Sprintf(`Absolute time error: %s
Relative time error: %s
`, cannotParseDateErr.AbsoluteTimeParseError, cannotParseDateErr.RelativeTimeParseError),
				Hint: "Run `scw help date` to learn more about date parsing",
			}
		}

		return &CliError{
			Err: fmt.Errorf(
				"invalid value for '%s' argument: %w",
				unmarshalErr.ArgName,
				cannotUnmarshalErr.Err,
			),
		}
	}

	if invalidArgNameErr, ok := errors.AsType[*args.InvalidArgNameError](wrappedErr); ok {
		argNames := []string(nil)
		nonDeprecatedArgs := cmd.ArgSpecs.GetDeprecated(false)
		for _, argSpec := range nonDeprecatedArgs {
			argNames = append(argNames, argSpec.Name)
		}

		return &CliError{
			Err: fmt.Errorf(
				"invalid argument '%s': %s",
				unmarshalErr.ArgName,
				invalidArgNameErr.Error(),
			),
			Hint: "Valid arguments are: " + strings.Join(argNames, ", "),
		}
	}

	if _, ok := errors.AsType[*args.UnknownArgError](wrappedErr); ok {
		argNames := []string(nil)
		nonDeprecatedArgs := cmd.ArgSpecs.GetDeprecated(false)
		for _, argSpec := range nonDeprecatedArgs {
			argNames = append(argNames, argSpec.Name)
		}

		return &CliError{
			Err:  fmt.Errorf("unknown argument '%s'", unmarshalErr.ArgName),
			Hint: "Valid arguments are: " + strings.Join(argNames, ", "),
		}
	}

	return &CliError{Err: unmarshalErr}
}

func cobraRunHelp(cmd *Command) func(cmd *cobra.Command, args []string) error {
	return func(cobraCmd *cobra.Command, _ []string) error {
		webFlag, err := cobraCmd.PersistentFlags().GetBool("web")
		if err == nil && webFlag {
			out, err := runWeb(cmd, nil)
			if err != nil {
				return err
			}
			cobraCmd.Println(out)

			return nil
		}

		// Check if --list-sub-commands flag is set
		listSubCommandsFlag, err := cobraCmd.PersistentFlags().GetBool("list-sub-commands")
		if err == nil && listSubCommandsFlag {
			printAllSubCommands(cobraCmd, 0)

			return nil
		}

		err = cobraCmd.Help()
		if err != nil {
			return err
		}

		return &CliError{Empty: true, Code: 1}
	}
}
