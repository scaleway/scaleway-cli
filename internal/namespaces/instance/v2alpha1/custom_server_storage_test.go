package instance_test

import (
	"fmt"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/block/v1"
	file "github.com/scaleway/scaleway-cli/v2/internal/namespaces/file/v1alpha1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	blockSDK "github.com/scaleway/scaleway-sdk-go/api/block/v1"
	instanceSDK "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Server_Create_WithVolumes(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("valid single local volume", core.Test(&core.TestConfig{
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Commands: cmds,
		Cmd:      "scw instance server create server-type=DEV1-S root-volume=local:20GB image=" + testImageLabelLatest,
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			testServerLocalVolumesSize(0, 20*scw.GB),
		),
		AfterFunc: deleteServer("CmdResult"),
	}))

	t.Run("valid single local snapshot", core.Test(&core.TestConfig{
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
			deleteServer("Server"),
			deleteServer("CmdResult"),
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
		AfterFunc: deleteServer("CmdResult"),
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
			deleteServer("Server"),
			deleteServer("CmdResult"),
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
		AfterFunc: deleteServer("CmdResult"),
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
			createBlockVolume(20),
		),
		Cmd: "scw instance server create server-type=DEV1-S root-volume=b:10G additional-volumes.0={{ .Volume.ID }} image=" + testImageLabelLatest,
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.Len(t, server.Volumes, 2)
				volume := server.Volumes[1]
				assert.Equal(t, instanceSDK.ServerVolumeVolumeTypeSbs, volume.VolumeType)
				assert.Equal(t, ctx.Meta.Render("{{ .Volume.ID }}"), volume.ID)
			},
			core.TestCheckExitCode(0),
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("CmdResult"),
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
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.Len(t, server.Volumes, 2)
				volume := server.Volumes[1]
				assert.Equal(t, instanceSDK.ServerVolumeVolumeTypeSbs, volume.VolumeType)
				testServerBlockVolumesSize(0, 10*scw.GB)
				testServerBlockVolumesSize(1, 20*scw.GB)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("CmdResult"),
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
			createBlockVolume(20),
		),
		Cmd: "scw instance server create server-type=DEV1-S root-volume={{ .Volume.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			testServerBlockVolumesSize(0, 20*scw.GB),
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("CmdResult"),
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
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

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
			deleteServer("CmdResult"),
		),
	}))

	t.Run("boot on additional volume", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		Cmd: "scw instance server create server-type=MEMORY3-X2C-16G root-volume=s:40GB additional-volumes.0=b:20GB image=" + testImageLabelLatest,
		Check: func(t *testing.T, ctx *core.CheckFuncCtx) {
			t.Helper()

			assert.NotNil(t, ctx.Result)
			server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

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
}

func Test_Server_AttachVolume(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("Block", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			cmds,
			block.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			createBlockVolume(10),
			core.ExecStoreBeforeCmd("Server", testServerCommand("root-volume=l:20G")),
		),
		Cmd: "scw instance server attach-volume server-id={{ .Server.ID }} volume-id={{ .Volume.ID }} volume-type=sbs",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				volumeID := ctx.Meta.Render("{{ .Volume.ID }}")

				assert.Len(t, server.Volumes, 2)
				rootVolume := server.Volumes[1]
				assert.Equal(
					t,
					instanceSDK.ServerVolumeVolumeTypeSbs,
					rootVolume.VolumeType,
				)
				assert.Equal(t, volumeID, rootVolume.ID)
			},
			testServerLocalVolumesSize(0, 20*scw.GB),
			testServerBlockVolumesSize(1, 10*scw.GB),
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("CmdResult"),
		),
	}))

	t.Run("Local", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			createLocalVolume("LocalVol", 10),
			core.ExecStoreBeforeCmd(
				"Server",
				testServerCommand("server-type=DEV1-M root-volume=l:20G"),
			),
		),
		Cmd: "scw instance server attach-volume server-id={{ .Server.ID }} volume-id={{ .LocalVol.ID }} volume-type=l_ssd",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				volumeID := ctx.Meta.Render("{{ .LocalVol.ID }}")

				assert.Len(t, server.Volumes, 2)
				rootVolume := server.Volumes[1]
				assert.Equal(
					t,
					instanceSDK.ServerVolumeVolumeTypeLSSD,
					rootVolume.VolumeType,
				)
				assert.Equal(t, volumeID, rootVolume.ID)
			},
			testServerLocalVolumesSize(0, 20*scw.GB),
			testServerLocalVolumesSize(1, 10*scw.GB),
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("CmdResult"),
		),
	}))

	t.Run("Invalid", core.Test(&core.TestConfig{
		Commands:   instance.GetCommands(),
		BeforeFunc: createServer("Server"),
		Cmd: "scw instance server attach-volume server-id={{ .Server.ID }} volume-type=l_ssd " +
			"volume-id=11111111-1111-1111-1111-111111111111",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(1),
		),
		AfterFunc: deleteServer("Server"),
	}))
}

