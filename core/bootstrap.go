package core

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"

	"github.com/scaleway/scaleway-cli/v2/internal/account"
	cliConfig "github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/scaleway/scaleway-cli/v2/internal/interactive"
	"github.com/scaleway/scaleway-cli/v2/internal/platform"
	"github.com/scaleway/scaleway-sdk-go/logger"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

type BootstrapConfig struct {
	// Args to use for the command. Usually os.Args
	Args []string

	// A list of all available commands
	Commands *Commands

	// BuildInfo contains information about cli build
	BuildInfo *BuildInfo

	// Stdout stream to use. Usually os.Stdout
	Stdout io.Writer

	// Stderr stream to use. Usually os.Stderr
	Stderr io.Writer

	// Stdin stream to use. Usually os.Stdin
	Stdin io.Reader

	// If provided this client will be passed to all commands.
	// If not a client will be automatically created by the CLI using Config, Env and flags see createClient().
	Client *scw.Client

	// DisableTelemetry, if set to true this will disable telemetry report no matter what the config send_telemetry is set to.
	// This is useful when running test to avoid sending meaningless telemetries.
	DisableTelemetry bool

	// DisableAliases, if set to true this will disable aliases expanding
	DisableAliases bool

	// OverrideEnv overrides environment variables returned by core.ExtractEnv function.
	// This is useful for tests as it allows overriding env without relying on global state.
	OverrideEnv map[string]string

	// OverrideExec replaces subprocess execution through connect.ExecCmd in tests.
	OverrideExec OverrideExecFunc

	// Optional we use it if defined
	Logger *Logger

	// Default HTTPClient to use. If not provided it will use a basic http client with a simple retry policy
	// This client will be used to create SDK client, account call, version checking and telemetry
	HTTPClient *http.Client

	// Enable beta functionalities
	BetaMode bool

	// The current platform, should probably be platform.Default
	Platform platform.Platform
}

type globalFlags struct {
	debug      bool
	beta       bool
	profile    string
	configPath string
	output     string
	noHeaders  bool
}

func (g *globalFlags) register(flags *pflag.FlagSet) {
	flags.StringVarP(&g.profile, "profile", "p", "", "The config profile to use")
	flags.StringVarP(&g.configPath, "config", "c", "", "The path to the config file")
	flags.StringVarP(
		&g.output,
		"output",
		"o",
		cliConfig.DefaultOutput,
		"Output format: json or human",
	)
	flags.BoolVarP(&g.debug, "debug", "D", os.Getenv("SCW_DEBUG") == "true", "Enable debug mode")
	flags.BoolVarP(&g.noHeaders, "no-headers", "H", false, "Skip headers in human output")
	flags.BoolVarP(
		&g.beta,
		"beta",
		"B",
		os.Getenv(scw.ScwEnableBeta) == "true",
		"Enable beta mode",
	)
}

// IsShellCommand reports whether args (including argv[0]) invokes the shell command.
// It parses only the leading global flags and rejects unknown flags before the command.
func IsShellCommand(args []string) bool {
	if len(args) == 0 {
		return false
	}

	var ignored globalFlags
	flags := pflag.NewFlagSet(args[0], pflag.ContinueOnError)
	ignored.register(flags)
	flags.SetInterspersed(false)
	flags.Usage = func() {}
	if err := flags.Parse(args[1:]); err != nil {
		return false
	}

	return len(flags.Args()) > 0 && flags.Args()[0] == "shell"
}

