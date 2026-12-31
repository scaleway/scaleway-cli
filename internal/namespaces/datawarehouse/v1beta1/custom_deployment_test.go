package datawarehouse_test

import (
	"fmt"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	datawarehouse "github.com/scaleway/scaleway-cli/v2/internal/namespaces/datawarehouse/v1beta1"
	datawarehouseSDK "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/stretchr/testify/require"
)

func createDeployment(name string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd(
		"Deployment",
		fmt.Sprintf(
			"scw datawarehouse deployment create --wait name=%s version=%s replica-count=1 cpu-min=2 cpu-max=4 ram-per-cpu=4 endpoints.0.public={}",
			name,
			dwhVersion,
		),
	)
}

func Test_DeploymentUpdate(t *testing.T) {
	t.Run("Update deployment with wait", core.Test(&core.TestConfig{
		Commands:   datawarehouse.GetCommands(),
		BeforeFunc: createDeployment("cli-wait-update"),
		Cmd:        "scw datawarehouse deployment update {{ .Deployment.ID }} --wait name=cli-wait-update-renamed",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				deployment, ok := ctx.Result.(*datawarehouseSDK.Deployment)
				require.True(t, ok)
				require.Equal(t, datawarehouseSDK.DeploymentStatusReady, deployment.Status)
			},
		),
		AfterFunc: core.ExecAfterCmd(
			"scw datawarehouse deployment delete {{ .Deployment.ID }} --wait",
		),
	}))
}

func Test_DeploymentWait(t *testing.T) {
	t.Run("Wait for deployment", core.Test(&core.TestConfig{
		Commands:   datawarehouse.GetCommands(),
		BeforeFunc: createDeployment("cli-wait-cmd"),
		Cmd:        "scw datawarehouse deployment wait {{ .Deployment.ID }}",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				deployment, ok := ctx.Result.(*datawarehouseSDK.Deployment)
				require.True(t, ok)
				require.Equal(t, datawarehouseSDK.DeploymentStatusReady, deployment.Status)
			},
		),
		AfterFunc: core.ExecAfterCmd(
			"scw datawarehouse deployment delete {{ .Deployment.ID }} --wait",
		),
	}))
}
