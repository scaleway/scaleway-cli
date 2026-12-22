package lb

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/lb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteLoadBalancers struct{ FetchLoadBalancers }

// Delete deletes a load balancer in a given region.
// The reserved IP is released along with the load balancer.
func (d *DeleteLoadBalancers) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := lb.NewAPI(client)

	err := api.DeleteLB(&lb.DeleteLBRequest{
		Region:    region,
		LBID:      id,
		ReleaseIP: true,
	}, scw.WithContext(ctx))

	return err
}
