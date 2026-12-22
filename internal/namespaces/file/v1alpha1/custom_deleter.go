package file

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	file "github.com/scaleway/scaleway-sdk-go/api/file/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteFileSystems struct{ FetchFileSystems }

// Delete deletes a file system in a given region.
func (d *DeleteFileSystems) Delete(
	ctx context.Context,
	region scw.Region,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := file.NewAPI(client)

	return api.DeleteFileSystem(&file.DeleteFileSystemRequest{
		Region:       region,
		FilesystemID: id,
	}, scw.WithContext(ctx))
}
