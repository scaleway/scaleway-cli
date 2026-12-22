package rdb

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/rdb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteInstances struct{ FetchInstances }

// Delete deletes an RDB instance in a given region.
func (d *DeleteInstances) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := rdb.NewAPI(client)

	_, err := api.DeleteInstance(&rdb.DeleteInstanceRequest{
		Region:     region,
		InstanceID: id,
	}, scw.WithContext(ctx))

	return err
}

type DeleteBackups struct{ FetchBackups }

// Delete deletes an RDB database backup in a given region.
func (d *DeleteBackups) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	api := rdb.NewAPI(core.ExtractClient(ctx))

	_, err := api.DeleteDatabaseBackup(&rdb.DeleteDatabaseBackupRequest{
		Region:           region,
		DatabaseBackupID: id,
	}, scw.WithContext(ctx))

	return err
}

type DeleteSnapshots struct{ FetchSnapshots }

// Delete deletes an RDB snapshot in a given region.
func (d *DeleteSnapshots) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	api := rdb.NewAPI(core.ExtractClient(ctx))

	_, err := api.DeleteSnapshot(&rdb.DeleteSnapshotRequest{
		Region:     region,
		SnapshotID: id,
	}, scw.WithContext(ctx))

	return err
}
