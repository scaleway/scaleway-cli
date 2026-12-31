package instance_test

import (
	"crypto/rand"
	"crypto/rsa"
	"encoding/pem"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	instance "github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/api/block/v1"
	iam "github.com/scaleway/scaleway-sdk-go/api/iam/v1alpha1"
	instanceSDK "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	ipamSDK "github.com/scaleway/scaleway-sdk-go/api/ipam/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"golang.org/x/crypto/ssh"
)

//
// Server
//

// createServer creates a stopped ubuntu server without IP and
// register it in the context Meta at given metaKey
func createServer(metaKey string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(metaKey, testServerCommand(""))
}

// testServerCommand returns a command that creates a server according to the parameters,
// or by default a DEV1-S with the latest ubuntu
func testServerCommand(params string) string {
	baseCommand := "scw instance server create "
	if !strings.Contains(params, "image=") {
		baseCommand += "image=" + testImageLabelLatest + " "
	}
	if !strings.Contains(params, "type=") {
		baseCommand += "server-type=DEV1-S "
	}

	return baseCommand + params
}

func getServerFromMetaOrFail(
	t *testing.T,
	meta core.TestMetadata,
	metaKey string,
) *instanceSDK.Server {
	t.Helper()

	switch resp := meta[metaKey].(type) {
	case *instanceSDK.Server:
		return resp
	case *instance.ServerWithWarningsResponse:
		return resp.Server
	case nil:
		t.Errorf("server in meta at %q is nil", metaKey)
	default:
		t.Errorf("unexpected type for server in meta at %q: %T", metaKey, resp)
	}

	t.Fail()

	return nil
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

// deleteServer deletes a server and all its attached resources (IPs, volumes, private-network-interfaces)
// previously registered in the context Meta at metaKey.
func deleteServer(metaKey string) core.AfterFunc {
	return func(ctx *core.AfterFuncCtx) error {
		server := getServerFromMeta(ctx.Meta, metaKey)
		if server == nil {
			return fmt.Errorf("could not find any server at meta key %q", metaKey)
		}

		cmd := "scw instance server "
		if server.Status == instanceSDK.ServerStatusStarted ||
			server.Status == instanceSDK.ServerStatusStarting {
			cmd += "stop-and-delete -w "
		} else {
			cmd += "delete "
		}

		cmd += fmt.Sprintf("{{ .%s.ID }} ", metaKey) +
			"delete-all-ips=true delete-all-volumes=true keep-all-private-nics=false"

		return core.ExecAfterCmd(cmd)(ctx)
	}
}

// Server volumes

func testServerLocalVolumesSize(index int, expectedSize scw.Size) core.TestCheck {
	return func(t *testing.T, ctx *core.CheckFuncCtx) {
		t.Helper()

		assert.NotNil(t, ctx.Result)
		server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

		if index >= len(server.Volumes) {
			t.Errorf("no volume was found at index %d", index)
		}
		volumeID := server.Volumes[index].ID
		volume, err := instanceSDK.NewVolumeAPI(ctx.Client).
			GetVolume(&instanceSDK.VolumeAPIGetVolumeRequest{
				Zone:     server.Zone,
				VolumeID: volumeID,
			}, scw.WithContext(t.Context()))
		if err != nil {
			t.Fatal(err)
		}

		assert.Equal(
			t,
			expectedSize,
			volume.Size,
			"Size of volume %d should be %d GB", index, expectedSize/scw.GB,
		)
	}
}

func testServerBlockVolumesSize(index int, expectedSize scw.Size) core.TestCheck {
	return func(t *testing.T, ctx *core.CheckFuncCtx) {
		t.Helper()

		assert.NotNil(t, ctx.Result)
		server := getServerFromMetaOrFail(t, ctx.Meta, "CmdResult")

		if index >= len(server.Volumes) {
			t.Errorf("no volume was found at index %d", index)
		}
		volumeID := server.Volumes[index].ID
		volume, err := block.NewAPI(ctx.Client).
			GetVolume(&block.GetVolumeRequest{
				Zone:     server.Zone,
				VolumeID: volumeID,
			}, scw.WithContext(t.Context()))
		if err != nil {
			t.Fatal(err)
		}

		assert.Equal(
			t,
			expectedSize,
			volume.Size,
			"Size of volume %d should be %d GB, got %d GB",
			index,
			expectedSize/scw.GB,
			volume.Size/scw.GB,
		)
	}
}

// Server IPs

// createIPAMZonalIPv4 creates a public IPAM IPv4 address and stores it at metaKey.
// It also stores the IP address (without the mask) at "$metaKeyAddress".
//
//nolint:unparam
func createIPAMZonalIPv4(metaKey string, zone string) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		err := core.ExecStoreBeforeCmd(
			metaKey,
			"scw ipam ip create source.zonal="+zone,
		)(ctx)
		if err != nil {
			return err
		}

		address := ctx.Meta.Render(fmt.Sprintf("{{ .%s.Address }}", metaKey))
		ctx.Meta[metaKey+"Address"] = strings.TrimSuffix(address, "/32")

		return nil
	}
}

