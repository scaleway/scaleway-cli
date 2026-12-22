package applesilicon

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	applesilicon "github.com/scaleway/scaleway-sdk-go/api/applesilicon/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteServers struct{ FetchServers }

// Delete deletes an Apple Silicon server in a given zone.
func (d *DeleteServers) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := applesilicon.NewAPI(client)

	return api.DeleteServer(&applesilicon.DeleteServerRequest{
		Zone:     zone,
		ServerID: id,
	}, scw.WithContext(ctx))
}
