package vpc

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/vpc/v2"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteVPCs struct{ FetchVPCs }

// Delete deletes a VPC in a given region.
func (d *DeleteVPCs) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := vpc.NewAPI(client)

	return api.DeleteVPC(&vpc.DeleteVPCRequest{
		Region: region,
		VpcID:  id,
	}, scw.WithContext(ctx))
}

type DeletePrivateNetworks struct{ FetchPrivateNetworks }

// Delete deletes a Private Network in a given region. It fails while resources
// are still attached to it: they are deleted first and the deletion is retried.
func (d *DeletePrivateNetworks) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	api := vpc.NewAPI(core.ExtractClient(ctx))

	return api.DeletePrivateNetwork(&vpc.DeletePrivateNetworkRequest{
		Region:           region,
		PrivateNetworkID: id,
	}, scw.WithContext(ctx))
}
