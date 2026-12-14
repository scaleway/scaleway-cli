package instance_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v1"
	instanceV2 "github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	"github.com/scaleway/scaleway-cli/v2/internal/testhelpers"
	block "github.com/scaleway/scaleway-sdk-go/api/block/v1"
	instanceSDK "github.com/scaleway/scaleway-sdk-go/api/instance/v1"
	instanceSDKV2 "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/require"
)

//
// Commands
//

func instanceV1AndV2Commands() *core.Commands {
	cmds := instance.GetCommands()
	cmds.Merge(instanceV2.GetCommands())

	return cmds
}

//
// Server
//

// createServer creates a stopped ubuntu server without IP and
// register it in the context Meta at given metaKey
//
//nolint:unparam
func createServer(metaKey string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(metaKey, testServerCommand("stopped=true image=ubuntu-jammy"))
}

// testServerCommand creates returns a create server command with the instance type and the given arguments
func testServerCommand(params string) string {
	baseCommand := "scw instance server create "
	if !strings.Contains(params, "ip=") {
		baseCommand += "ip=none "
	}
	if !strings.Contains(params, "image=") {
		baseCommand += "image=ubuntu_jammy "
	}
	if !strings.Contains(params, "type=") {
		baseCommand += "type=DEV1-S "
	}

	return baseCommand + params
}

func startServer(metaKey string) core.BeforeFunc {
	return core.ExecBeforeCmd(fmt.Sprintf("scw instance server start -w {{ .%s.ID }}", metaKey))
}

func getServerFromMeta(meta core.TestMetadata, metaKey string) *instanceSDK.Server {
	switch resp := meta[metaKey].(type) {
	case *instanceSDK.Server:
		return resp
	case *instance.ServerWithWarningsResponse:
		return resp.Server
	default:
		return nil
	}
}

// deleteServer deletes a server and its attached IP and volumes
// previously registered in the context Meta at metaKey.
//
//nolint:unparam
func deleteServer(metaKey string) core.AfterFunc {
	return func(ctx *core.AfterFuncCtx) error {
		server := getServerFromMeta(ctx.Meta, metaKey)
		if server.State == instanceSDK.ServerStateRunning {
			err := core.ExecAfterCmd("scw instance server stop -w {{ ." + metaKey + ".ID }}")(ctx)
			if err != nil {
				return err
			}
		}

		return core.ExecAfterCmd(
			"scw instance server delete {{ ." + metaKey + ".ID }} with-ip=true with-volumes=all",
		)(
			ctx,
		)
	}
}

func stopAndDeleteServer() core.AfterFunc {
	return func(ctx *core.AfterFuncCtx) error {
		return core.ExecAfterCmd(
			"scw instance server stop-and-delete -w {{ .Server.ID }} delete-all-ips=true delete-all-volumes=true",
		)(
			ctx,
		)
	}
}

//
// Volume
//

// createVolume creates a volume of the given size and type and
// register it in the context Meta at "Volume".
func createVolume(
	sizeInGb int,
) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		cmd := fmt.Sprintf(
			"scw instance volume create name=cli-test size=%dGB volume-type=l_ssd",
			sizeInGb,
		)
		res := ctx.ExecuteCmd(strings.Split(cmd, " "))
		ctx.Meta["Volume"] = res.(*instanceSDKV2.Volume)

		return nil
	}
}

// deleteVolume deletes a volume previously registered in the context Meta at "Volume".
func deleteVolume() core.AfterFunc {
	return core.ExecAfterCmd("scw instance volume delete {{ .Volume.ID }}")
}

// createSbsVolume creates a volume of the given size and
// register it in the context Meta at "Volume".
func createSbsVolume(sizeInGb int) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		cmd := fmt.Sprintf(
			"scw block volume create name=%s from-empty.size=%dGB perf-iops=5000 -w",
			ctx.T.Name(),
			sizeInGb,
		)
		res := ctx.ExecuteCmd(strings.Split(cmd, " "))
		volume := res.(*block.Volume)
		ctx.Meta["Volume"] = volume

		return nil
	}
}

// createNonEmptyLocalVolume creates a server with a local root volume of the given size and registers the volume in
// the context Meta at metaKey. The volume is then detached, and the server deleted, leaving a non-empty volume
// ready to be snapshot, or any other use case that requires a non-empty local volume.
func createNonEmptyLocalVolume(metaKey string, sizeInGB int) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		cmd := fmt.Sprintf(
			"scw instance server create type=DEV1-S ip=none root-volume=local:%dGB stopped=true",
			sizeInGB,
		)
		server := ctx.ExecuteCmd(strings.Split(cmd, " "))
		createServerResponse := server.(*instance.ServerWithWarningsResponse)
		serverID := createServerResponse.Server.ID
		volume := createServerResponse.Server.Volumes["0"]
		ctx.Meta[metaKey] = volume

		cmd = "scw instance server detach-volume volume-id=" + volume.ID + " server-id=" + serverID
		_ = ctx.ExecuteCmd(strings.Split(cmd, " "))

		cmd = "scw instance server delete " + serverID
		_ = ctx.ExecuteCmd(strings.Split(cmd, " "))

		return nil
	}
}

