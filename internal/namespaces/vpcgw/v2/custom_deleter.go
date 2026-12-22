package vpcgw

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/vpcgw/v2"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteGateways struct{ FetchGateways }

// Delete deletes a VPC gateway in a given zone.
func (d *DeleteGateways) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := vpcgw.NewAPI(client)

	_, err := api.DeleteGateway(&vpcgw.DeleteGatewayRequest{
		Zone:      zone,
		GatewayID: id,
	}, scw.WithContext(ctx))

	return err
}

type DeleteIPs struct{ FetchIPs }

// Delete deletes a VPC gateway IP in a given zone.
func (d *DeleteIPs) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := vpcgw.NewAPI(client)

	return api.DeleteIP(&vpcgw.DeleteIPRequest{
		Zone: zone,
		IPID: id,
	}, scw.WithContext(ctx))
}
