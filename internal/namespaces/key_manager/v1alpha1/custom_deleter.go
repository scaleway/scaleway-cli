package key_manager

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	key_manager "github.com/scaleway/scaleway-sdk-go/api/key_manager/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteKeys struct{ FetchKeys }

// Delete deletes a key manager key in a given region.
func (d *DeleteKeys) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := key_manager.NewAPI(client)

	return api.DeleteKey(&key_manager.DeleteKeyRequest{
		Region: region,
		KeyID:  id,
	}, scw.WithContext(ctx))
}
