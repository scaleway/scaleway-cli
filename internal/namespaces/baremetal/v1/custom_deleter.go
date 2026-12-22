package baremetal

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/baremetal/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteServers struct{ FetchServers }

// Delete deletes a baremetal server in a given zone.
func (d *DeleteServers) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := baremetal.NewAPI(client)

	_, err := api.DeleteServer(&baremetal.DeleteServerRequest{
		Zone:     zone,
		ServerID: id,
	}, scw.WithContext(ctx))

	return err
}
