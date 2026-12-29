package main

import (
	"regexp"
	"strings"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/commands"
	"github.com/scaleway/scaleway-cli/v2/core"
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
