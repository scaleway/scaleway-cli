package instance_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/ipam/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/testhelpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Server_Create_IPs(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("explicit new IP", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: cmds,
		Cmd:      testServerCommand("ip=new"),
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := testhelpers.Value[*instance.ServerWithWarningsResponse](
					t,
					ctx.Result,
				).Server
				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 1)
				assert.True(t, server.PublicNetworkInterface.IPs[0].Default)
				assert.NotEmpty(t, server.PublicNetworkInterface.IPs[0].ProvisionedAddress)
				assert.False(t, server.PublicNetworkInterface.IPs[0].Dynamic)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer("CmdResult"),
	}))

	t.Run("existing IP", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		BeforeFunc: createIPAMZonalIPv4("fr-par-1"),
		Cmd:        testServerCommand("ip={{ .IPAMIPAddress }}"),
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := testhelpers.Value[*instance.ServerWithWarningsResponse](
					t,
					ctx.Result,
				).Server
				ipamIPID := ctx.Meta.Render("{{ .IPAMIP.ID }}")
				ipamIPAddr := ctx.Meta.Render("{{ .IPAMIP.Address }}")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 1)
				assert.Equal(t, ipamIPID, server.PublicNetworkInterface.IPs[0].ID)
				assert.Equal(
					t,
					ipamIPAddr,
					server.PublicNetworkInterface.IPs[0].ProvisionedAddress.String(),
				)
				assert.True(t, server.PublicNetworkInterface.IPs[0].Default)
				assert.False(t, server.PublicNetworkInterface.IPs[0].Dynamic)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer("CmdResult"),
	}))

	t.Run("existing IP ID", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		BeforeFunc: createIPAMZonalIPv4("fr-par-1"),
		Cmd:        testServerCommand("ip={{ .IPAMIP.ID }}"),
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := testhelpers.Value[*instance.ServerWithWarningsResponse](
					t,
					ctx.Result,
				).Server
				ipamIPID := ctx.Meta.Render("{{ .IPAMIP.ID }}")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 1)
				assert.Equal(t, ipamIPID, server.PublicNetworkInterface.IPs[0].ID)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer("CmdResult"),
	}))

	t.Run("with ipv6", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: cmds,
		Cmd:      testServerCommand("ip=ipv6"),
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				require.NotNil(t, ctx.Result)
				server := testhelpers.Value[*instance.ServerWithWarningsResponse](
					t,
					ctx.Result,
				).Server
				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 1)
				assert.True(
					t,
					isIPAMIPv6(ctx, t, server.PublicNetworkInterface.IPs[0].ID, server.Zone),
				)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer("CmdResult"),
	}))

	t.Run("with ipv6 and ipv4", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: cmds,
		Cmd:      testServerCommand("ip=both"),
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := testhelpers.Value[*instance.ServerWithWarningsResponse](
					t,
					ctx.Result,
				).Server

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 2)

				ipV4 := server.PublicNetworkInterface.IPs[0]
				assert.NotEmpty(t, ipV4.ProvisionedAddress)
				assert.True(t, ipV4.Default)
				assert.False(t, isIPAMIPv6(ctx, t, ipV4.ID, server.Zone))

				ipV6 := server.PublicNetworkInterface.IPs[1]
				assert.NotEmpty(t, ipV6.ProvisionedAddress)
				assert.False(t, ipV6.Default)
				assert.True(t, isIPAMIPv6(ctx, t, ipV6.ID, server.Zone))
			},
		),
		AfterFunc: deleteServer("CmdResult"),
	}))
}
