package cockpit

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/cockpit/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteTokens struct{ FetchTokens }

// Delete deletes a cockpit token in a given region.
func (d *DeleteTokens) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := cockpit.NewRegionalAPI(client)

	return api.DeleteToken(&cockpit.RegionalAPIDeleteTokenRequest{
		Region:  region,
		TokenID: id,
	}, scw.WithContext(ctx))
}

type DeleteDataSources struct{ FetchDataSources }

// Delete deletes a cockpit data source in a given region.
func (d *DeleteDataSources) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := cockpit.NewRegionalAPI(client)

	return api.DeleteDataSource(&cockpit.RegionalAPIDeleteDataSourceRequest{
		Region:       region,
		DataSourceID: id,
	}, scw.WithContext(ctx))
}
