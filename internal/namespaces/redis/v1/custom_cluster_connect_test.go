package redis_test

import (
	"fmt"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/redis/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/testshared"
	redisSDK "github.com/scaleway/scaleway-sdk-go/api/redis/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// connectInterruptedClusterID is a syntactically valid uuid. The interrupted
// subtest references no template field resolved from the API, so it never
// calls the API and does not need a real cluster (it also passes in cassette
// update mode).
const connectInterruptedClusterID = "66666666-7777-8888-9999-000000000000"

// envRedisAuth returns the value of REDISCLI_AUTH in the child process
// environment, or "" if it is not set.
func envRedisAuth(cmd *exec.Cmd) string {
	for _, e := range cmd.Env {
		if v, ok := strings.CutPrefix(e, "REDISCLI_AUTH="); ok {
			return v
		}
	}

	return ""
}

// sharedConnectCluster is the cluster shared by the connect subtests.
// The first subtest to run creates it for real and caches the creation,
// the other subtests replay the cached creation and only wait on the
// real cluster, so one recording run creates a single cluster instead
// of one per subtest. In cassette replay mode every subtest replays
// the recorded creation from its own cassette. The cluster is
// destroyed when the last subtest finished, in cassette update mode
// only. TLS is enabled explicitly so the default template exercises
// the certificate download path.
var sharedConnectCluster = testshared.NewResource(
	"redis/v1/cluster-connect",
	destroyConnectCluster,
	testshared.Step{
		MetaKey: "Cluster",
		Cmd: "scw redis cluster create --wait name=cli-tests-connect-shared" +
			" version=" + redisTestVersion +
			" node-type=RED1-micro user-name=admin password=P@sSw0Rd tls-enabled=true",
	},
)

// destroyConnectCluster deletes the shared cluster, best-effort: a
// missing cluster (already cleaned up) and a missing meta (failed
// creation) are tolerated.
func destroyConnectCluster(ctx *testshared.DestroyCtx) error {
	cluster, ok := ctx.Meta["Cluster"].(redis.ClusterResult)
	if !ok || cluster.ID == "" {
		return nil
	}

	_, err := redisSDK.NewAPI(ctx.Client).DeleteCluster(&redisSDK.DeleteClusterRequest{
		Zone:      cluster.Zone,
		ClusterID: cluster.ID,
	})
	if core.IsNotFoundError(err) {
		return nil
	}

	return err
}

// checkNoCertLeftover asserts no temporary TLS certificate of the given
// cluster is left in os.TempDir. Connect calls write the certificate
// under a unique name per call, so this is only meaningful once all
// concurrent connect calls of the cluster completed.
func checkNoCertLeftover(t *testing.T, clusterID string) {
	t.Helper()

	// The connect command writes the certificate to os.TempDir() (custom_connect.go).
	matches, err := filepath.Glob(filepath.Join(
		os.TempDir(), //nolint:usetesting
		"redis-cert-"+clusterID+"-*.crt",
	))
	require.NoError(t, err)
	assert.Empty(t, matches, "temporary certificates must be removed")
}

func Test_ClusterConnect(t *testing.T) {
	// The subtests share one cluster, so no certificate of it may leak
	// once they all completed. The ID is captured by the "simple"
	// subtest, and parallel subtests have completed when the cleanup
	// runs.
	var clusterID string
	t.Cleanup(func() {
		if clusterID == "" {
			return
		}
		checkNoCertLeftover(t, clusterID)
	})

	t.Run("not-installed", core.Test(&core.TestConfig{
		Commands:   redis.GetCommands(),
		BeforeFunc: sharedConnectCluster.Before(),
		// No OverrideExec: the command really tries to exec a tool that does
		// not exist, and the child process must fail to start.
		Cmd: "scw redis cluster connect {{ .Cluster.ID }}" +
			` template="not-a-real-tool-xyz --host {{"{{"}}.Endpoint.Host{{"}}"}}"`,
		// The password prompt always fires, even with a custom template.
		PromptResponseMocks: []string{"P@sSw0Rd"},
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(1),
			core.TestCheckStderrContains(`exec: "not-a-real-tool-xyz": executable file not found`),
		),
	}))

	t.Run("simple", core.Test(&core.TestConfig{
		Commands:   redis.GetCommands(),
		BeforeFunc: sharedConnectCluster.Before(),
		// The default template must build the redis-cli invocation: host,
		// port, --tls, --cacert and --user. The password is not in the
		// command: it must be exported as REDISCLI_AUTH.
		// No password=: the user is prompted.
		Cmd:                 "scw redis cluster connect {{ .Cluster.ID }}",
		PromptResponseMocks: []string{"P@sSw0Rd"},
		OverrideExec: func(_ *core.ExecFuncCtx, cmd *exec.Cmd) (int, error) {
			if len(cmd.Args) != 10 {
				return 0, fmt.Errorf("unexpected args: %v", cmd.Args)
			}
			if cmd.Args[0] != "redis-cli" ||
				cmd.Args[1] != "-h" ||
				net.ParseIP(cmd.Args[2]) == nil ||
				cmd.Args[3] != "-p" ||
				cmd.Args[4] != "6379" ||
				cmd.Args[5] != "--tls" ||
				cmd.Args[6] != "--cacert" {
				return 0, fmt.Errorf("unexpected args: %v", cmd.Args)
			}
			if _, err := os.Stat(cmd.Args[7]); err != nil {
				return 0, fmt.Errorf("certificate file not found: %w", err)
			}
			if cmd.Args[8] != "--user" || cmd.Args[9] != "admin" {
				return 0, fmt.Errorf("unexpected args: %v", cmd.Args)
			}
			if got := envRedisAuth(cmd); got != "P@sSw0Rd" {
				return 0, fmt.Errorf("unexpected REDISCLI_AUTH: %q", got)
			}

			return 0, nil
		},
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()

				// Captured for the leftover check of the parent test,
				// which runs once all subtests completed.
				clusterID = ctx.Meta["Cluster"].(redis.ClusterResult).ID
			},
		),
	}))

	t.Run("password-arg", core.Test(&core.TestConfig{
		Commands:   redis.GetCommands(),
		BeforeFunc: sharedConnectCluster.Before(),
		Cmd:        "scw redis cluster connect {{ .Cluster.ID }} password=P@sSw0Rd",
		// The user must not be prompted when password= is provided: if the
		// prompt fires it returns this trap value and the args assertion
		// below fails.
		PromptResponseMocks: []string{"should-not-be-prompted"},
		OverrideExec: func(_ *core.ExecFuncCtx, cmd *exec.Cmd) (int, error) {
			if len(cmd.Args) != 10 {
				return 0, fmt.Errorf("unexpected args: %v", cmd.Args)
			}
			if cmd.Args[0] != "redis-cli" || cmd.Args[1] != "-h" ||
				net.ParseIP(cmd.Args[2]) == nil ||
				cmd.Args[3] != "-p" ||
				cmd.Args[4] != "6379" ||
				cmd.Args[5] != "--tls" ||
				cmd.Args[6] != "--cacert" {
				return 0, fmt.Errorf("unexpected args: %v", cmd.Args)
			}
			if cmd.Args[8] != "--user" || cmd.Args[9] != "admin" {
				return 0, fmt.Errorf("unexpected args: %v", cmd.Args)
			}
			// The prompted trap value must not leak into REDISCLI_AUTH.
			if got := envRedisAuth(cmd); got != "P@sSw0Rd" {
				return 0, fmt.Errorf("unexpected REDISCLI_AUTH: %q", got)
			}

			return 0, nil
		},
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
		),
	}))

	t.Run("template", core.Test(&core.TestConfig{
		Commands:   redis.GetCommands(),
		BeforeFunc: sharedConnectCluster.Before(),
		// The template braces are escaped so the test framework's own templating leaves them for the CLI
		Cmd: "scw redis cluster connect {{ .Cluster.ID }}" +
			` template="sleep {{"{{"}}.Endpoint.Port{{"}}"}}"`,
		// The password prompt always fires, even with a custom template.
		PromptResponseMocks: []string{"P@sSw0Rd"},
		OverrideExec: func(_ *core.ExecFuncCtx, cmd *exec.Cmd) (int, error) {
			want := []string{"sleep", "6379"}
			if !slices.Equal(cmd.Args, want) {
				return 0, fmt.Errorf("unexpected rendered command: %v", cmd.Args)
			}

			return 0, nil
		},
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
		),
	}))

	t.Run("interrupted", core.Test(&core.TestConfig{
		Commands: redis.GetCommands(),
		// No OverrideExec: the child process is really executed. It sends SIGINT
		// to scw (its parent) one second in, simulating a Ctrl-C during a
		// long-running session, then keeps running until terminated.
		Cmd: "scw redis cluster connect " + connectInterruptedClusterID +
			` template="sh -c 'sleep 1; kill -INT $PPID; exec sleep 300'"`,
		// The password prompt always fires, even with a custom template.
		PromptResponseMocks: []string{"P@sSw0Rd"},
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(130),
			func(t *testing.T, _ *core.CheckFuncCtx) {
				t.Helper()

				checkNoCertLeftover(t, connectInterruptedClusterID)
			},
		),
	}))
}
