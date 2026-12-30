package core_test

import (
	"reflect"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
)

func Test_ExamplePositionalArg(t *testing.T) {
	type getServerArgs struct {
		ServerID string
	}

	// The ID starts with characters that are also in "server-id=": only the prefix must be removed.
	t.Run("keeps value characters found in the prefix", core.Test(&core.TestConfig{
		Commands: core.NewCommands(&core.Command{
			Namespace: "test",
			Resource:  "server",
			Verb:      "get",
			Short:     "Get a server",
			ArgsType:  reflect.TypeFor[getServerArgs](),
			ArgSpecs: core.ArgSpecs{
				{Name: "server-id", Required: true, Positional: true},
			},
			Examples: []*core.Example{
				{
					Short:    "Get a server",
					ArgsJSON: `{"server_id": "deadbeef-1111-1111-1111-111111111111"}`,
				},
			},
		}),
		Cmd: "scw test server get -h",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
	}))
}