func isIPAMIPv6(t *testing.T, ctx *core.CheckFuncCtx, ipID string, zone scw.Zone) bool {
	t.Helper()

	region, _ := zone.Region()
	ipamIP, err := ipamSDK.NewAPI(ctx.Client).GetIP(&ipamSDK.GetIPRequest{
		Region: region,
		IPID:   ipID,
	}, scw.WithContext(t.Context()))
	if err != nil {
		t.Error(err)
	}

	return ipamIP.IsIPv6
}

// Server Windows RDP Password

func waitAndAssertRdpPassword(t *testing.T, api *instanceSDK.API, server *instanceSDK.Server) {
	retryInterval := 20 * time.Second
	if core.DefaultRetryInterval != nil {
		retryInterval = *core.DefaultRetryInterval
	}

	timeout := time.NewTimer(10 * time.Minute)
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
}

//
// Placement Group
//

// createPlacementGroup creates a placement group and registers it in the context Meta at metaKey.
func createPlacementGroup(metaKey string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(
		metaKey,
		"scw instance placement-group create policy-type=max_availability",
	)
}

func deletePlacementGroup(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd(
		fmt.Sprintf("scw instance placement-group delete {{ .%s.ID }}", metaKey),
	)
}

//
// Private Network Interface
//

//nolint:unparam
func createPrivateNetworkInterface(serverMetaKey, privateNetworkMetaKey string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(
		"PNI",
		fmt.Sprintf(
			"scw instance private-network-interface create server-id={{ .%s.ID }} private-network-id={{ .%s.ID }}",
			serverMetaKey,
			privateNetworkMetaKey,
		),
	)
}

//
// Snapshot
//

// createSnapshot create an instance snapshot from a local volume at volumeMetaKey, and stores it at metaKey.
func createSnapshot(metaKey, volumeMetaKey string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(
		metaKey,
		fmt.Sprintf(
			"scw instance snapshot create base-volume-id={{ .%s.ID }}", volumeMetaKey,
		),
	)
}

// deleteSnapshot deletes a snapshot previously registered in the context Meta at metaKey.
func deleteSnapshot(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd(
		fmt.Sprintf("scw instance snapshot delete {{ .%s.ID }}", metaKey),
	)
}

// deleteSnapshot deletes a snapshot previously registered in the context Meta at metaKey.
func deleteBlockSnapshot(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd("scw block snapshot delete {{ ." + metaKey + ".ID }}")
}

//
// SSH Key
//

// tryLoadKey will try to load an RSA SSH Key from given path.
// If not found, it will generate the key and create the file.
func loadRSASSHKey(path string) (*rsa.PrivateKey, error) {
	pemContent, err := os.ReadFile(path)
	if err != nil && !os.IsNotExist(err) {
		return nil, fmt.Errorf("failed to read test key: %w", err)
	}

	if *core.UpdateCassettes {
		privateKey, err := rsa.GenerateKey(rand.Reader, 2048)
		if err != nil {
			return nil, fmt.Errorf("failed to generate key: %w", err)
		}
		privatePEM, err := ssh.MarshalPrivateKey(
			privateKey,
			"test-cli-instance-server-get-rdp-password",
		)
		if err != nil {
			return nil, fmt.Errorf("failed to marshal private key: %w", err)
		}
		pemContent = pem.EncodeToMemory(privatePEM)
		err = os.WriteFile(path, pemContent, 0o600)
		if err != nil {
			return nil, fmt.Errorf("failed to save test key: %w", err)
		}
	} else if len(pemContent) == 0 {
		return nil, errors.New("empty test key, should be updated with cassettes")
	}

	key, err := ssh.ParseRawPrivateKey(pemContent)
	if err != nil {
		return nil, fmt.Errorf("failed to parse test key: %w", err)
	}

	privateKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf(
			"failed to assert private key type, expected *rsa.PrivateKey, got: %v",
			reflect.TypeOf(privateKey),
		)
	}

	return privateKey, nil
}

