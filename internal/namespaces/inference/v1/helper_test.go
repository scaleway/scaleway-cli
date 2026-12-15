package inference_test

import (
	"fmt"

	"github.com/scaleway/scaleway-cli/v2/core"
	inferencesdk "github.com/scaleway/scaleway-sdk-go/api/inference/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// skipIfNodeTypeOutOfStock returns a BeforeFunc that, only while recording
// cassettes, checks the stock of the given node type via the inference API and
// skips the test when the node type is out of stock, so that cassette recording
// run don't fail for stock reasons.
func skipIfNodeTypeOutOfStock(nodeTypeName string) core.BeforeFunc {
	return core.BeforeFuncWhenUpdatingCassette(func(ctx *core.BeforeFuncCtx) error {
		api := inferencesdk.NewAPI(ctx.Client)
		resp, err := api.ListNodeTypes(&inferencesdk.ListNodeTypesRequest{
			Region: scw.RegionFrPar,
		})
		if err != nil {
			return err
		}

		for _, nodeType := range resp.NodeTypes {
			if nodeType.Name == nodeTypeName &&
				nodeType.StockStatus == inferencesdk.NodeTypeStockOutOfStock {
				ctx.T.Skipf("node type %q is out of stock, skipping test", nodeTypeName)
			}
		}

		return nil
	})
}

func CreateDeploymentPublicEndpoint() core.BeforeFunc {
	return core.ExecStoreBeforeCmd(
		"DEPLOYMENT",
		fmt.Sprintf(
			"scw inference deployment create node-type-name=%s model-id=%s -w",
			NodeTypeName,
			ModelID,
		),
	)
}

func CreatePN() core.BeforeFunc {
	return core.ExecStoreBeforeCmd(
		"PN",
		"scw vpc private-network create",
	)
}

func DeletePrivateNetwork() core.AfterFunc {
	return core.ExecAfterCmd("scw vpc private-network delete {{ .PN.ID }}")
}
