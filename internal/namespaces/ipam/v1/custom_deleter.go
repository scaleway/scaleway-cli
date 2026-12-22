package ipam

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/ipam/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteIPs struct{ FetchIPs }

// Delete releases an IPAM IP in a given region.
func (d *DeleteIPs) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := ipam.NewAPI(client)

	return api.ReleaseIP(&ipam.ReleaseIPRequest{
		Region: region,
		IPID:   id,
	}, scw.WithContext(ctx))
}
