package k8s

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	k8s2 "github.com/scaleway/scaleway-sdk-go/api/k8s/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteClusters struct{ FetchClusters }

// Delete deletes a Kubernetes cluster in a given region.
// Additional resources created with the cluster (volumes, private networks,
// load balancers) are deleted along with the cluster.
func (d *DeleteClusters) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := k8s2.NewAPI(client)

	_, err := api.DeleteCluster(&k8s2.DeleteClusterRequest{
		Region:                  region,
		ClusterID:               id,
		WithAdditionalResources: true,
	}, scw.WithContext(ctx))

	return err
}
