package webhosting

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/webhosting/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteHostings struct{ FetchHostings }

// Delete deletes a Web Hosting plan in a given region.
func (d *DeleteHostings) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := webhosting.NewHostingAPI(client)

	_, err := api.DeleteHosting(&webhosting.HostingAPIDeleteHostingRequest{
		Region:    region,
		HostingID: id,
	}, scw.WithContext(ctx))

	return err
}
