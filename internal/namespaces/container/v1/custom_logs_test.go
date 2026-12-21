package container_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"strings"
	"testing"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	cockpit "github.com/scaleway/scaleway-cli/v2/internal/namespaces/cockpit/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/container/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/testhelpers"
	containerSDK "github.com/scaleway/scaleway-sdk-go/api/container/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/require"
)

func Test_ContainerLogs(t *testing.T) {
	t.Run("NotFound", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        container.GetCommands(),
		Cmd:             "scw container container logs 11111111-1111-1111-1111-111111111111 region=fr-par stream=true",
		Check:           core.TestCheckCombine(core.TestCheckExitCode(1), core.TestCheckGolden()),
	}))

	t.Run("NegativeEntryCount", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        container.GetCommands(),
		Cmd:             "scw container container logs 11111111-1111-1111-1111-111111111111 entry-count=-1",
		Check:           core.TestCheckCombine(core.TestCheckExitCode(1), core.TestCheckGolden()),
	}))

	commands := container.GetCommands()
	testhelpers.LimitStream(commands.MustFind("container", "container", "logs"), 6)
	t.Run("Stream", core.Test(&core.TestConfig{
		Commands:        commands,
		LiveOnly:        true,
		DisableParallel: true,
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd(
				"Namespace",
				"scw container namespace create name="+core.GetRandomName("logs"),
			),
			waitForLogsNamespace,
			// Each liveness probe produces a real nginx access log after startup.
			core.ExecStoreBeforeCmd(
				"Container",
				"scw container container create namespace-id={{ .Namespace.ID }} "+
					"name=logs image=docker.io/library/nginx:alpine port=80 privacy=private min-scale=1 max-scale=1 "+
					"liveness-probe.http.path=/ liveness-probe.interval=5s "+
					"liveness-probe.failure-threshold=3 liveness-probe.timeout=2s -w",
			),
		),
		Cmd: "scw container container logs {{ .Container.ID }} stream=true time-span=1ns -o json --debug",
		Check: core.TestCheckCombine(
			testhelpers.CheckNoLogSecret,
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				lines := bytes.Split(bytes.TrimSpace(ctx.Stdout), []byte("\n"))
				require.Len(t, lines, 6)
				var last time.Time
				var sawProbe bool
				for _, line := range lines {
					var entry cockpit.Entry
					require.NoError(t, json.Unmarshal(line, &entry))
					require.True(t, entry.Timestamp.After(last))
					sawProbe = sawProbe || strings.Contains(entry.Message, "GET /")
					last = entry.Timestamp
				}
				require.True(t, sawProbe, "missing nginx access log")

				t.Run("MaxEntries", core.Test(&core.TestConfig{
					Commands:        container.GetCommands(),
					LiveOnly:        true,
					DisableParallel: true,
					Cmd: ctx.Meta.Render(
						"scw container container logs {{ .Container.ID }} entry-count=5",
					),
					Check: core.TestCheckCombine(
						testhelpers.CheckNoLogSecret,
						core.TestCheckExitCode(0),
						func(t *testing.T, ctx *core.CheckFuncCtx) {
							t.Helper()
							require.Len(t, ctx.Result, 5)
						},
						testhelpers.CheckLogTable(5),
					),
				}))
			},
		),
	}))
}

// Register cleanup before waiting so a failed deployment cannot bypass it.
func waitForLogsNamespace(ctx *core.BeforeFuncCtx) error {
	ns := ctx.Meta["Namespace"].(*containerSDK.Namespace)
	api := containerSDK.NewAPI(ctx.Client)
	ctx.T.Logf("created namespace %s", ns.ID)
	ctx.T.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(
			context.WithoutCancel(ctx.T.Context()),
			5*time.Minute,
		)
		defer cancel()
		_, err := api.DeleteNamespace(&containerSDK.DeleteNamespaceRequest{
			NamespaceID: ns.ID, Region: ns.Region,
		}, scw.WithContext(cleanup))
		require.NoError(ctx.T, err, "deleting namespace %s", ns.ID)
		_, err = api.WaitForNamespace(&containerSDK.WaitForNamespaceRequest{
			NamespaceID: ns.ID, Region: ns.Region,
		}, scw.WithContext(cleanup))
		require.True(
			ctx.T,
			core.IsNotFoundError(err),
			"waiting for deletion of namespace %s: %v",
			ns.ID,
			err,
		)
		ctx.T.Logf("deleted namespace %s", ns.ID)
	})
	_, err := api.WaitForNamespace(&containerSDK.WaitForNamespaceRequest{
		NamespaceID: ns.ID, Region: ns.Region,
	}, scw.WithContext(ctx.T.Context()))

	return err
}
