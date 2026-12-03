package instance_test

import (
	"fmt"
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
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const testImageLabelLatest = "ubuntu_resolute"

func Test_Server_Create(t *testing.T) {
	cmds := instanceV1AndV2Commands()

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

				server := getServerV2FromMeta(ctx.Meta, "CmdResult")

				assert.Equal(t, "DEV1-S", server.ServerType)
				assert.Equal(t, "cli-test-server-create", server.Name)
				assert.Len(t, server.Tags, 2)
				assert.Equal(t, "cli-test", server.Tags[0])
				assert.Equal(t, "server-create", server.Tags[1])
			},
		),
		AfterFunc: deleteServerV2("CmdResult"),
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

				server := getServerV2FromMeta(ctx.Meta, "CmdResult")
				expectedPGID := ctx.Meta.Render("{{ .PG.ID }}")

				assert.Equal(t, "DEV1-S", server.ServerType)
				assert.Contains(t, server.Name, "cli-srv-")
				assert.NotNil(t, server.PlacementGroupID)
				assert.Equal(t, expectedPGID, *server.PlacementGroupID)
			},
		),
		AfterFunc: deleteServerV2("CmdResult"),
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

				server := getServerV2FromMeta(ctx.Meta, "CmdResult")
				expectedSGID := ctx.Meta.Render("{{ .SG.ID }}")

				assert.Equal(t, "DEV1-S", server.ServerType)
				assert.Contains(t, server.Name, "cli-srv-")
				assert.NotNil(t, server.PublicNetworkInterface.SecurityGroupID)
				assert.Equal(t, expectedSGID, server.PublicNetworkInterface.SecurityGroupID)
			},
		),
		AfterFunc: deleteServerV2("CmdResult"),
	}))

	////
	// Volume use cases
	////

	t.Run("Volumes", func(t *testing.T) {
		t.Run("boot on additional volume", core.Test(&core.TestConfig{
			Commands: cmds,
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			Cmd: "scw instance server create server-type=MEMORY3-X2C-16G root-volume=s:40GB additional-volumes.0=b:20GB image=" + testImageLabelLatest,
			Check: func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				assert.NotNil(t, ctx.Result)
				server := ctx.Result.(*instance.ServerWithWarningsResponse).Server

				assert.Len(t, server.Volumes, 2)

				volumeID := server.Volumes[0].ID
				volume, err := instanceSDK.NewVolumeAPI(ctx.Client).
					GetVolume(&instanceSDK.VolumeAPIGetVolumeRequest{
						Zone:     server.Zone,
						VolumeID: volumeID,
					}, scw.WithContext(t.Context()))
				if err != nil {
					t.Fatal(err)
				}

				assert.Equal(t, 40*scw.GB, volume.Size)
			},
		}))
		t.Run("valid single local volume", core.Test(&core.TestConfig{
			Commands: cmds,
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			Cmd: "scw instance server create server-type=DEV1-S root-volume=local:20GB image=" + testImageLabelLatest,
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				testServerLocalVolumesSize(0, 20*scw.GB),
			),
			AfterFunc: deleteServerV2("CmdResult"),
		}))

		// t.Run("valid single local snapshot", core.Test(&core.TestConfig{
		//	Commands: cmds,
		//	OverrideEnv: map[string]string{
		//		config.ScwEnableInstanceV2Env: "true",
		//	},
		//	BeforeFunc: core.BeforeFuncCombine(
		//		core.ExecStoreBeforeCmd(
		//			"Server",
		//			"scw instance server create server-type=DEV1-S root-volume=local:20GB",
		//		),
		//		core.ExecStoreBeforeCmd(
		//			"Snapshot",
		//			`scw instance snapshot create volume-id={{ (index .Server.Volumes 0).ID }}`,
		//		),
		//	),
		//	Cmd: "scw instance server create server-type=DEV1-S root-volume=local:{{ .Snapshot.ID }} image="+testImageLabelLatest,
		//	Check: core.TestCheckCombine(
		//		core.TestCheckExitCode(0),
		//		testServerLocalVolumesSize(0, 20*scw.GB),
		//	),
		//	AfterFunc: core.AfterFuncCombine(
		//		deleteServerV2("Server"),
		//		deleteServerV2("CmdResult"),
		//		deleteSnapshot("Snapshot"),
		//	),
		// }))

		t.Run("valid single local snapshot without image", core.Test(&core.TestConfig{
			Commands: cmds,
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			BeforeFunc: core.BeforeFuncCombine(
				core.ExecStoreBeforeCmd(
					"Server",
					"scw instance server create server-type=DEV1-S root-volume=local:20GB image="+testImageLabelLatest,
				),
				core.ExecStoreBeforeCmd(
					"Snapshot",
					`scw instance snapshot create volume-id={{ (index .Server.Volumes 0).ID }}`,
				),
			),
			Cmd: "scw instance server create server-type=DEV1-S root-volume=local:{{ .Snapshot.ID }}",
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				testServerLocalVolumesSize(0, 20*scw.GB),
			),
			AfterFunc: core.AfterFuncCombine(
				deleteServerV2("Server"),
				deleteServerV2("CmdResult"),
				deleteSnapshot("Snapshot"),
			),
		}))

		t.Run("valid double local volumes", core.Test(&core.TestConfig{
			Commands: cmds,
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			Cmd: "scw instance server create server-type=DEV1-S root-volume=local:10GB additional-volumes.0=l:10G image=" + testImageLabelLatest,
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				testServerLocalVolumesSize(0, 10*scw.GB),
				testServerLocalVolumesSize(1, 10*scw.GB),
			),
			AfterFunc: deleteServerV2("CmdResult"),
		}))

		t.Run("valid double snapshot", core.Test(&core.TestConfig{
			Commands: core.NewCommandsMerge(
				cmds,
				block.GetCommands(),
			),
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			BeforeFunc: core.BeforeFuncCombine(
				core.ExecStoreBeforeCmd(
					"Server",
					fmt.Sprintf(
						"scw instance server create server-type=DEV1-S root-volume=block:20GB image=%s --wait",
						testImageLabelLatest,
					),
				),
				core.ExecStoreBeforeCmd(
					"Snapshot",
					`scw block snapshot create volume-id={{ (index .Server.Volumes 0).ID }} -w`,
				),
			),
			Cmd: "scw instance server create server-type=DEV1-S root-volume=block:{{ .Snapshot.ID }} additional-volumes.0=block:{{ .Snapshot.ID }}",
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				testServerBlockVolumesSize(0, 20*scw.GB),
				testServerBlockVolumesSize(1, 20*scw.GB),
			),
			AfterFunc: core.AfterFuncCombine(
				deleteServerV2("Server"),
				deleteServerV2("CmdResult"),
				deleteBlockSnapshot("Snapshot"),
			),
		}))

		t.Run("valid additional block volumes", core.Test(&core.TestConfig{
			Commands: cmds,
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			Cmd: "scw instance server create server-type=DEV1-S root-volume=b:10G additional-volumes.0=b:1G additional-volumes.1=b:5G additional-volumes.2=b:10G image=" + testImageLabelLatest,
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				testServerBlockVolumesSize(0, 10*scw.GB),
				testServerBlockVolumesSize(1, 1*scw.GB),
				testServerBlockVolumesSize(2, 5*scw.GB),
				testServerBlockVolumesSize(3, 10*scw.GB),
			),
			AfterFunc: deleteServerV2("CmdResult"),
		}))

		t.Run("sbs additional volumes from id", core.Test(&core.TestConfig{
			Commands: core.NewCommandsMerge(
				cmds,
				block.GetCommands(),
			),
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			BeforeFunc: core.BeforeFuncCombine(
				createSbsVolume(20),
			),
			Cmd: "scw instance server create server-type=DEV1-S root-volume=b:10G additional-volumes.0={{ .Volume.ID }} image=" + testImageLabelLatest,
			Check: core.TestCheckCombine(
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					assert.NotNil(t, ctx.Result)
					server := ctx.Result.(*instance.ServerWithWarningsResponse).Server

					assert.Len(t, server.Volumes, 2)
					volume := server.Volumes[1]
					assert.Equal(t, instanceSDK.ServerVolumeVolumeTypeSbs, volume.VolumeType)
					assert.Equal(t, ctx.Meta.Render("{{ .Volume.ID }}"), volume.ID)
				},
				core.TestCheckExitCode(0),
			),
			AfterFunc: core.AfterFuncCombine(
				deleteServerV2("CmdResult"),
			),
		}))

		t.Run("sbs additional volumes", core.Test(&core.TestConfig{
			Commands: cmds,
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			Cmd: "scw instance server create server-type=DEV1-S root-volume=b:10G additional-volumes.0=sbs:20G image=" + testImageLabelLatest,
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					assert.NotNil(t, ctx.Result)
					server := ctx.Result.(*instance.ServerWithWarningsResponse).Server

					assert.Len(t, server.Volumes, 2)
					volume := server.Volumes[1]
					assert.Equal(t, instanceSDK.ServerVolumeVolumeTypeSbs, volume.VolumeType)
					testServerBlockVolumesSize(0, 10*scw.GB)
					testServerBlockVolumesSize(1, 20*scw.GB)
				},
			),
			AfterFunc: core.AfterFuncCombine(
				deleteServerV2("CmdResult"),
			),
		}))

		t.Run("use sbs root volume", core.Test(&core.TestConfig{
			Commands: core.NewCommandsMerge(
				cmds,
				block.GetCommands(),
			),
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			BeforeFunc: core.BeforeFuncCombine(
				createSbsVolume(20),
			),
			Cmd: "scw instance server create server-type=DEV1-S root-volume={{ .Volume.ID }}",
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				testServerBlockVolumesSize(0, 20*scw.GB),
			),
			AfterFunc: core.AfterFuncCombine(
				deleteServerV2("CmdResult"),
			),
		}))

		t.Run("create sbs root volume with iops", core.Test(&core.TestConfig{
			Commands: core.NewCommandsMerge(
				cmds,
				block.GetCommands(),
			),
			OverrideEnv: map[string]string{
				config.ScwEnableInstanceV2Env: "true",
			},
			Cmd: "scw instance server create server-type=DEV1-S root-volume=sbs:20GB:15000 image=" + testImageLabelLatest,
			Check: core.TestCheckCombine(
				core.TestCheckExitCode(0),
				func(t *testing.T, ctx *core.CheckFuncCtx) {
					t.Helper()
					assert.NotNil(t, ctx.Result)
					server := ctx.Result.(*instance.ServerWithWarningsResponse).Server

					assert.Len(t, server.Volumes, 1)
					rootVolume := server.Volumes[0]
					assert.Equal(
						t,
						instanceSDK.ServerVolumeVolumeTypeSbs,
						rootVolume.VolumeType,
					)

					api := blockSDK.NewAPI(ctx.Client)
					vol, err := api.WaitForVolume(&blockSDK.WaitForVolumeRequest{
						VolumeID:      rootVolume.ID,
						Zone:          server.Zone,
						RetryInterval: core.DefaultRetryInterval,
					}, scw.WithContext(t.Context()))
					require.NoError(t, err)
					assert.NotNil(t, vol.Specs)
					assert.NotNil(t, vol.Specs.PerfIops)
					assert.Equal(t, uint32(15000), *vol.Specs.PerfIops)
				},
			),
			AfterFunc: core.AfterFuncCombine(
				deleteServerV2("CmdResult"),
			),
		}))
	})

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

				server := getServerV2FromMeta(ctx.Meta, "CmdResult")
				expectedSSHKeyID := ctx.Meta.Render("{{ .SSHKey.ID }}")

				assert.Equal(t, "POP2-2C-8G-WIN", server.ServerType)
				assert.NotNil(t, server.WindowsRdpPassword)
				assert.Equal(t, expectedSSHKeyID, server.WindowsRdpPassword.RdpSSHKeyID)

				api := instanceSDK.NewAPI(ctx.Client)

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
					case <-time.After(20 * time.Second):
					}
				}

				assert.NotEmpty(t, server.WindowsRdpPassword.EncryptedPassword)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServerV2("CmdResult"),
			core.ExecAfterCmd("scw iam ssh-key delete {{ .SSHKey.ID }}"),
		),
		TmpHomeDir: true,
	}))
}

