package container

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	container "github.com/scaleway/scaleway-sdk-go/api/container/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteNamespaces struct{ FetchNamespaces }

// Delete deletes a container namespace in a given region.
func (d *DeleteNamespaces) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := container.NewAPI(client)

	_, err := api.DeleteNamespace(&container.DeleteNamespaceRequest{
		Region:      region,
		NamespaceID: id,
	}, scw.WithContext(ctx))

	return err
}
