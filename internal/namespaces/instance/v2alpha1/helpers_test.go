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

	"github.com/scaleway/scaleway-cli/v2/core"
	instanceV1 "github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v1"
	instanceV2 "github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/api/block/v1"
	iam "github.com/scaleway/scaleway-sdk-go/api/iam/v1alpha1"
	instanceSDKV1 "github.com/scaleway/scaleway-sdk-go/api/instance/v1"
	instanceSDKV2 "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"golang.org/x/crypto/ssh"
)

//
// Server
//

func instanceV1AndV2Commands() *core.Commands {
	cmds := instanceV1.GetCommands()
	cmds.Merge(instanceV2.GetCommands())

	return cmds
}

// createServer creates a stopped ubuntu server without IP and
// register it in the context Meta at given metaKey
func createServerV1(metaKey string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(metaKey, testServerCommand("stopped=true image=ubuntu-jammy"))
}

// testServerCommand creates returns a create server command with the instance type and the given arguments
func testServerCommand(params string) string {
	baseCommand := "scw instance server create "
	if !strings.Contains(params, "ip=") {
		baseCommand += "ip=none "
	}
	if !strings.Contains(params, "image=") {
		baseCommand += "image=" + testImageLabelLatest + " "
	}
	if !strings.Contains(params, "type=") {
		baseCommand += "type=DEV1-S "
	}

	return baseCommand + params
}

// testServerCommandV2 returns a command that creates a server according to the parameters,
// or by default a DEV1-S with the latest ubuntu
func testServerCommandV2(params string) string {
	baseCommand := "scw instance server create "
	if !strings.Contains(params, "image=") {
		baseCommand += "image=" + testImageLabelLatest + " "
	}
	if !strings.Contains(params, "type=") {
		baseCommand += "server-type=DEV1-S "
	}

	return baseCommand + params
}

func getServerFromMeta(meta core.TestMetadata, metaKey string) *instanceSDKV1.Server {
	switch resp := meta[metaKey].(type) {
	case *instanceSDKV1.Server:
		return resp
	case *instanceV1.ServerWithWarningsResponse:
		return resp.Server
	default:
		return nil
	}
}

func getServerV2FromMeta(meta core.TestMetadata, metaKey string) *instanceSDKV2.Server {
	switch resp := meta[metaKey].(type) {
	case *instanceSDKV2.Server:
		return resp
	case *instanceV2.ServerWithWarningsResponse:
		return resp.Server
	default:
		return nil
	}
}

func testServerLocalVolumesSize(index int, expectedSize scw.Size) core.TestCheck {
	return func(t *testing.T, ctx *core.CheckFuncCtx) {
		t.Helper()

		assert.NotNil(t, ctx.Result)
		server := ctx.Result.(*instanceV2.ServerWithWarningsResponse).Server

		if index >= len(server.Volumes) {
			t.Errorf("no volume was found at index %d", index)
		}
		volumeID := server.Volumes[index].ID
		volume, err := instanceSDKV2.NewVolumeAPI(ctx.Client).
			GetVolume(&instanceSDKV2.VolumeAPIGetVolumeRequest{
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
		server := ctx.Result.(*instanceV2.ServerWithWarningsResponse).Server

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

// deleteServerV1 deletes a v1 server and its attached IP and volumes
// previously registered in the context Meta at metaKey.
func deleteServerV1(metaKey string) core.AfterFunc {
	return func(ctx *core.AfterFuncCtx) error {
		server := getServerFromMeta(ctx.Meta, metaKey)
		if server.State == instanceSDKV1.ServerStateRunning {
			err := core.ExecAfterCmd(
				fmt.Sprintf(
					"scw instance server stop -w {{ .%s.ID }} zone=%s",
					metaKey,
					server.Zone,
				),
			)(
				ctx,
			)
			if err != nil {
				return err
			}
		}

		return core.ExecAfterCmd(fmt.Sprintf(
			"scw instance server delete {{ .%s.ID }} with-ip=true with-volumes=all zone=%s",
			metaKey,
			server.Zone,
		),
		)(
			ctx,
		)
	}
}

// deleteServerV2 deletes a v2 server and all its attached resources (IPs, volumes, private-network-interfaces)
// previously registered in the context Meta at metaKey.
func deleteServerV2(metaKey string) core.AfterFunc {
	return func(ctx *core.AfterFuncCtx) error {
		server := getServerV2FromMeta(ctx.Meta, metaKey)

		cmd := "scw instance server "
		if server.Status == instanceSDKV2.ServerStatusStarted ||
			server.Status == instanceSDKV2.ServerStatusStarting {
			cmd += "stop-and-delete -w "
		} else {
			cmd += "delete "
		}

		cmd += fmt.Sprintf("{{ .%s.ID }} ", metaKey) +
			"delete-all-ips=true delete-all-volumes=true keep-all-private-nics=false"

		return core.ExecAfterCmd(cmd)(ctx)
	}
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
		server := ctx.ExecuteCmd(strings.Split(cmd, " "))
		createServerResponse := server.(*instanceV2.ServerWithWarningsResponse)
		serverID := createServerResponse.Server.ID
		volume := createServerResponse.Server.Volumes[0]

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
