package redis

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/redis/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteClusters struct{ FetchClusters }

// Delete deletes a Redis cluster in a given zone.
func (d *DeleteClusters) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := redis.NewAPI(client)

	_, err := api.DeleteCluster(&redis.DeleteClusterRequest{
		Zone:      zone,
		ClusterID: id,
	}, scw.WithContext(ctx))

	return err
}
