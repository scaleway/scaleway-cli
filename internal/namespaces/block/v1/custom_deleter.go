package block

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/block/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteVolumes struct{ FetchVolumes }

// Delete deletes a block volume in a given zone.
func (d *DeleteVolumes) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := block.NewAPI(client)

	return api.DeleteVolume(&block.DeleteVolumeRequest{
		Zone:     zone,
		VolumeID: id,
	}, scw.WithContext(ctx))
}

type DeleteSnapshots struct{ FetchSnapshots }

// Delete deletes a block snapshot in a given zone.
func (d *DeleteSnapshots) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := block.NewAPI(client)

	return api.DeleteSnapshot(&block.DeleteSnapshotRequest{
		Zone:       zone,
		SnapshotID: id,
	}, scw.WithContext(ctx))
}
