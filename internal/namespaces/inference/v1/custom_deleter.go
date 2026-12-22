package inference

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/inference/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteDeployments struct{ FetchDeployments }

// Delete deletes an inference deployment in a given region.
func (d *DeleteDeployments) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := inference.NewAPI(client)

	_, err := api.DeleteDeployment(&inference.DeleteDeploymentRequest{
		Region:       region,
		DeploymentID: id,
	}, scw.WithContext(ctx))

	return err
}