// Bootstrap is the main entry point. It is directly called from main.
// BootstrapConfig.Args is usually os.Args
// BootstrapConfig.Commands is a list of command available in CLI.
func Bootstrap(ctx context.Context, config *BootstrapConfig) (exitCode int, result any, err error) {
	// Handles Flags
	var opts globalFlags
	flags := pflag.NewFlagSet(config.Args[0], pflag.ContinueOnError)
	opts.register(flags)
	// Ignore unknown flag
	flags.ParseErrorsAllowlist.UnknownFlags = true
	// Make sure usage is never print by the parse method. (It should only be print by cobra)
	flags.Usage = func() {}

	// We don't do any error validation as:
	// - debug is a boolean, no possible error
	// - profileName will return proper error when we try to load profile
	// - printerType will return proper error when we create the printer
	// Furthermore additional flag can be added on a per-command basis inside cobra
	// parse would fail as these flag are not known at this time.
	_ = flags.Parse(config.Args)

	// The --beta flag enables beta namespaces and features. It overrides the
	// SCW_ENABLE_BETA environment variable when set. We keep config.BetaMode as
	// is when the flag is not set so that callers (e.g. main.go) that already
	// resolved beta mode before calling Bootstrap are respected.
	if opts.beta {
		config.BetaMode = true
	}

	// If debug flag is set enable debug mode in SDK logger
	logLevel := logger.LogLevelWarning
	if opts.output != cliConfig.DefaultOutput {
		logLevel = logger.LogLevelError
	}

	if opts.debug {
		logLevel = logger.LogLevelDebug // enable debug mode
	}

	// We force log to os.Stderr because we don't have a scoped logger feature, and it creates
	// concurrency situation with golden files
	log := config.Logger
	if log == nil {
		log = &Logger{
			writer: os.Stderr,
		}
	}
	log.level = logLevel
	logger.SetLogger(log)

	// The printer must be the first thing set in order to print errors
	printer, err := NewPrinter(&PrinterConfig{
		OutputFlag: opts.output,
		Stdout:     config.Stdout,
		Stderr:     config.Stderr,
		NoHeaders:  opts.noHeaders,
	})
	if err != nil {
		_, _ = fmt.Fprintln(config.Stderr, err)

		return 1, nil, err
	}
	interactive.SetOutputWriter(
		config.Stderr,
	) // set printer for interactive function (always stderr).

	httpClient := config.HTTPClient
	if httpClient == nil {
		httpClient = &http.Client{
			Transport: &retryableHTTPTransport{transport: &SocketPassthroughTransport{}},
		}
	}

	// An authenticated client will be created later if required.
	client := config.Client
	isClientFromBootstrapConfig := true
	if client == nil {
		isClientFromBootstrapConfig = false
		client, err = createAnonymousClient(httpClient, config.BuildInfo)
		if err != nil {
			printErr := printer.Print(err, nil)
			if printErr != nil {
				_, _ = fmt.Fprintln(config.Stderr, printErr)
			}

			return 1, nil, err
		}
	}

	// Meta store globally available variables like SDK client.
	// Meta is injected in a context object that will be passed to all commands.
	meta := &Meta{
		ProfileFlag:    opts.profile,
		BinaryName:     config.Args[0],
		BuildInfo:      config.BuildInfo,
		Client:         client,
		Commands:       config.Commands,
		OverrideEnv:    config.OverrideEnv,
		OverrideExec:   config.OverrideExec,
		ConfigPathFlag: opts.configPath,
		Logger:         log,
		Platform:       config.Platform,

		stdout:                      config.Stdout,
		stderr:                      config.Stderr,
		stdin:                       config.Stdin,
		result:                      nil, // result is later injected by cobra_utils.go/cobraRun()
		command:                     nil, // command is later injected by cobra_utils.go/cobraRun()
		httpClient:                  httpClient,
		isClientFromBootstrapConfig: isClientFromBootstrapConfig,
		BetaMode:                    config.BetaMode,
	}
	// We make sure OverrideEnv is never nil in meta.
	if meta.OverrideEnv == nil {
		meta.OverrideEnv = map[string]string{}
	}

	// Keep Bootstrap resilient to callers passing a nil context.
	// Context injection helpers commonly rely on context.WithValue, which panics on nil parents.
	if ctx == nil {
		ctx = context.Background() //nolint: contextcheck
	}

	ctx = account.InjectHTTPClient(ctx, httpClient)
	ctx = InjectMeta(ctx, meta)

	// Load CLI config
	cliCfg, err := cliConfig.LoadConfig(ExtractCliConfigPath(ctx))
	if err != nil {
		printErr := printer.Print(err, nil)
		if printErr != nil {
			_, _ = fmt.Fprintln(config.Stderr, printErr)
		}

		return 1, nil, err
	}
	meta.CliConfig = cliCfg
	if cliCfg.Output != cliConfig.DefaultOutput {
		opts.output = cliCfg.Output
		printer, err = NewPrinter(&PrinterConfig{
			OutputFlag: opts.output,
			Stdout:     config.Stdout,
			Stderr:     config.Stderr,
			NoHeaders:  opts.noHeaders,
		})
		if err != nil {
			_, _ = fmt.Fprintln(config.Stderr, err)

			return 1, nil, err
		}
	}

	// Run checks after command has been executed
	defer func() { // if we plan to remove defer, do not forget logger is not set until cobra pre init func
		// Check CLI new version and api key expiration date
		runAfterCommandChecks(ctx, config.BuildInfo.checkVersion, checkAPIKey)
	}()

	if !config.DisableAliases {
		config.Commands.applyAliases(meta.CliConfig.Alias)
	}

	// cobraBuilder will build a Cobra root command from a list of Command
	builder := cobraBuilder{
		commands: config.Commands,
		meta:     meta,
	}

	rootCmd := builder.build()

	// Set the context with Meta on the root command and all subcommands
	setContextOnCommandAndChildren(rootCmd, ctx)

	// ShellMode
	if IsShellCommand(config.Args) {
		RunShell(ctx, printer, meta, rootCmd, config.Args)

		return 0, meta.result, nil
	}

	args := config.Args[1:]
	// Do not resolve aliases if using a disabled namespace
	if (len(config.Args) < 2 || !aliasDisabled(config.Args[1])) && !config.DisableAliases {
		args = meta.CliConfig.Alias.ResolveAliases(args)
	}

	// These flag are already handle at the beginning of this function but we keep this
	// declaration in order for them to be shown in the cobra usage documentation.
	rootCmd.PersistentFlags().
		StringVarP(&opts.profile, "profile", "p", "", "The config profile to use")
	rootCmd.PersistentFlags().
		StringVarP(&opts.configPath, "config", "c", "", "The path to the config file")
	rootCmd.PersistentFlags().
		StringVarP(&opts.output, "output", "o", cliConfig.DefaultOutput, "Output format: json or human, see 'scw help output' for more info")
	rootCmd.PersistentFlags().BoolVarP(&opts.debug, "debug", "D", false, "Enable debug mode")
	rootCmd.PersistentFlags().
		BoolVarP(&opts.noHeaders, "no-headers", "H", false, "Skip headers in human output")
	rootCmd.PersistentFlags().BoolVarP(&opts.beta, "beta", "B", false, "Enable beta mode")
	rootCmd.SetArgs(args)
	rootCmd.SetHelpCommand(&cobra.Command{Hidden: true})
	err = rootCmd.Execute()
	if err != nil {
		if _, ok := errors.AsType[*interactive.InterruptError](err); ok {
			return 130, nil, err
		}
		errorCode := 1
		if cliErr, ok := errors.AsType[*CliError](err); ok && cliErr.Code != 0 {
			errorCode = cliErr.Code
		}
		printErr := printer.Print(err, nil)
		if printErr != nil {
			_, _ = fmt.Fprintln(os.Stderr, err)
		}

		return errorCode, nil, err
	}

	if meta.command != nil {
		printErr := printer.Print(meta.result, meta.command.getHumanLayout())
		if printErr != nil {
			_, _ = fmt.Fprintln(config.Stderr, printErr)
		}
	}

	return 0, meta.result, nil
}

func (config *BootstrapConfig) DebugString() string {
	return strings.Join(config.Args, " ")
}

// setContextOnCommandAndChildren sets the context on a command and all its subcommands
func setContextOnCommandAndChildren(cmd *cobra.Command, ctx context.Context) {
	cmd.SetContext(ctx)
	for _, subCmd := range cmd.Commands() {
		setContextOnCommandAndChildren(subCmd, ctx)
	}
}
