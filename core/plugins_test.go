//go:build !wasm

package core_test

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
)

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

	core.Test(&core.TestConfig{
		Commands: core.NewCommands(
			&core.Command{
				Namespace: "other",
				Run: func(_ context.Context, _ any) (any, error) {
					return nil, nil
				},
			},
		),
		Cmd:             "scw hello arg1 --flag arg2",
		DisableParallel: true,
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(3),
			func(t *testing.T, _ *core.CheckFuncCtx) {
				t.Helper()
				data, err := os.ReadFile(argsOut)
				if err != nil {
					t.Fatal(err)
				}
				if got := strings.TrimSpace(string(data)); got != "arg1\n--flag\narg2" {
					t.Fatalf("args passed to plugin = %q, want %q", got, "arg1\n--flag\narg2")
				}
			},
		),
	})(t)
}

func Test_DispatchPluginDottedName(t *testing.T) {
	// A plugin whose name collides with an internal dotted command path
	// (`instance server` => "instance.server") must still run, because
	// "instance.server" is not a valid top-level command.
	dir := t.TempDir()
	pluginPath := filepath.Join(dir, "scw-instance.server")
	if err := os.WriteFile(pluginPath, []byte("#!/bin/sh\nexit 7\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	cmds := core.NewCommands(
		&core.Command{
			Namespace: "instance",
			Resource:  "server",
			Run: func(_ context.Context, _ any) (any, error) {
				return nil, nil
			},
		},
	)

	core.Test(&core.TestConfig{
		Commands:        cmds,
		Cmd:             "scw instance.server list",
		DisableParallel: true,
		Check:           core.TestCheckExitCode(7),
	})(t)
}

func Test_DispatchPluginSkipsBuiltinCommands(t *testing.T) {
	// Even when an executable named `scw-instance` sits on PATH, a built-in
	// command must win: it must never be shadowed by the plugin (which would
	// inherit the CLI environment).
	dir := t.TempDir()
	pluginPath := filepath.Join(dir, "scw-instance")
	if err := os.WriteFile(pluginPath, []byte("#!/bin/sh\nexit 42\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	t.Setenv("PATH", dir+string(os.PathListSeparator)+os.Getenv("PATH"))

	cmds := core.NewCommands(
		&core.Command{
			Namespace: "instance",
			Resource:  "server",
			Verb:      "list",
			Run: func(_ context.Context, _ any) (any, error) {
				return nil, nil
			},
		},
	)

	core.Test(&core.TestConfig{
		Commands:        cmds,
		Cmd:             "scw instance server list",
		DisableParallel: true,
		Check:           core.TestCheckExitCode(0),
	})(t)
}
