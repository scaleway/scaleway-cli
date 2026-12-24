package main

import (
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/commands"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/config"
)

func Test_MainUsage(t *testing.T) {
	t.Run("usage", core.Test(&core.TestConfig{
		Commands: commands.GetCommands(t.Context()),
		Cmd:      "scw -h",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
		),
	}))
}

func Test_AllUsage(t *testing.T) {
	// The help for these commands can not be tested because it depends on the environment
	excludedCommands := map[string]bool{
		"init":                true,
		"config":              true,
		"autocomplete script": true,
	}

	allCommands := commands.GetCommands(t.Context())
	for _, cmd := range allCommands.GetAll() {
		commandLine := cmd.GetCommandLine("scw")
		commandLine = strings.TrimPrefix(commandLine, "scw ")
		if _, exists := excludedCommands[commandLine]; exists || cmd.Hidden {
			continue
		}

		t.Run(commandLine+" usage", core.Test(&core.TestConfig{
			Commands: allCommands,
			Cmd:      "scw " + commandLine + " -h",
			// Commands that exist in multiple API versions (e.g. instance server
			// create in v1 and v2alpha1) are enumerated once per variant. Force the
			// active version so each variant's golden shows its own documentation,
			// independent of the ambient SCW_ENABLE_INSTANCE_V2 value.
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: strconv.FormatBool(
					strings.HasPrefix(cmd.GetAPIVersion(), "v2"),
				),
			},
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				core.TestCheckGoldenAndReplacePatterns(core.GoldenReplacement{
					Pattern:       regexp.MustCompile("[0-9a-f-]{36}"),
					Replacement:   "11111111-1111-1111-1111-111111111111",
					OptionalMatch: true,
				}),
			),
		}))
	}
}

func Test_CleanupPanicExitCode(t *testing.T) {
	buildInfo := &core.BuildInfo{
		Version: version.Must(version.NewSemver("v0.0.0+test")),
	}
	exitCode := 0
	func() {
		defer cleanup(buildInfo, &exitCode)
		panic("boom")
	}()
	if exitCode == 0 {
		t.Fatal("expected non-zero exit code after recovered panic")
	}
}

func Test_DispatchPlugin(t *testing.T) {
	dir := t.TempDir()
	argsOut := filepath.Join(dir, "args")
	pluginPath := filepath.Join(dir, "scw-hello")
	pluginContent := "#!/bin/sh\nprintf '%s\\n' \"$@\" > \"$SCW_TEST_OUT\"\nexit 3\n"
	if err := os.WriteFile(pluginPath, []byte(pluginContent), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))
	t.Setenv("SCW_TEST_OUT", argsOut)

	exitCode, handled := dispatchPlugin([]string{"scw", "hello", "arg1", "--flag", "arg2"})
	if !handled {
		t.Fatal("expected scw-hello to be handled")
	}
	if exitCode != 3 {
		t.Fatalf("exit code = %d, want 3", exitCode)
	}
	data, err := os.ReadFile(argsOut)
	if err != nil {
		t.Fatal(err)
	}
	if got := strings.TrimSpace(string(data)); got != "arg1\n--flag\narg2" {
		t.Fatalf("args passed to plugin = %q, want %q", got, "arg1\n--flag\narg2")
	}

	if _, handled := dispatchPlugin([]string{"scw", "scw-not-a-plugin-xyz"}); handled {
		t.Fatal("expected unknown scw-* command to not be handled")
	}
	if _, handled := dispatchPlugin([]string{"scw", "instance"}); handled {
		t.Fatal("expected non-plugin command to not be handled")
	}
	if _, handled := dispatchPlugin([]string{"scw"}); handled {
		t.Fatal("expected bare scw to not be handled")
	}
}