func Test_Server(t *testing.T) {
	cmds := instanceV1AndV2Commands()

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
		AfterFunc: deleteServerV2("Server"),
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
			deleteServerV2("Server1"),
			deleteServerV2("Server2"),
		),
	}))
}

// These tests needs to be run in sequence
// since they are using the interactive print
func Test_ServerDelete(t *testing.T) {
	cmds := instanceV1AndV2Commands()

	t.Run("with all volumes", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd(
			"Server",
			testServerCommandV2("additional-volumes.0=block:10G"),
		),
		Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=all`,
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
	}))

	t.Run("only block volumes", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd(
			"Server",
			testServerCommandV2("root-volume=l:20G additional-volumes.0=block:10G"),
		),
		Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=block`,
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
		AfterFunc: core.ExecAfterCmd(
			`scw instance volume delete {{ (index .Server.Volumes 0).ID }}`,
		),
	}))

	// t.Run("only local volumes", core.Test(&core.TestConfig{ // TODO: need fix
	//	Commands: core.NewCommandsMerge(
	//		block.GetCommands(),
	//		cmds,
	//	),
	//	OverrideEnv: map[string]string{
	//		config.ScwEnableInstanceV2Env: "true",
	//	},
	//	BeforeFunc: core.ExecStoreBeforeCmd(
	//		"Server",
	//		testServerCommandV2("root-volume=l:20G additional-volumes.0=block:10G"),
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
	// }))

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
			testServerCommandV2("root-volume=l:20G additional-volumes.0=block:10G"),
		),
		Cmd: `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=none`,
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				api := instanceSDK.NewVolumeAPI(ctx.Client)
				server := ctx.Meta["Server"].(*instance.ServerWithWarningsResponse).Server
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
			core.ExecStoreBeforeCmd("Server", testServerCommandV2("")),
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

	// t.Run("with multiple IPs", core.Test(&core.TestConfig{ // TODO: uncomment when ip is handled
	//	Commands:   instance.GetCommands(),
	//	BeforeFunc: core.ExecStoreBeforeCmd("Server", testServerCommandV2("ip=both")),
	//	Cmd:        `scw instance server delete {{ .Server.ID }} delete-all-ips=true with-volumes=all`,
	//	Check: core.TestCheckCombine(
	//		core.TestCheckGolden(),
	//		core.TestCheckExitCode(0),
	//		func(t *testing.T, ctx *core.CheckFuncCtx) {
	//			t.Helper()
	//
	//			require.NotNil(t, ctx.Meta["Server"])
	//			server := ctx.Meta["Server"].(*instance.ServerWithWarningsResponse).Server
	//			assert.Len(t, server.PublicNetworkInterface.IPs, 2)
	//			api := ipam.NewAPI(ctx.Client)
	//			for _, ip := range server.PublicNetworkInterface.IPs {
	//				region, _ := server.Zone.Region()
	//				_, err := api.GetIP(&ipam.GetIPRequest{
	//					Region: region,
	//					IPID:   ip.ID,
	//				}, scw.WithContext(t.Context()))
	//				assert.Error(t, err, "expected IP to be deleted")
	//			}
	//		},
	//	),
	//	DisableParallel: true,
	// }))
}
