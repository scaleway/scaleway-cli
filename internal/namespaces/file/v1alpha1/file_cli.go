// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

package file

import (
	"context"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/file/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// always import dependencies
var (
	_ = scw.RegionFrPar
)

func GetGeneratedCommands() *core.Commands {
	return core.NewCommands(
		fileRoot(),
		fileFilesystem(),
		fileSnapshot(),
		fileAttachment(),
		fileFilesystemType(),
		fileFilesystemTypeList(),
		fileFilesystemGet(),
		fileFilesystemList(),
		fileAttachmentList(),
		fileFilesystemCreate(),
		fileFilesystemDelete(),
		fileFilesystemUpdate(),
		fileSnapshotGet(),
		fileSnapshotList(),
		fileSnapshotCreate(),
		fileSnapshotDelete(),
		fileSnapshotUpdate(),
	)
}

func fileRoot() *core.Command {
	return &core.Command{
		Short:     `This API allows you to manage your File Storage resources`,
		Long:      `This API allows you to manage your File Storage resources.`,
		Namespace: "file",
	}
}

func fileFilesystem() *core.Command {
	return &core.Command{
		Short:     `Filesystem management`,
		Long:      `Filesystem management.`,
		Namespace: "file",
		Resource:  "filesystem",
	}
}

func fileSnapshot() *core.Command {
	return &core.Command{
		Short:     `Snapshot management`,
		Long:      `Snapshot management.`,
		Namespace: "file",
		Resource:  "snapshot",
	}
}

func fileAttachment() *core.Command {
	return &core.Command{
		Short:     `Attachment management`,
		Long:      `Attachment management.`,
		Namespace: "file",
		Resource:  "attachment",
	}
}

func fileFilesystemType() *core.Command {
	return &core.Command{
		Short:     `Filesystem-type management`,
		Long:      `Filesystem-type management.`,
		Namespace: "file",
		Resource:  "filesystem-type",
	}
}

func fileFilesystemTypeList() *core.Command {
	return &core.Command{
		Short:      `List filesystems types`,
		Long:       `List filesystems types.`,
		Namespace:  "file",
		Resource:   "filesystem-type",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.ListFileSystemTypesRequest](),
		ArgSpecs: core.ArgSpecs{
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.ListFileSystemTypesRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListFileSystemTypes(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.FilesystemTypes, nil
		},
	}
}

func fileFilesystemGet() *core.Command {
	return &core.Command{
		Short:      `Get filesystem details`,
		Long:       `Retrieve all properties and current status of a specific filesystem identified by its ID.`,
		Namespace:  "file",
		Resource:   "filesystem",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.GetFileSystemRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "filesystem-id",
				Short:      `UUID of the filesystem`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.GetFileSystemRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)

			return api.GetFileSystem(request, scw.WithContext(ctx))
		},
	}
}

func fileFilesystemList() *core.Command {
	return &core.Command{
		Short:      `List all filesystems`,
		Long:       `Retrieve all filesystems in the specified region. By default, the filesystems listed are ordered by creation date in ascending order. This can be modified using the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "file",
		Resource:   "filesystem",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.ListFileSystemsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Criteria to use when ordering the list`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
					"name_asc",
					"name_desc",
				},
			},
			{
				Name:       "project-id",
				Short:      `Filter by project ID`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "name",
				Short:      `Filter the returned filesystems by their names`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "filesystem-type",
				Short:      `Type of the filesystem`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tags.{index}",
				Short:      `Filter by tags. Only filesystems with one or more matching tags will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "filesystem-ids.{index}",
				Short:      `Filter by filesystem IDs. Only filesystems with one or more matching IDs will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "organization-id",
				Short:      `Filter by organization ID`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.ListFileSystemsRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListFileSystems(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Filesystems, nil
		},
	}
}

func fileAttachmentList() *core.Command {
	return &core.Command{
		Short: `List filesystems attachments`,
		Long: `List all existing attachments in a specified region.
By default, the attachments listed are ordered by creation date in ascending order. This can be modified using the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "file",
		Resource:   "attachment",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.ListAttachmentsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "filesystem-id",
				Short:      `UUID of the File Storage volume`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "resource-id",
				Short:      `Filter by resource ID`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "resource-type",
				Short:      `Filter by resource type`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_resource_type",
					"instance_server",
				},
			},
			{
				Name:       "zone",
				Short:      `Filter by resource zone`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.ListAttachmentsRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListAttachments(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Attachments, nil
		},
	}
}

func fileFilesystemCreate() *core.Command {
	return &core.Command{
		Short:      `Create a new filesystem`,
		Long:       `To create a new filesystem, you must specify a name, a project ID, and either a size (` + "`" + `from_empty` + "`" + `) or a source snapshot (` + "`" + `from_snapshot` + "`" + `).`,
		Namespace:  "file",
		Resource:   "filesystem",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.CreateFileSystemRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "name",
				Short:      `Name of the filesystem`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "size",
				Short:      `Deprecated: use ` + "`" + `from_empty.size` + "`" + ` instead.`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "from-empty.size",
				Short:      `Filesystem size in bytes, with a granularity in GB (10^9 bytes).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "from-snapshot.size",
				Short:      `Filesystem size in bytes, with a granularity in GB (10^9 bytes).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "from-snapshot.snapshot-id",
				Short:      `Source snapshot from which the filesystem will be created`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "type",
				Short:      `Type of the filesystem`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tags.{index}",
				Short:      `List of tags assigned to the filesystem`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.CreateFileSystemRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)

			return api.CreateFileSystem(request, scw.WithContext(ctx))
		},
	}
}

func fileFilesystemDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a detached filesystem`,
		Long:       `You must specify the ` + "`" + `filesystem_id` + "`" + ` of the filesystem you want to delete.`,
		Namespace:  "file",
		Resource:   "filesystem",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.DeleteFileSystemRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "filesystem-id",
				Short:      `UUID of the filesystem`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.DeleteFileSystemRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)
			e = api.DeleteFileSystem(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "filesystem",
				Verb:     "delete",
			}, nil
		},
	}
}

