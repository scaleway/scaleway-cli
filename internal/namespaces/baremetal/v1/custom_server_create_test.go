package baremetal_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/args"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/baremetal/v1"
	baremetalSDK "github.com/scaleway/scaleway-sdk-go/api/baremetal/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
)

var zone = scw.Zone(getenv("zone", "fr-par-2"))

// Every argument listed in the help of the command must be accepted by the parser.
func Test_CreateServerArgSpecs(t *testing.T) {
	cmd := baremetal.GetCommands().MustFind("baremetal", "server", "create")
	for _, argSpec := range cmd.ArgSpecs {
		_, err := args.GetArgType(cmd.ArgsType, argSpec.Name)
		assert.NoError(t, err, argSpec.Name)
	}
}

// All test below should succeed to create an instance.
func Test_CreateServer(t *testing.T) {
	// Simple use cases
	t.Run("Simple", func(t *testing.T) {
		t.Run("Default", core.Test(&core.TestConfig{
			Commands:   baremetal.GetCommands(),
			BeforeFunc: selectOffer(zone, offerFilterAvailable),
			Cmd:        "scw baremetal server create zone={{ .Offer.Zone }} type={{ .Offer.Name }} -w",
			Check: core.TestCheckCombine(
				core.TestCheckGolden(),
				core.TestCheckExitCode(0),
			),
			AfterFunc: core.ExecAfterCmd(
				"scw baremetal server delete {{ .CmdResult.ID }} zone={{ .CmdResult.Zone }}",
			),
		},
		))

		t.Run("With name", core.Test(&core.TestConfig{
			Commands:   baremetal.GetCommands(),
			BeforeFunc: selectOffer(zone, offerFilterAvailable),
			Cmd:        "scw baremetal server create name=test-create-server-with-name zone={{ .Offer.Zone }} type={{ .Offer.Name }} -w",
			Check: core.TestCheckCombine(
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					assert.Equal(
						t,
						"test-create-server-with-name",
						ctx.Result.(*baremetalSDK.Server).Name,
					)
				},
				core.TestCheckExitCode(0),
			),
			AfterFunc: core.ExecAfterCmd(
				"scw baremetal server delete {{ .CmdResult.ID }} zone={{ .CmdResult.Zone }}",
			),
		}))

		t.Run("Tags", core.Test(&core.TestConfig{
			Commands:   baremetal.GetCommands(),
			BeforeFunc: selectOffer(zone, offerFilterAvailable),
			Cmd:        "scw baremetal server create tags.0=prod tags.1=blue zone={{ .Offer.Zone }} type={{ .Offer.Name }} -w",
			Check: core.TestCheckCombine(
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					assert.Equal(t, "prod", ctx.Result.(*baremetalSDK.Server).Tags[0])
					assert.Equal(t, "blue", ctx.Result.(*baremetalSDK.Server).Tags[1])
				},
				core.TestCheckExitCode(0),
			),
			AfterFunc: core.ExecAfterCmd(
				"scw baremetal server delete {{ .CmdResult.ID }} zone={{ .CmdResult.Zone }}",
			),
		}))
	})
}
