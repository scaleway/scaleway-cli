package core_test

import (
	"context"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
)

func Test_UnknownCommand(t *testing.T) {
	dummyNamespaceCommand := &core.Command{
		Namespace: "instance",
	}

	dummyResourceCommand := &core.Command{
		Namespace: "instance",
		Resource:  "server",
	}

	cmds := core.NewCommands(
		dummyNamespaceCommand,
		dummyResourceCommand,
	)

	t.Run("UnknownResource", core.Test(&core.TestConfig{
		Commands: cmds,
		Cmd:      "scw instance foobar",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(1),
		),
	}))

	t.Run("UnknownVerb", core.Test(&core.TestConfig{
		Commands: cmds,
		Cmd:      "scw instance server foobar",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(1),
		),
	}))
}

func Test_ParentCommand(t *testing.T) {
	run := func(_ context.Context, _ any) (any, error) {
		return "verb was run", nil
	}

	// A parent without its own Command must print its help, not run its first child.
	t.Run("Unregistered", func(t *testing.T) {
		cmds := core.NewCommands(
			&core.Command{
				Namespace: "test",
				Resource:  "server",
				Verb:      "delete",
				Short:     "Delete a server",
				Run:       run,
			},
		)

		t.Run("Namespace", core.Test(&core.TestConfig{
			Commands: cmds,
			Cmd:      "scw test",
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				core.TestCheckExitCode(1),
			),
		}))

		t.Run("Resource", core.Test(&core.TestConfig{
			Commands: cmds,
			Cmd:      "scw test server",
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				core.TestCheckExitCode(1),
			),
		}))
	})

	// A parent registered after its children still provides the metadata, and the first one wins.
	t.Run("RegisteredAfterChild", core.Test(&core.TestConfig{
		Commands: core.NewCommands(
			&core.Command{
				Namespace: "test",
				Resource:  "server",
				Verb:      "delete",
				Short:     "Delete a server",
				Run:       run,
			},
			&core.Command{Namespace: "test", Resource: "server", Short: "Manage servers"},
			&core.Command{Namespace: "test", Long: "Test namespace"},
		),
		Cmd: "scw test -h",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
	}))
}

func Test_DeprecatedCommand(t *testing.T) {
	dummyNamespaceCommand := &core.Command{
		Namespace: "instance",
	}

	dummyResourceCommand1 := &core.Command{
		Namespace:  "instance",
		Resource:   "server",
		Short:      "short server",
		Deprecated: false,
	}

	dummyResourceCommand2 := &core.Command{
		Namespace:  "instance",
		Resource:   "engine",
		Short:      "short engine",
		Deprecated: true,
	}

	dummyResourceCommand3 := &core.Command{
		Namespace:  "instance",
		Resource:   "a",
		Short:      "short server",
		Deprecated: false,
	}

	dummyResourceCommand4 := &core.Command{
		Namespace:  "instance",
		Resource:   "b",
		Short:      "short server",
		Deprecated: true,
	}

	cmds := core.NewCommands(
		dummyNamespaceCommand,
		dummyResourceCommand1,
		dummyResourceCommand2,
		dummyResourceCommand3,
		dummyResourceCommand4,
	)
	t.Run("", core.Test(&core.TestConfig{
		Commands: cmds,
		Cmd:      "scw instance -h",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
	}))
}

func Test_DeprecatedCommandJSON(t *testing.T) {
	cmd := &core.Command{
		Namespace:          "test",
		Deprecated:         true,
		DeprecationMessage: "use the replacement command",
		Run: func(_ context.Context, _ any) (any, error) {
			return map[string]string{"status": "ok"}, nil
		},
	}
	core.Test(&core.TestConfig{
		Commands: core.NewCommands(cmd),
		Cmd:      "scw test -o json",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckStdout("{\"status\":\"ok\"}\n"),
			core.TestCheckStderrContains(
				"Command \"test\" is deprecated, use the replacement command",
			),
		),
	})(t)
}
