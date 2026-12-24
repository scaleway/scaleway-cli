package instance_test

import (
	"testing"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/block/v1"
	iamCLI "github.com/scaleway/scaleway-cli/v2/internal/namespaces/iam/v1alpha1"
	instance "github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/vpc/v2"
	"github.com/scaleway/scaleway-cli/v2/internal/testhelpers"
	blockSDK "github.com/scaleway/scaleway-sdk-go/api/block/v1"
	instanceSDK "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/api/ipam/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testImageLabelLatest = "ubuntu_resolute"

func Test_Server_Create(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("Simple", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Cmd: "scw instance server create server-type=DEV1-S name=cli-test-server-create tags.0=cli-test tags.1=server-create",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.Equal(t, "DEV1-S", server.ServerType)
				assert.Equal(t, "cli-test-server-create", server.Name)
				assert.Len(t, server.Tags, 2)
				assert.Equal(t, "cli-test", server.Tags[0])
				assert.Equal(t, "server-create", server.Tags[1])
			},
		),
		AfterFunc: deleteServer(t, "CmdResult"),
	}))

	t.Run("Placement Group", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd("PG", "scw instance placement-group create"),
		Cmd:        "scw instance server create server-type=DEV1-S placement-group-id={{ .PG.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				expectedPGID := ctx.Meta.Render("{{ .PG.ID }}")

				assert.Equal(t, "DEV1-S", server.ServerType)
				assert.Contains(t, server.Name, "cli-srv-")
				assert.NotNil(t, server.PlacementGroupID)
				assert.Equal(t, expectedPGID, *server.PlacementGroupID)
			},
		),
		AfterFunc: deleteServer(t, "CmdResult"),
	}))

	t.Run("Security Group", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd("SG", "scw instance security-group create"),
		Cmd:        "scw instance server create server-type=DEV1-S security-group-id={{ .SG.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				expectedSGID := ctx.Meta.Render("{{ .SG.ID }}")

				assert.Equal(t, "DEV1-S", server.ServerType)
				assert.Contains(t, server.Name, "cli-srv-")
				assert.NotNil(t, server.PublicNetworkInterface.SecurityGroupID)
				assert.Equal(t, expectedSGID, server.PublicNetworkInterface.SecurityGroupID)
			},
		),
		AfterFunc: deleteServer(t, "CmdResult"),
	}))

	t.Run("Rdp password", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			iamCLI.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			generateRSASSHKey("SSHKey"),
			core.ExecStoreBeforeCmd(
				"Server",
				"scw instance server create server-type=POP2-2C-8G-WIN image=windows_server_2022 root-volume=b:25G windows-rdp-ssh-key-id={{ .SSHKey.ID }}",
			),
		),
		Cmd: "scw instance server start {{ .Server.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				expectedSSHKeyID := ctx.Meta.Render("{{ .SSHKey.ID }}")

				assert.Equal(t, "POP2-2C-8G-WIN", server.ServerType)
				assert.NotNil(t, server.WindowsRdpPassword)
				assert.Equal(t, expectedSSHKeyID, server.WindowsRdpPassword.RdpSSHKeyID)

				api := instanceSDK.NewAPI(ctx.Client)

				retryInterval := 20 * time.Second
				if core.DefaultRetryInterval != nil {
					retryInterval = *core.DefaultRetryInterval
				}

				timeout := time.NewTimer(5 * time.Minute)
				defer timeout.Stop()

				for {
					var err error
					server, err = api.GetServer(&instanceSDK.GetServerRequest{
						Zone:     server.Zone,
						ServerID: server.ID,
					}, scw.WithContext(t.Context()))
					require.NoError(t, err)

					if server.WindowsRdpPassword != nil &&
						server.WindowsRdpPassword.EncryptedPassword != "" {
						break
					}

					select {
					case <-timeout.C:
						t.Fatalf("timed out waiting for RDP password of server %q", server.ID)
					case <-time.After(retryInterval):
					}
				}

				assert.NotEmpty(t, server.WindowsRdpPassword.EncryptedPassword)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer(t, "CmdResult"),
			core.ExecAfterCmd("scw iam ssh-key delete {{ .SSHKey.ID }}"),
		),
		TmpHomeDir: true,
	}))
}

func Test_Server(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("Get", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			vpc.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			testhelpers.CreatePN(),
			core.ExecStoreBeforeCmd(
				"Server",
				"scw instance server create server-type=DEV1-S root-volume=b:10G additional-volumes.0=l:20G "+
					"public-network-interface.ips.0.new-ip.type=zonal_ipv4 image="+testImageLabelLatest,
			),
			createPrivateNetworkInterface("Server", "PN"),
		),
		Cmd: "scw instance server get {{ .Server.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteServer(t, "Server"),
	}))

	t.Run("List", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			vpc.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			testhelpers.CreatePN(),
			core.ExecStoreBeforeCmd("Server1", testServerCommand("root-volume=l:20G")),
			createPrivateNetworkInterface("Server1", "PN"),
			core.ExecStoreBeforeCmd(
				"Server2",
				"scw instance server create server-type=DEV1-M image=debian_trixie",
			),
		),
		Cmd: "scw instance server list",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer(t, "Server1"),
			deleteServer(t, "Server2"),
		),
	}))
}