func fileFilesystemUpdate() *core.Command {
	return &core.Command{
		Short:      `Update filesystem properties`,
		Long:       `Update the technical details of a filesystem, such as its name, tags or its new size.`,
		Namespace:  "file",
		Resource:   "filesystem",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.UpdateFileSystemRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "filesystem-id",
				Short:      `UUID of the filesystem`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "name",
				Short:      `When defined, is the new name of the filesystem`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "size",
				Short:      `Optional field for increasing the size of the filesystem (must be larger than the current size)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tags.{index}",
				Short:      `List of tags assigned to the filesystem`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.UpdateFileSystemRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)

			return api.UpdateFileSystem(request, scw.WithContext(ctx))
		},
	}
}

func fileSnapshotGet() *core.Command {
	return &core.Command{
		Short:      `Get snapshot details`,
		Long:       `Retrieve all properties and current status of a specific snapshot identified by its ID.`,
		Namespace:  "file",
		Resource:   "snapshot",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.GetSnapshotRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "snapshot-id",
				Short:      `UUID of the snapshot`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.GetSnapshotRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)

			return api.GetSnapshot(request, scw.WithContext(ctx))
		},
	}
}

func fileSnapshotList() *core.Command {
	return &core.Command{
		Short:      `List all snapshots`,
		Long:       `Retrieve all snapshots in the specified region. By default, the snapshots listed are ordered by creation date in ascending order. This can be modified using the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "file",
		Resource:   "snapshot",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.ListSnapshotsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Criteria to use when ordering the list`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
					"name_asc",
					"name_desc",
				},
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "name",
				Short:      `Filter the returned snapshots by their names`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tags.{index}",
				Short:      `Filter by tags. Only snapshots with one or more matching tags will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "filesystem-id",
				Short:      `Filter the returned snapshots by the ID of the original filesystem`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "snapshot-ids.{index}",
				Short:      `Filter by snapshot IDs. Only snapshots with one or more matching IDs will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.OrganizationIDArgSpec(),
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.ListSnapshotsRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListSnapshots(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Snapshots, nil
		},
	}
}

func fileSnapshotCreate() *core.Command {
	return &core.Command{
		Short: `Create a snapshot of a filesystem`,
		Long: `To create a snapshot, the filesystem must be in the ` + "`" + `available` + "`" + ` status.
If your filesystem is in a transient state, you need to wait until the end of the current operation.`,
		Namespace:  "file",
		Resource:   "snapshot",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.CreateSnapshotRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "filesystem-id",
				Short:      `UUID of the filesystem to snapshot`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "name",
				Short:      `Name of the snapshot`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "tags.{index}",
				Short:      `List of tags assigned to the snapshot`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.CreateSnapshotRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)

			return api.CreateSnapshot(request, scw.WithContext(ctx))
		},
	}
}

func fileSnapshotDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a snapshot`,
		Long:       `You must specify the ` + "`" + `snapshot_id` + "`" + ` of the snapshot you want to delete.`,
		Namespace:  "file",
		Resource:   "snapshot",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.DeleteSnapshotRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "snapshot-id",
				Short:      `UUID of the snapshot`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.DeleteSnapshotRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)

			return api.DeleteSnapshot(request, scw.WithContext(ctx))
		},
	}
}

func fileSnapshotUpdate() *core.Command {
	return &core.Command{
		Short:      `Update snapshot properties`,
		Long:       `Update the name or tags of a snapshot.`,
		Namespace:  "file",
		Resource:   "snapshot",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[file.UpdateSnapshotRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "snapshot-id",
				Short:      `UUID of the snapshot`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "name",
				Short:      `When defined, is the new name of the snapshot`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tags.{index}",
				Short:      `List of tags assigned to the snapshot`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionFrPar),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*file.UpdateSnapshotRequest)

			client := core.ExtractClient(ctx)
			api := file.NewAPI(client)

			return api.UpdateSnapshot(request, scw.WithContext(ctx))
		},
	}
}
