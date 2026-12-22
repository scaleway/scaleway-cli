package mongodb

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	mongodb "github.com/scaleway/scaleway-sdk-go/api/mongodb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteInstances struct{ FetchInstances }

// Delete deletes a MongoDB instance in a given region.
func (d *DeleteInstances) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := mongodb.NewAPI(client)

	_, err := api.DeleteInstance(&mongodb.DeleteInstanceRequest{
		Region:     region,
		InstanceID: id,
	}, scw.WithContext(ctx))

	return err
}

type DeleteSnapshots struct{ FetchSnapshots }

// Delete deletes a MongoDB snapshot in a given region.
func (d *DeleteSnapshots) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := mongodb.NewAPI(client)

	_, err := api.DeleteSnapshot(&mongodb.DeleteSnapshotRequest{
		Region:     region,
		SnapshotID: id,
	}, scw.WithContext(ctx))

	return err
}
