package s2s_vpn

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	s2s_vpn "github.com/scaleway/scaleway-sdk-go/api/s2s_vpn/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteVpnGateways struct{ FetchVpnGateways }

// Delete deletes a VPN gateway in a given region.
func (d *DeleteVpnGateways) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := s2s_vpn.NewAPI(client)

	_, err := api.DeleteVpnGateway(&s2s_vpn.DeleteVpnGatewayRequest{
		Region:    region,
		GatewayID: id,
	}, scw.WithContext(ctx))

	return err
}