func Test_Server_Delete(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("with all volumes", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd(
			"Server",
			testServerCommand("additional-volumes.0=block:10G"),
		),
		Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=all`,
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
	}))

	// t.Run("only block volumes", core.Test(&core.TestConfig{ // TODO: need upstream fix
	//	Commands: cmds,
	//	OverrideEnv: map[string]string{
	//		config.ScwEnableInstanceV2Env: "true",
	//	},
	//	BeforeFunc: core.ExecStoreBeforeCmd(
	//		"Server",
	//		testServerCommand("root-volume=l:20G additional-volumes.0=block:10G"),
	//	),
	//	Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=block`,
	//	Check: core.TestCheckCombine(
	//		core.TestCheckGolden(),
	//		core.TestCheckExitCode(0),
	//	),
	//	AfterFunc: core.ExecAfterCmd(
	//		`scw instance volume delete {{ (index .Server.Volumes 0).ID }}`,
	//	),
	//}))

	// t.Run("only local volumes", core.Test(&core.TestConfig{ // TODO: need upstream fix
	//	Commands: core.NewCommandsMerge(
	//		block.GetCommands(),
	//		cmds,
	//	),
	//	OverrideEnv: map[string]string{
	//		config.ScwEnableInstanceV2Env: "true",
	//	},
	//	BeforeFunc: core.ExecStoreBeforeCmd(
	//		"Server",
	//		testServerCommand("root-volume=l:20G additional-volumes.0=block:10G"),
	//	),
	//	Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=local`,
	//	Check: core.TestCheckCombine(
	//		core.TestCheckGolden(),
	//		core.TestCheckExitCode(0),
	//	),
	//	AfterFunc: core.AfterFuncCombine(
	//		//core.ExecAfterCmd(
	//		//	`scw block volume wait terminal-status=available {{ (index .Server.Volumes 1).ID }}`,
	//		//),
	//		core.ExecAfterCmd(`scw block volume delete {{ (index .Server.Volumes 1).ID }}`),
	//	),
	//}))

	t.Run("with none volumes", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			block.GetCommands(),
			cmds,
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd(
			"Server",
			testServerCommand("root-volume=l:20G additional-volumes.0=block:10G"),
		),
		Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=none`,
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				api := instanceSDK.NewVolumeAPI(ctx.Client)
				server := getServerFromMetaOrFail(t, ctx.Meta, "Server")
				_, err := api.GetVolume(&instanceSDK.VolumeAPIGetVolumeRequest{
					VolumeID: server.Volumes[0].ID,
				}, scw.WithContext(t.Context()))
				assert.NoError(t, err)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			core.ExecAfterCmd(`scw instance volume delete {{ (index .Server.Volumes 0).ID }}`),
			core.ExecAfterCmd(`scw block volume delete {{ (index .Server.Volumes 1).ID }}`),
		),
	}))

	t.Run("with sbs volumes", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			block.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd(
				"BlockVolume",
				"scw block volume create perf-iops=5000 from-empty.size=10G name=cli-test-server-delete-with-sbs-volumes",
			),
			core.ExecStoreBeforeCmd("Server", testServerCommand("")),
			core.ExecBeforeCmd(
				"scw instance server attach-volume server-id={{ .Server.ID }} volume-id={{ .BlockVolume.ID }} volume-type=sbs",
			),
		),
		Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=all`,
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				api := blockSDK.NewAPI(ctx.Client)
				blockVolume := ctx.Meta["BlockVolume"].(*blockSDK.Volume)
				resp, err := api.GetVolume(&blockSDK.GetVolumeRequest{
					Zone:     blockVolume.Zone,
					VolumeID: blockVolume.ID,
				}, scw.WithContext(t.Context()))
				assert.Error(t, err, "%v", resp)
			},
		),
	}))

	t.Run("with multiple IPs", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: instance.GetCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd("Server", testServerCommand("ip=both root-volume=b:10G")),
		),
		Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=all`,
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				// Fetch the IPs of the deleted server from the meta
				require.NotNil(t, ctx.Meta["Server"])
				server := getServerFromMetaOrFail(t, ctx.Meta, "Server")
				api := ipam.NewAPI(ctx.Client)
				for _, ip := range server.PublicNetworkInterface.IPs {
					region, _ := server.Zone.Region()
					_, err := api.GetIP(&ipam.GetIPRequest{
						Region: region,
						IPID:   ip.ID,
					}, scw.WithContext(t.Context()))
					assert.Error(t, err, "expected IP to be deleted")
				}
			},
		),
	}))
}
