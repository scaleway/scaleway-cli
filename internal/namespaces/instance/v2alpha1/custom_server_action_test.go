package instance_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/config"
	instance "github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	instanceSDK "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ServerAction(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("Stop", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: cmds,
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd("Server", testServerCommand("root-volume=b:10G")),
			core.ExecBeforeCmd("scw instance server start {{ .Server.ID }} --wait"),
		),
		Cmd: `scw instance server stop {{ .Server.ID }} --wait`,
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				server := ctx.Result.(*instanceSDK.Server)

				assert.Equal(t, instanceSDK.ServerStatusStopped, server.Status)
			},
			core.TestCheckGolden(),
		),
		AfterFunc: core.AfterFuncCombine(
			core.ExecAfterCmd(
				"scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=all",
			),
		),
	}))

	t.Run("Stop and delete", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: cmds,
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd("Server", testServerCommand("root-volume=b:10G --wait")),
			core.ExecBeforeCmd("scw instance server start {{ .Server.ID }} --wait"),
		),
		Cmd: `scw instance server stop-and-delete {{ .Server.ID }}`,
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				server := ctx.Result.(*instanceSDK.Server)
				assert.Equal(t, instanceSDK.ServerStatusStopping, server.Status)

				_, err := instanceSDK.NewAPI(ctx.Client).
					WaitForServer(&instanceSDK.WaitForServerRequest{
						Zone:          server.Zone,
						ServerID:      server.ID,
						RetryInterval: core.DefaultRetryInterval,
					}, scw.WithContext(t.Context()))

				require.Error(t, err)
				assert.ErrorAs(t, err, new(*scw.ResourceNotFoundError))
			},
		),
	}))

	t.Run("Start Spot", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: instance.GetCommands(),
		BeforeFunc: core.ExecStoreBeforeCmd(
			"Server",
			testServerCommand("server-type=POP2-2C-8G root-volume=b:10G zone=pl-waw-3"),
		),
		Cmd: "scw instance server start-spot {{ .Server.ID }} zone=pl-waw-3 -w",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				server := ctx.Result.(*instanceSDK.Server)
				assert.NotNil(t, server.RuntimeInfo)
				assert.True(t, server.RuntimeInfo.Spot)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			core.ExecAfterCmd("scw instance server stop {{ .Server.ID }} zone=pl-waw-3 -w"),
			deleteServer(t, "Server"),
		),
	}))
}
