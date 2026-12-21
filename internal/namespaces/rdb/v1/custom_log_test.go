package rdb_test

import (
	"context"
	"testing"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/rdb/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/testhelpers"
	rdbSDK "github.com/scaleway/scaleway-sdk-go/api/rdb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/require"
)

func Test_InstanceLogs(t *testing.T) {
	t.Run("NotFound", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        rdb.GetCommands(),
		Cmd:             "scw rdb instance logs a213a5eb-ef09-4ab9-829b-33e436141a8d region=fr-par",
		Check:           core.TestCheckCombine(core.TestCheckExitCode(1), core.TestCheckGolden()),
	}))

	t.Run("NegativeEntryCount", core.Test(&core.TestConfig{
		DisableParallel: true,
		Commands:        rdb.GetCommands(),
		Cmd:             "scw rdb instance logs 11111111-1111-1111-1111-111111111111 entry-count=-1 stream=true",
		Check:           core.TestCheckCombine(core.TestCheckExitCode(1), core.TestCheckGolden()),
	}))

	commands := rdb.GetCommands()
	testhelpers.LimitStream(commands.MustFind("rdb", "instance", "logs"), 2)
	t.Run("Stream", core.Test(&core.TestConfig{
		Commands:        commands,
		LiveOnly:        true,
		DisableParallel: true,
		BeforeFunc: core.BeforeFuncCombine(
			fetchLatestEngine("PostgreSQL"),
			core.ExecStoreBeforeCmd(
				"Instance",
				"scw rdb instance create engine={{ .latestEngine }} "+
					"user-name=logs disable-backup=true high-availability-mode=disabled",
			),
			cleanupLogsInstance,
			core.ExecBeforeCmd("scw rdb instance wait {{ .Instance.ID }}"),
		),
		Cmd: "scw rdb instance logs {{ .Instance.ID }} stream=true --debug",
		Check: core.TestCheckCombine(
			testhelpers.CheckNoLogSecret,
			core.TestCheckExitCode(0),
			testhelpers.CheckLogTable(2),
		),
	}))
}

// Register cleanup before waiting so a failed deployment cannot bypass it.
func cleanupLogsInstance(ctx *core.BeforeFuncCtx) error {
	instance := ctx.Meta["Instance"].(rdb.CreateInstanceResult)
	api := rdbSDK.NewAPI(ctx.Client)
	ctx.T.Logf("created instance %s", instance.ID)
	ctx.T.Cleanup(func() {
		cleanup, cancel := context.WithTimeout(
			context.WithoutCancel(ctx.T.Context()),
			5*time.Minute,
		)
		defer cancel()
		_, err := api.DeleteInstance(&rdbSDK.DeleteInstanceRequest{
			InstanceID: instance.ID, Region: instance.Region,
		}, scw.WithContext(cleanup))
		require.NoError(ctx.T, err, "deleting instance %s", instance.ID)
		_, err = api.WaitForInstance(&rdbSDK.WaitForInstanceRequest{
			InstanceID: instance.ID, Region: instance.Region,
		}, scw.WithContext(cleanup))
		require.True(
			ctx.T,
			core.IsNotFoundError(err),
			"waiting for deletion of instance %s: %v",
			instance.ID,
			err,
		)
		ctx.T.Logf("deleted instance %s", instance.ID)
	})

	return nil
}
