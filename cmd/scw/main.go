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

// cleanup does the recover
// If name change, must be reported in internal/sentry
func cleanup(buildInfo *core.BuildInfo, exitCode *int) {
	if err := recover(); err != nil {
		*exitCode = 1
		fmt.Println(sentry.ErrorBanner)
		fmt.Println(err)
		fmt.Println("stacktrace from panic: \n" + string(debug.Stack()))

		// This will send an anonymous report on Scaleway's sentry.
		if buildInfo.IsRelease() && sentry.IsTelemetryEnabled() {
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
// Built-in commands always win over plugins (like git does): a plugin is only
// looked up when args[1] is not a top-level command, so an executable named
// `scw-instance` on PATH can never shadow the real `scw instance` command.
func dispatchPlugin(args []string, commands *core.Commands) (exitCode int, handled bool) {
	if len(args) < 2 || strings.HasPrefix(args[1], "-") {
		return 0, false
	}
	// Compare against namespaces, not commands.Find: Find resolves dotted
	// paths, so Find("instance.server") would match the internal `instance
	// server` command key and suppress a scw-instance.server plugin even
	// though "instance.server" is not a valid command invocation.
	for _, cmd := range commands.GetAll() {
		if cmd.Namespace == args[1] {
			return 0, false
		}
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

func mainNoExit() (exitCode int) {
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
	defer cleanup(buildInfo, &exitCode)

	// Beta mode must be known before GetCommands is called, as it controls which
	// command namespaces (e.g. dedibox) are registered. Bootstrap will re-parse
	// the same flags later; this early read only resolves --beta/-B so that
	// GetCommands can pick it up via core.ExtractBetaMode.
	betaMode := BetaMode
	preFlags := pflag.NewFlagSet("scw", pflag.ContinueOnError)
	preFlags.BoolVarP(&betaMode, "beta", "B", betaMode, "Enable beta mode")
	preFlags.ParseErrorsAllowlist.UnknownFlags = true
	preFlags.Usage = func() {}
	_ = preFlags.Parse(os.Args[1:])

	ctx := context.Background()
	ctx = core.InjectMeta(ctx, &core.Meta{BetaMode: betaMode})

	commandList := commands.GetCommands(ctx)

	// Built-in commands always win over external plugins, so plugin dispatch must
	// run after the command tree is built (needed to detect built-ins).
	if exitCode, handled := dispatchPlugin(os.Args, commandList); handled {
		return exitCode
	}

	exitCode, _, _ = core.Bootstrap(ctx, &core.BootstrapConfig{
		Args:      os.Args,
		Commands:  commandList,
		BuildInfo: buildInfo,
		Stdout:    colorable.NewColorableStdout(),
		Stderr:    colorable.NewColorableStderr(),
		Stdin:     os.Stdin,
		BetaMode:  betaMode,
		Platform:  terminal.NewPlatform(buildInfo.GetUserAgent()),
	})

	return exitCode
}
