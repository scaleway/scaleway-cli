package flexibleip

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	flexibleip2 "github.com/scaleway/scaleway-sdk-go/api/flexibleip/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteFlexibleIPs struct{ FetchFlexibleIPs }

// Delete deletes a flexible IP in a given zone.
func (d *DeleteFlexibleIPs) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := flexibleip2.NewAPI(client)

	return api.DeleteFlexibleIP(&flexibleip2.DeleteFlexibleIPRequest{
		Zone:  zone,
		FipID: id,
	}, scw.WithContext(ctx))
}