// generateRSASSHKey generates an RSA SSH Key and upload it to IAM.
// IAMSSHKey object is stored in metaKey.
func generateRSASSHKey(metaKey string) func(beforeFunc *core.BeforeFuncCtx) error {
	return func(ctx *core.BeforeFuncCtx) error {
		privateKey, err := loadRSASSHKey("testfixture/id_rsa")
		if err != nil {
			return fmt.Errorf("failed to load private key: %w", err)
		}
		privatePEM, err := ssh.MarshalPrivateKey(
			privateKey,
			"test-cli-instance-server-get-rdp-password",
		)
		if err != nil {
			return fmt.Errorf("failed to marshal private key: %w", err)
		}
		publicKey, err := ssh.NewPublicKey(privateKey.Public())
		if err != nil {
			return fmt.Errorf("failed to load public key: %w", err)
		}
		authorizedKey := ssh.MarshalAuthorizedKey(publicKey)

		sshDir := filepath.Join(ctx.OverrideEnv["HOME"], ".ssh")
		err = os.MkdirAll(sshDir, 0o700)
		if err != nil {
			return fmt.Errorf("failed to create directory %q: %w", sshDir, err)
		}

		err = os.WriteFile(filepath.Join(sshDir, "id_rsa"), pem.EncodeToMemory(privatePEM), 0o600)
		if err != nil {
			return fmt.Errorf("failed to write private key: %w", err)
		}
		err = os.WriteFile(filepath.Join(sshDir, "id_rsa.pub"), authorizedKey, 0o600)
		if err != nil {
			return fmt.Errorf("failed to write public key: %w", err)
		}

		api := iam.NewAPI(ctx.Client)
		projectID, exists := ctx.Client.GetDefaultProjectID()
		if !exists {
			return errors.New("missing project id")
		}
		key, err := api.CreateSSHKey(&iam.CreateSSHKeyRequest{
			Name:      "test-cli-instance-server-rdp-password",
			PublicKey: string(authorizedKey),
			ProjectID: projectID,
		})
		if err != nil {
			return fmt.Errorf("failed to create iam ssh key: %w", err)
		}

		ctx.Meta[metaKey] = key

		return nil
	}
}

//
// Volume
//

// createNonEmptyLocalVolume creates a server with a local root volume of the given size and registers the volume in
// the context Meta at metaKey. The volume is then detached, and the server deleted, leaving a non-empty volume
// ready to be snapshot, or any other use case that requires a non-empty local volume.
func createNonEmptyLocalVolume(metaKey string, sizeInGB int) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		cmd := fmt.Sprintf(
			"scw instance server create server-type=DEV1-S root-volume=local:%dGB image=%s",
			sizeInGB,
			testImageLabelLatest,
		)
		createServerResponse := ctx.ExecuteCmd(strings.Split(cmd, " "))
		server := createServerResponse.(*instance.ServerWithWarningsResponse)
		serverID := server.ID
		volume := server.Volumes[0]

		ctx.Meta[metaKey] = volume

		cmd = "scw instance server detach-volume volume-id=" + volume.ID + " server-id=" + serverID
		_ = ctx.ExecuteCmd(strings.Split(cmd, " "))

		cmd = "scw instance server delete " + serverID
		_ = ctx.ExecuteCmd(strings.Split(cmd, " "))

		return nil
	}
}

// createLocalVolume creates an empty local volume of the given size and registers it in the context Meta at metaKey.
func createLocalVolume(metaKey string, sizeInGB int) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(metaKey, fmt.Sprintf(
		"scw instance volume create volume-type=l_ssd size=%dGB",
		sizeInGB,
	))
}

// createSbsVolume creates a volume of the given size and registers it in the context Meta at "Volume".
func createBlockVolume(sizeInGb int) core.BeforeFunc {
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

// deleteVolume deletes a volume previously registered in the context Meta at "Volume".
func deleteVolume(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd(fmt.Sprintf("scw instance volume delete {{ .%s.ID }}", metaKey))
}

// func instanceV1AndV2Commands() *core.Commands {
//	cmds := instanceV1.GetCommands()
//	cmds.Merge(instance.GetCommands())
//
//	return cmds
//}

// func getServerFromMeta(meta core.TestMetadata, metaKey string) *instanceSDKV1.Server {
//	switch resp := meta[metaKey].(type) {
//	case *instanceSDKV1.Server:
//		return resp
//	case *instanceV1.ServerWithWarningsResponse:
//		return resp.Server
//	default:
//		return nil
//	}
//}

// deleteServerV1 deletes a v1 server and its attached IP and volumes
// previously registered in the context Meta at metaKey.
// func deleteServerV1(metaKey string) core.AfterFunc {
//	return func(ctx *core.AfterFuncCtx) error {
//		server := getServerFromMeta(ctx.Meta, metaKey)
//		if server.State == instanceSDKV1.ServerStateRunning {
//			err := core.ExecAfterCmd(
//				fmt.Sprintf(
//					"scw instance server stop -w {{ .%s.ID }} zone=%s",
//					metaKey,
//					server.Zone,
//				),
//			)(
//				ctx,
//			)
//			if err != nil {
//				return err
//			}
//		}
//
//		return core.ExecAfterCmd(fmt.Sprintf(
//			"scw instance server delete {{ .%s.ID }} with-ip=true with-volumes=all zone=%s",
//			metaKey,
//			server.Zone,
//		),
//		)(
//			ctx,
//		)
//	}
//}