//
// IP
//

// createIP creates an IP and register it in the context Meta at metaKey.
func createIP(metaKey string) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		res := ctx.ExecuteCmd(strings.Split("scw instance ip create", " "))
		createIPResponse := res.(*instanceSDK.CreateIPResponse)
		ctx.Meta[metaKey] = createIPResponse.IP

		return nil
	}
}

// deleteIP deletes an IP previously registered in the context Meta at metaKey.
func deleteIP(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd("scw instance ip delete {{ ." + metaKey + ".Address }}")
}

//
// Placement Group
//

// createPlacementGroup creates a placement group and
// register it in the context Meta at metaKey.
func createPlacementGroup(metaKey string) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		res := ctx.ExecuteCmd(
			[]string{
				"scw",
				"instance",
				"placement-group",
				"create",
				"policy-type=max_availability",
			},
		)
		createPlacementGroupResponse := res.(*instanceSDKV2.PlacementGroup)
		ctx.Meta[metaKey] = createPlacementGroupResponse

		return nil
	}
}

// deletePlacementGroup deletes a placement group
// previously registered in the context Meta at metaKey.
func deletePlacementGroup(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd("scw instance placement-group delete {{ ." + metaKey + ".ID }}")
}

//
// Snapshot
//

// deleteSnapshot deletes a snapshot previously registered in the context Meta at metaKey.
func deleteSnapshot(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd("scw instance snapshot delete {{ ." + metaKey + ".ID }}")
}

// deleteSnapshot deletes a snapshot previously registered in the context Meta at metaKey.
func deleteBlockSnapshot(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd("scw block snapshot delete {{ ." + metaKey + ".ID }}")
}

// testServerSBSVolumeSize checks the size of a volume in an instance server.
// The server must be returned by the given instanceFetcher function
func testServerFetcherSBSVolumeSize(
	volumeKey string,
	sizeInGB int,
	serverFetcher func(t *testing.T, ctx *core.CheckFuncCtx) *instanceSDK.Server,
) core.TestCheck {
	return func(t *testing.T, ctx *core.CheckFuncCtx) {
		t.Helper()
		server := serverFetcher(t, ctx)
		blockAPI := block.NewAPI(ctx.Client)
		serverVolume := testhelpers.MapTValue(t, server.Volumes, volumeKey)
		volume, err := blockAPI.GetVolume(&block.GetVolumeRequest{
			Zone:     server.Zone,
			VolumeID: serverVolume.ID,
		})
		require.NoError(t, err)

		require.Equal(
			t,
			scw.Size(sizeInGB)*scw.GB,
			volume.Size,
			"Size of volume should be %d GB",
			sizeInGB,
		)
	}
}

// testServerSBSVolumeSize checks the size of a volume in Result's server.
// The server must be returned as result of the test's Cmd
func testServerSBSVolumeSize(volumeKey string, sizeInGB int) core.TestCheck {
	return testServerFetcherSBSVolumeSize(
		volumeKey,
		sizeInGB,
		func(t *testing.T, ctx *core.CheckFuncCtx) *instanceSDK.Server {
			t.Helper()

			return testhelpers.Value[*instance.ServerWithWarningsResponse](t, ctx.Result).Server
		},
	)
}

// testAttachVolumeServerSBSVolumeSize is the same as testServerSBSVolumeSize but the test's Cmd must be "scw instance server attach-volume"
func testAttachVolumeServerSBSVolumeSize(volumeKey string, sizeInGB int) core.TestCheck {
	return testServerFetcherSBSVolumeSize(
		volumeKey,
		sizeInGB,
		func(t *testing.T, ctx *core.CheckFuncCtx) *instanceSDK.Server {
			t.Helper()

			return testhelpers.Value[*instanceSDK.AttachVolumeResponse](t, ctx.Result).Server
		},
	)
}

func testServerUpdateServerSBSVolumeSize(volumeKey string, sizeInGB int) core.TestCheck {
	return testServerFetcherSBSVolumeSize(
		volumeKey,
		sizeInGB,
		func(t *testing.T, ctx *core.CheckFuncCtx) *instanceSDK.Server {
			t.Helper()

			return testhelpers.Value[*instance.ServerWithWarningsResponse](t, ctx.Result).Server
		},
	)
}
