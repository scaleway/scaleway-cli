package instance_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/ipam/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/vpc/v2"
	"github.com/scaleway/scaleway-cli/v2/internal/testhelpers"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testZone = "fr-par-1"

func Test_Server_Create_WithIPs(t *testing.T) {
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
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 1)
				assert.True(t, server.PublicNetworkInterface.IPs[0].Default)
				assert.NotEmpty(t, server.PublicNetworkInterface.IPs[0].ProvisionedAddress)
				assert.False(t, server.PublicNetworkInterface.IPs[0].Dynamic)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer(t, "CmdResult"),
	}))

	t.Run("existing IP", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		BeforeFunc: createIPAMZonalIPv4("IPAMIP", testZone),
		Cmd:        testServerCommand("ip={{ .IPAMIPAddress }}"),
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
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
		AfterFunc: deleteServer(t, "CmdResult"),
	}))

	t.Run("existing IP ID", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		BeforeFunc: createIPAMZonalIPv4("IPAMIP", testZone),
		Cmd:        testServerCommand("ip={{ .IPAMIP.ID }}"),
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				ipamIPID := ctx.Meta.Render("{{ .IPAMIP.ID }}")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 1)
				assert.Equal(t, ipamIPID, server.PublicNetworkInterface.IPs[0].ID)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer(t, "CmdResult"),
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
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 1)
				assert.True(
					t,
					isIPAMIPv6(t, ctx, server.PublicNetworkInterface.IPs[0].ID, server.Zone),
				)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer(t, "CmdResult"),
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
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 2)

				ipV4 := server.PublicNetworkInterface.IPs[0]
				assert.NotEmpty(t, ipV4.ProvisionedAddress)
				assert.True(t, ipV4.Default)
				assert.False(t, isIPAMIPv6(t, ctx, ipV4.ID, server.Zone))

				ipV6 := server.PublicNetworkInterface.IPs[1]
				assert.NotEmpty(t, ipV6.ProvisionedAddress)
				assert.False(t, ipV6.Default)
				assert.True(t, isIPAMIPv6(t, ctx, ipV6.ID, server.Zone))
			},
		),
		AfterFunc: deleteServer(t, "CmdResult"),
	}))
}

func Test_Server_AttachIP(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("By ID", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			createIPAMZonalIPv4("IPAMIP", testZone),
			createServer("Server"),
		),
		Cmd: "scw instance server attach-ip server-id={{ .Server.ID }} ip-id={{ .IPAMIP.ID }} default=true",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				ipamIPID := ctx.Meta.Render("{{ .IPAMIP.ID }}")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 2)
				addedIP := server.PublicNetworkInterface.IPs[0] // attached as default IP so at index 0 instead of 1
				assert.Equal(t, ipamIPID, addedIP.ID)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer(t, "CmdResult"),
		),
	}))

	t.Run("By IP", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			createIPAMZonalIPv4("IPAMIP", testZone),
			createServer("Server"),
		),
		Cmd: "scw instance server attach-ip server-id={{ .Server.ID }} ip={{ .IPAMIPAddress }}",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 2)

				addedIP := server.PublicNetworkInterface.IPs[1]
				ipamIPID := ctx.Meta.Render("{{ .IPAMIP.ID }}")
				ipamIPAddr := ctx.Meta.Render("{{ .IPAMIP.Address }}")
				assert.Equal(t, ipamIPID, addedIP.ID)
				assert.Equal(t, ipamIPAddr, addedIP.ProvisionedAddress.String())
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer(t, "CmdResult"),
		),
	}))
}

func Test_Server_DetachIP(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("By ID", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			createIPAMZonalIPv4("IPAMIP1", testZone),
			createIPAMZonalIPv4("IPAMIP2", testZone),
			createIPAMZonalIPv4("IPAMIP3", testZone),
			core.ExecStoreBeforeCmd(
				"Server",
				testServerCommand("public-network-interface.ips.0.ipam-ip-id={{ .IPAMIP1.ID }} "+
					"public-network-interface.ips.1.ipam-ip-id={{ .IPAMIP2.ID }} "+
					"public-network-interface.ips.2.ipam-ip-id={{ .IPAMIP3.ID }} --wait"),
			),
		),
		Cmd: "scw instance server detach-ip server-id={{ .Server.ID }} ip={{ .IPAMIP2Address }}",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 2)
				assert.Equal(
					t,
					ctx.Meta.Render("{{ .IPAMIP1.ID }}"),
					server.PublicNetworkInterface.IPs[0].ID,
				)
				assert.Equal(
					t,
					ctx.Meta.Render("{{ .IPAMIP3.ID }}"),
					server.PublicNetworkInterface.IPs[1].ID,
				)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			ipam.DeleteIP("IPAMIP2"),
			deleteServer(t, "CmdResult"),
		),
	}))

	t.Run("By IP", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			ipam.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			createIPAMZonalIPv4("IPAMIP1", testZone),
			createIPAMZonalIPv4("IPAMIP2", testZone),
			createIPAMZonalIPv4("IPAMIP3", testZone),
			core.ExecStoreBeforeCmd(
				"Server",
				testServerCommand("public-network-interface.ips.0.ipam-ip-id={{ .IPAMIP1.ID }} "+
					"public-network-interface.ips.1.ipam-ip-id={{ .IPAMIP2.ID }} "+
					"public-network-interface.ips.2.ipam-ip-id={{ .IPAMIP3.ID }} --wait"),
			),
		),
		Cmd: "scw instance server detach-ip server-id={{ .Server.ID }} ip-id={{ (index .Server.PublicNetworkInterface.IPs 0).ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.NotNil(t, server.PublicNetworkInterface)
				assert.Len(t, server.PublicNetworkInterface.IPs, 2)
				assert.Equal(
					t,
					ctx.Meta.Render("{{ .IPAMIP2.ID }}"),
					server.PublicNetworkInterface.IPs[0].ID,
				)
				assert.Equal(
					t,
					ctx.Meta.Render("{{ .IPAMIP3.ID }}"),
					server.PublicNetworkInterface.IPs[1].ID,
				)
				assert.True(t, server.PublicNetworkInterface.IPs[0].Default)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			ipam.DeleteIP("IPAMIP1"),
			deleteServer(t, "CmdResult"),
		),
	}))
}

func Test_Server_PrivateNetworkInterface(t *testing.T) {
	cmds := instance.GetCommands()
	cmds.Merge(vpc.GetCommands())

	t.Run("Attach", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			testhelpers.CreatePN(),
			createServer("Server"),
			core.ExecStoreBeforeCmd(
				"PNI",
				"scw instance private-network-interface create private-network-id={{ .PN.ID }}",
			),
		),
		Cmd: "scw instance server attach-private-network-interface {{ .Server.ID }} private-network-interface-id={{ .PNI.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				pniID := ctx.Meta.Render("{{ .PNI.ID }}")

				assert.Len(t, server.PrivateNetworkInterfaces, 1)
				assert.Equal(t, pniID, server.PrivateNetworkInterfaces[0].ID)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer(t, "CmdResult"),
		),
	}))

	t.Run("Detach", core.Test(&core.TestConfig{
		Commands: cmds,
		BeforeFunc: core.BeforeFuncCombine(
			testhelpers.CreatePN(),
			createServer("Server"),
			createPrivateNetworkInterface("Server", "PN"),
		),
		Cmd: "scw instance server detach-private-network-interface {{ .Server.ID }} private-network-interface-id={{ .PNI.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.Len(t, server.PrivateNetworkInterfaces, 0)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer(t, "CmdResult"),
		),
	}))
}
