package e2e_test

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/container/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/require"
)

const (
	logsTestRegion  = scw.RegionFrPar
	logsTestMessage = "scw-e2e-container-log"
)

// TestContainerLogsLive creates its own Serverless Container in SCW_E2E_PROJECT_ID.
// It uses SCW_ACCESS_KEY and SCW_SECRET_KEY and removes its namespace after the test.
func TestContainerLogsLive(t *testing.T) {
	projectID := os.Getenv("SCW_E2E_PROJECT_ID")
	if projectID == "" {
		t.Skip("set SCW_E2E_PROJECT_ID to run against Scaleway")
	}
	accessKey, secretKey := os.Getenv("SCW_ACCESS_KEY"), os.Getenv("SCW_SECRET_KEY")
	require.NotEmpty(t, accessKey, "set SCW_ACCESS_KEY for the live test")
	require.NotEmpty(t, secretKey, "set SCW_SECRET_KEY for the live test")

	bin := filepath.Join(t.TempDir(), "scw.exe")
	build := exec.CommandContext(t.Context(), "go", "build", "-o", bin, "./cmd/scw")
	build.Dir = "../.."
	buildOutput, err := build.CombinedOutput()
	requireNoLogSecret(t, secretKey, buildOutput)
	require.NoError(t, err, "%s", buildOutput)

	env := append(os.Environ(),
		"SCW_API_URL=https://api.scaleway.com",
		"SCW_DISABLE_CHECK_VERSION=true",
	)
	containerID := createLogsContainer(t, projectID, accessKey, secretKey, bin, env)

	// Ingest more logs than the limit used by the one-shot query below.
	checkLiveLogs(t, secretKey, bin, containerID, env)

	ctx, cancel := context.WithTimeout(t.Context(), 30*time.Second)
	defer cancel()

	recent := exec.CommandContext(ctx, bin, "container", "container", "logs", containerID,
		"region="+string(logsTestRegion), "entry-count=5", "-o", "human")
	recent.Env = env
	recentOutput, err := recent.CombinedOutput()
	requireNoLogSecret(t, secretKey, recentOutput)
	require.NoError(t, err, "%s", recentOutput)
	lines := strings.Split(strings.TrimSpace(string(recentOutput)), "\n")
	require.Len(t, lines, 6, "expected five log rows and a header")
	require.Contains(t, lines[0], "TIMESTAMP")
	require.Contains(t, lines[0], "RESOURCE INSTANCE")
	require.Contains(t, lines[0], "MESSAGE")
}

func createLogsContainer(
	t *testing.T,
	projectID, accessKey, secretKey, bin string,
	env []string,
) string {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 8*time.Minute)
	defer cancel()

	client, err := scw.NewClient(scw.WithAuth(accessKey, secretKey))
	require.NoError(t, err)

	api := container.NewAPI(client)
	namespace, err := api.CreateNamespace(&container.CreateNamespaceRequest{
		Region:    logsTestRegion,
		ProjectID: projectID,
		Name:      core.GetRandomName("logs-e2e"),
	}, scw.WithContext(ctx))
	require.NoError(t, err)
	namespaceID := namespace.ID
	t.Logf("created namespace %s", namespaceID)
	t.Cleanup(func() {
		ctx, cancel := context.WithTimeout(context.WithoutCancel(t.Context()), 5*time.Minute)
		defer cancel()

		del := exec.CommandContext(ctx, bin, "container", "namespace", "delete",
			namespaceID, "region="+string(logsTestRegion), "-w")
		del.Env = env
		output, err := del.CombinedOutput()
		requireNoLogSecret(t, secretKey, output)
		require.NoError(t, err, "deleting namespace %s: %s", namespaceID, output)
		t.Logf("deleted namespace %s", namespaceID)
	})

	namespace, err = api.WaitForNamespace(&container.WaitForNamespaceRequest{
		Region:      logsTestRegion,
		NamespaceID: namespaceID,
	}, scw.WithContext(ctx))
	require.NoError(t, err)
	require.Equal(t, container.NamespaceStatusReady, namespace.Status)

	const producer = `from http.server import BaseHTTPRequestHandler, HTTPServer
from threading import Thread
from time import sleep

class Handler(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()

server = HTTPServer(("0.0.0.0", 8080), Handler)
Thread(target=server.serve_forever, daemon=True).start()

while True:
    print("` + logsTestMessage + `", flush=True)
    sleep(3)
`
	create := exec.CommandContext(
		ctx,
		bin,
		"container",
		"container",
		"create",
		"namespace-id="+namespaceID,
		"region="+string(logsTestRegion),
		"name=log-producer",
		"image=docker.io/library/python:3.12-alpine",
		"privacy=private",
		"min-scale=1",
		"max-scale=1",
		"port=8080",
		"command.0=python",
		"args.0=-c",
		"args.1="+producer,
		"-w",
		"-o",
		"template={{ .ID }}",
	)
	create.Env = env
	var stderr bytes.Buffer
	create.Stderr = &stderr
	output, err := create.Output()
	requireNoLogSecret(t, secretKey, output, stderr.Bytes())
	require.NoError(t, err, "%s", stderr.Bytes())

	id := strings.TrimSpace(string(output))
	require.NotEmpty(t, id, "expected the container UUID")

	return id
}

func checkLiveLogs(t *testing.T, secretKey, bin, containerID string, env []string) {
	t.Helper()

	ctx, cancel := context.WithTimeout(t.Context(), 90*time.Second)
	defer cancel()

	stream := exec.CommandContext(ctx, bin, "container", "container", "logs", containerID,
		"region="+string(logsTestRegion), "stream=true", "time-span=1ns", "-o", "json")
	stream.Env = env
	var stdout, stderr bytes.Buffer
	stream.Stderr = &stderr

	pipe, err := stream.StdoutPipe()
	require.NoError(t, err)

	lastTimestamp := time.Now()
	require.NoError(t, stream.Start())

	output := io.TeeReader(pipe, &stdout)
	scanner := bufio.NewScanner(output)
	scanner.Buffer(nil, 1<<20)
	const expectedLogs = 6
	received := 0
	for scanner.Scan() {
		var entry struct {
			Timestamp time.Time `json:"timestamp"`
			Message   string    `json:"message"`
		}
		if err := json.Unmarshal(scanner.Bytes(), &entry); err != nil {
			break
		}
		if entry.Timestamp.After(lastTimestamp) && entry.Message == logsTestMessage {
			received++
			lastTimestamp = entry.Timestamp
		}

		if received == expectedLogs {
			break
		}
	}
	cancel()
	_, _ = io.Copy(io.Discard, output)
	waitErr := stream.Wait()

	requireNoLogSecret(t, secretKey, stdout.Bytes(), stderr.Bytes())
	require.Equal(
		t,
		expectedLogs,
		received,
		"unexpected count of live fixture logs (%v, %v): %s",
		scanner.Err(),
		waitErr,
		stderr.Bytes(),
	)
}

func requireNoLogSecret(t *testing.T, key string, outputs ...[]byte) {
	t.Helper()
	for _, output := range outputs {
		require.False(t, bytes.Contains(output, []byte(key)), "the CLI exposed the IAM secret key")
	}
}