func Test_Server_DetachVolume(t *testing.T) {
	cmds := instance.GetCommands()

	t.Run("Block", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd(
			"Server",
			testServerCommand("root-volume=b:20G additional-volumes.0=b:10G --wait"),
		),
		Cmd: "scw instance server detach-volume server-id={{ .Server.ID }} volume-id={{ (index .Server.Volumes 1).ID }} --wait",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				additionalVolumeID := ctx.Meta.Render("{{ (index .Server.Volumes 1).ID }}")

				assert.Len(t, server.Volumes, 1)
				rootVolume := server.Volumes[0]
				assert.NotEqual(t, additionalVolumeID, rootVolume.ID)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("CmdResult"),
		),
	}))

	t.Run("Local", core.Test(&core.TestConfig{
		Commands: cmds,
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.ExecStoreBeforeCmd(
			"Server",
			testServerCommand(
				"server-type=DEV1-M root-volume=l:20G additional-volumes.0=l:10G --wait",
			),
		),
		Cmd: "scw instance server detach-volume server-id={{ .Server.ID }} volume-id={{ (index .Server.Volumes 1).ID }} --wait",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				additionalVolumeID := ctx.Meta.Render("{{ (index .Server.Volumes 1).ID }}")

				assert.Len(t, server.Volumes, 1)
				rootVolume := server.Volumes[0]
				assert.NotEqual(t, additionalVolumeID, rootVolume.ID)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("CmdResult"),
		),
	}))

	t.Run("Invalid", core.Test(&core.TestConfig{
		Commands:   instance.GetCommands(),
		BeforeFunc: createServer("Server"),
		Cmd:        "scw instance server detach-volume volume-id=11111111-1111-1111-1111-111111111111 server-id={{ .Server.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(1),
		),
		AfterFunc: deleteServer("Server"),
	}))
}

func Test_Server_Filesystem(t *testing.T) {
	t.Run("Attach", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			file.GetCommands(),
			instance.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd(
				"FileSystem",
				"scw file filesystem create name=cli-test-server-fs-attach size=100000000000",
			),
			core.ExecStoreBeforeCmd(
				"Server",
				"scw instance server create server-type=POP2-2C-8G root-volume=b:10G "+
					"public-network-interface.ips.0.new-ip.type=zonal_ipv4 image="+testImageLabelLatest,
			),
		),
		Cmd: "scw instance server attach-filesystem server-id={{ .Server.ID }} filesystem-id={{ .FileSystem.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")
				filesystemID := ctx.Meta.Render("{{ .FileSystem.ID }}")

				assert.Len(t, server.Filesystems, 1)
				assert.Equal(t, filesystemID, server.Filesystems[0].ID)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("Server"),
			core.ExecAfterCmd(
				"scw file filesystem delete {{ .FileSystem.ID }}",
			),
		),
	}))

	t.Run("Detach", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			file.GetCommands(),
			instance.GetCommands(),
		),
		OverrideEnv: map[string]string{
			config.ScwEnableInstanceV2Env: "true",
		},
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd(
				"FileSystem",
				"scw file filesystem create name=cli-test-server-fs-detach size=100000000000",
			),
			core.ExecStoreBeforeCmd(
				"Server",
				"scw instance server create server-type=POP2-2C-8G root-volume=b:10G "+
					"public-network-interface.ips.0.new-ip.type=zonal_ipv4 image="+testImageLabelLatest,
			),
			core.ExecStoreBeforeCmd(
				"Server",
				"scw instance server attach-filesystem {{ .Server.ID }} filesystem-id={{ .FileSystem.ID }}",
			),
		),
		Cmd: "scw instance server detach-filesystem server-id={{ .Server.ID }} filesystem-id={{ .FileSystem.ID }} -w",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				assert.NotNil(t, ctx.Result)
				server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

				assert.Empty(t, server.Filesystems)
			},
		),
		AfterFunc: core.AfterFuncCombine(
			deleteServer("Server"),
			core.ExecAfterCmd(
				"scw file filesystem delete {{ .FileSystem.ID }}",
			),
		),
	}))
}
