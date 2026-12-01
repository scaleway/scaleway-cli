package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"runtime/debug"
	"strings"

	"github.com/hashicorp/go-version"
	"github.com/mattn/go-colorable"
	"github.com/scaleway/scaleway-cli/v2/commands"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/platform/terminal"
	"github.com/scaleway/scaleway-cli/v2/internal/sentry"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/spf13/pflag"
)

var (
	// Version is updated by goreleaser
	Version = "" // ${BUILD_VERSION:-`git describe --tags --dirty --always`}"

	// These are initialized by the build script

	BuildDate = "unknown" // date -u '+%Y-%m-%d_%I:%M:%S%p'
	GitBranch = "unknown" // git symbolic-ref -q --short HEAD || echo HEAD"
	GitCommit = "unknown" // git rev-parse --short HEAD

	// These are GO constants

	GoVersion = runtime.Version()
	GoOS      = runtime.GOOS
	GoArch    = runtime.GOARCH
	BetaMode  = os.Getenv(scw.ScwEnableBeta) == "true"

	userAgentPrefix = "scaleway-cli"
)

// isTelemetryEnabled reports whether the user's Scaleway config explicitly enables telemetry.
func isTelemetryEnabled() bool {
	cfg, err := scw.LoadConfig()
	if err != nil || cfg.SendTelemetry == nil {
		return false
	}
	return *cfg.SendTelemetry
}

// cleanup does the recover
// If name change, must be reported in internal/sentry
func cleanup(buildInfo *core.BuildInfo) {
	if err := recover(); err != nil {
		fmt.Println(sentry.ErrorBanner)
		fmt.Println(err)
		fmt.Println("stacktrace from panic: \n" + string(debug.Stack()))

		// This will send an anonymous report on Scaleway's sentry.
		if buildInfo.IsRelease() && isTelemetryEnabled() {
			sentry.RecoverPanicAndSendReport(buildInfo.Tags(), buildInfo.Version.String(), err)
		}
	}
}

func buildVersion() string {
	if Version == "" {
		buildInfos, ok := debug.ReadBuildInfo()
		if ok && buildInfos.Main.Version != "(devel)" && buildInfos.Main.Version != "" {
			return buildInfos.Main.Version
		}

		return "v2+dev"
	}

	return Version
}

func main() {
	exitCode := mainNoExit()
	os.Exit(exitCode)
}

// dispatchPlugin implements external plugins, the same way git runs `git foo`
// from an executable `git-foo` on PATH: `scw foo` looks for `scw-foo` and
// executes it with the remaining arguments passed through unchanged.
// No built-in command starts with "scw-" so this can safely run before
// Bootstrap.
func dispatchPlugin(args []string) (exitCode int, handled bool) {
	if len(args) < 2 || strings.HasPrefix(args[1], "-") {
		return 0, false
	}
	bin, err := exec.LookPath("scw-" + args[1])
	if err != nil {
		return 0, false
	}

	cmd := exec.Command(bin, args[2:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = os.Stdin, os.Stdout, os.Stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return exitErr.ExitCode(), true
		}
		_, _ = fmt.Fprintln(os.Stderr, err)

		return 1, true
	}

	return 0, true
}

func mainNoExit() int {
	if exitCode, handled := dispatchPlugin(os.Args); handled {
		return exitCode
	}

	buildInfo := &core.BuildInfo{
		Version: version.Must(
			version.NewSemver(buildVersion()),
		), // panic when version does not respect semantic versioning
		BuildDate:       BuildDate,
		GoVersion:       GoVersion,
		GitBranch:       GitBranch,
		GitCommit:       GitCommit,
		GoOS:            GoOS,
		GoArch:          GoArch,
		UserAgentPrefix: userAgentPrefix,
	}
	defer cleanup(buildInfo)

	// Beta mode must be known before GetCommands is called, as it controls which
	// command namespaces (e.g. dedibox) are registered. Bootstrap will re-parse
	// the same flags later; this early read only resolves --beta/-B so that
	// GetCommands can pick it up via core.ExtractBetaMode.
	betaMode := BetaMode
	preFlags := pflag.NewFlagSet("scw", pflag.ContinueOnError)
	preFlags.BoolVarP(&betaMode, "beta", "B", betaMode, "Enable beta mode")
	preFlags.ParseErrorsWhitelist.UnknownFlags = true
	preFlags.Usage = func() {}
	_ = preFlags.Parse(os.Args[1:])

	ctx := context.Background()
	ctx = core.InjectMeta(ctx, &core.Meta{BetaMode: betaMode})

	exitCode, _, _ := core.Bootstrap(ctx, &core.BootstrapConfig{
		Args:      os.Args,
		Commands:  commands.GetCommands(ctx),
		BuildInfo: buildInfo,
		Stdout:    colorable.NewColorableStdout(),
		Stderr:    colorable.NewColorableStderr(),
		Stdin:     os.Stdin,
		BetaMode:  betaMode,
		Platform:  terminal.NewPlatform(buildInfo.GetUserAgent()),
	})

	return exitCode
}
