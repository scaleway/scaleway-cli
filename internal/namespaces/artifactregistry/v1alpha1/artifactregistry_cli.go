// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

package artifactregistry

import (
	"context"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/artifactregistry/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// always import dependencies
var (
	_ = scw.RegionFrPar
)

func GetGeneratedCommands() *core.Commands {
	return core.NewCommands(
		artifactRegistryRoot(),
		artifactRegistryRegistry(),
		artifactRegistryNamespace(),
		artifactRegistryRepository(),
		artifactRegistryArtifact(),
		artifactRegistryRegistryList(),
		artifactRegistryRegistryGet(),
		artifactRegistryRegistryCreate(),
		artifactRegistryRegistryUpdate(),
		artifactRegistryRegistryDelete(),
		artifactRegistryNamespaceList(),
		artifactRegistryNamespaceGet(),
		artifactRegistryNamespaceCreate(),
		artifactRegistryNamespaceUpdate(),
		artifactRegistryNamespaceDelete(),
		artifactRegistryRepositoryList(),
		artifactRegistryRepositoryGet(),
		artifactRegistryRepositoryDelete(),
		artifactRegistryArtifactList(),
		artifactRegistryArtifactGet(),
		artifactRegistryArtifactDelete(),
		artifactRegistryArtifactCreateTag(),
		artifactRegistryArtifactDeleteTags(),
	)
}

func artifactRegistryRoot() *core.Command {
	return &core.Command{
		Short:     `This API allows you to manage your OCI compliant resources, containers, helm charts...`,
		Long:      `Artifact Registry API.`,
		Namespace: "artifact-registry",
	}
}

func artifactRegistryRegistry() *core.Command {
	return &core.Command{
		Short:     ``,
		Long:      `Registry management commands.`,
		Namespace: "artifact-registry",
		Resource:  "registry",
	}
}

func artifactRegistryNamespace() *core.Command {
	return &core.Command{
		Short:     ``,
		Long:      `Namespace management commands.`,
		Namespace: "artifact-registry",
		Resource:  "namespace",
	}
}

func artifactRegistryRepository() *core.Command {
	return &core.Command{
		Short:     ``,
		Long:      `Repository management commands.`,
		Namespace: "artifact-registry",
		Resource:  "repository",
	}
}

func artifactRegistryArtifact() *core.Command {
	return &core.Command{
		Short:     ``,
		Long:      `Artifact management commands.`,
		Namespace: "artifact-registry",
		Resource:  "artifact",
	}
}

func artifactRegistryRegistryList() *core.Command {
	return &core.Command{
		Short:      `List registries`,
		Long:       `List all registries for an organization.`,
		Namespace:  "artifact-registry",
		Resource:   "registry",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.ListRegistriesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of returned registries, defaults to ` + "`" + `created_at_asc` + "`" + ``,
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
				Name:       "name",
				Short:      `Name on which to filter the returned registries (partial match)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			core.OrganizationIDArgSpec(),
			core.RegionArgSpec(
				scw.RegionItMil,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.ListRegistriesRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListRegistries(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Registries, nil
		},
		Examples: []*core.Example{
			{
				Short: "List all registries of your default region",
				Raw:   `scw artifact-registry registry list`,
			},
			{
				Short: "List the registries that match the given name on fr-par ('reg1' will return 'reg100' and 'reg1' but not 'reg')",
				Raw:   `scw artifact-registry registry list region=fr-par name=reg1`,
			},
		},
		View: &core.View{Fields: []*core.ViewField{
			{
				FieldName: "ID",
			},
			{
				FieldName: "Name",
			},
			{
				FieldName: "Status",
			},
			{
				FieldName: "Hostname",
			},
			{
				FieldName: "CreatedAt",
			},
			{
				FieldName: "UpdatedAt",
			},
			{
				FieldName: "ProjectID",
			},
			{
				FieldName: "Description",
			},
		}},
	}
}

func artifactRegistryRegistryGet() *core.Command {
	return &core.Command{
		Short:      `Get a registry`,
		Long:       `Retrieve information about a given registry.`,
		Namespace:  "artifact-registry",
		Resource:   "registry",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.GetRegistryRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "registry-id",
				Short:      `ID of the registry to get`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.GetRegistryRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.GetRegistry(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Get a registry information",
				Raw:   `scw artifact-registry registry get 11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryRegistryCreate() *core.Command {
	return &core.Command{
		Short:      `Create a registry`,
		Long:       `Create a new registry. You must specify the ` + "`" + `name` + "`" + ` and the ` + "`" + `project_id` + "`" + `.`,
		Namespace:  "artifact-registry",
		Resource:   "registry",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.CreateRegistryRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "name",
				Short:      `Registry name`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "description",
				Short:      `Registry description`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "default-kms-key-id",
				Short:      `The default KMS Key ID populated to namespaces`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.CreateRegistryRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.CreateRegistry(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Create a registry named foo with a default KMS key to populate to namespaces",
				Raw:   `scw artifact-registry registry create name=foo default-kms-key-id=11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryRegistryUpdate() *core.Command {
	return &core.Command{
		Short:      `Update an existing registry`,
		Long:       `Update properties for a given registry.`,
		Namespace:  "artifact-registry",
		Resource:   "registry",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.UpdateRegistryRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "registry-id",
				Short:      `ID of the registry to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "description",
				Short:      `Registry description`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "default-kms-key-id",
				Short:      `The default KMS Key ID populated to namespaces`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.UpdateRegistryRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.UpdateRegistry(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Update the default KMS key of a registry",
				Raw:   `scw artifact-registry registry update 11111111-1111-1111-1111-111111111111 default-kms-key-id=22222222-2222-2222-2222-222222222222`,
			},
		},
	}
}

func artifactRegistryRegistryDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a registry`,
		Long:       `Delete a given registry and all the namespaces it contains.`,
		Namespace:  "artifact-registry",
		Resource:   "registry",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.DeleteRegistryRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "registry-id",
				Short:      `ID of the registry to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.DeleteRegistryRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.DeleteRegistry(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Delete a registry",
				Raw:   `scw artifact-registry registry delete 11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryNamespaceList() *core.Command {
	return &core.Command{
		Short:      `List namespaces`,
		Long:       `List all namespaces for a registry.`,
		Namespace:  "artifact-registry",
		Resource:   "namespace",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.ListNamespacesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of returned namespaces, defaults to ` + "`" + `created_at_asc` + "`" + ``,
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
				Name:       "name",
				Short:      `Name on which to filter the returned namespaces (partial match)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "registry-id",
				Short:      `Registry ID the namespace belongs to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(
				scw.RegionItMil,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.ListNamespacesRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListNamespaces(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Namespaces, nil
		},
		Examples: []*core.Example{
			{
				Short: "List all namespaces of your default region for a given registry",
				Raw:   `scw artifact-registry namespace list registry-id=11111111-1111-1111-1111-111111111111`,
			},
			{
				Short: "List the namespaces that match the given name on fr-par ('ns1' will return 'ns100' and 'ns1' but not 'foo')",
				Raw:   `scw artifact-registry namespace list region=fr-par name=ns1`,
			},
		},
		View: &core.View{Fields: []*core.ViewField{
			{
				FieldName: "ID",
			},
			{
				FieldName: "Name",
			},
			{
				FieldName: "Status",
			},
			{
				FieldName: "CreatedAt",
			},
			{
				FieldName: "UpdatedAt",
			},
			{
				FieldName: "Description",
			},
			{
				FieldName: "RegistryID",
			},
		}},
	}
}

func artifactRegistryNamespaceGet() *core.Command {
	return &core.Command{
		Short:      `Get a namespace`,
		Long:       `Retrieve information about a given namespace.`,
		Namespace:  "artifact-registry",
		Resource:   "namespace",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.GetNamespaceRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "namespace-id",
				Short:      `ID of the namespace to get`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.GetNamespaceRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.GetNamespace(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Get a namespace information",
				Raw:   `scw artifact-registry namespace get 11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryNamespaceCreate() *core.Command {
	return &core.Command{
		Short:      `Create a namespace`,
		Long:       `Create a new Artifact Registry namespace. You must specify the ` + "`" + `name` + "`" + ` and the ` + "`" + `registry_id` + "`" + `.`,
		Namespace:  "artifact-registry",
		Resource:   "namespace",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.CreateNamespaceRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "name",
				Short:      `Namespace name`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "description",
				Short:      `Namespace description`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "kms-key-id",
				Short:      `The KMS Key ID used to encrypt the data`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "registry-id",
				Short:      `Registry ID the namespace belongs to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.CreateNamespaceRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.CreateNamespace(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Create a namespace named foo with a KMS key to encrypt artifacts",
				Raw:   `scw artifact-registry namespace create name=foo kms-key-id=11111111-1111-1111-1111-111111111111 registry-id=11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryNamespaceUpdate() *core.Command {
	return &core.Command{
		Short:      `Update an existing namespace`,
		Long:       `Update properties for a given namespace.`,
		Namespace:  "artifact-registry",
		Resource:   "namespace",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.UpdateNamespaceRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "namespace-id",
				Short:      `ID of the namespace to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "description",
				Short:      `Namespace description`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "kms-key-id",
				Short:      `The KMS Key ID used to encrypt the data`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.UpdateNamespaceRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.UpdateNamespace(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Update the KMS key of a namespace",
				Raw:   `scw artifact-registry namespace update 11111111-1111-1111-1111-111111111111 kms-key-id=22222222-2222-2222-2222-222222222222`,
			},
		},
	}
}

func artifactRegistryNamespaceDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a namespace`,
		Long:       `Delete a given namespace and all the repositories it contains.`,
		Namespace:  "artifact-registry",
		Resource:   "namespace",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.DeleteNamespaceRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "namespace-id",
				Short:      `ID of the namespace to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.DeleteNamespaceRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.DeleteNamespace(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Delete a namespace",
				Raw:   `scw artifact-registry namespace delete 11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryRepositoryList() *core.Command {
	return &core.Command{
		Short:      `List Repositories`,
		Long:       `List Repositories.`,
		Namespace:  "artifact-registry",
		Resource:   "repository",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.ListRepositoriesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of returned repositories, defaults to ` + "`" + `created_at_asc` + "`" + ``,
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
				Name:       "namespace-id",
				Short:      `Namespace ID on which to filter the returned repositories`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "name",
				Short:      `Name on which to filter the returned repositories (partial match)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(
				scw.RegionItMil,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.ListRepositoriesRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListRepositories(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Repositories, nil
		},
		Examples: []*core.Example{
			{
				Short: "List all repositories for a namespace",
				Raw:   `scw artifact-registry repository list namespace-id=11111111-1111-1111-1111-111111111111`,
			},
		},
		View: &core.View{Fields: []*core.ViewField{
			{
				FieldName: "ID",
			},
			{
				FieldName: "Name",
			},
			{
				FieldName: "NamespaceID",
			},
			{
				FieldName: "Size",
			},
			{
				FieldName: "Status",
			},
			{
				FieldName: "CreatedAt",
			},
			{
				FieldName: "UpdatedAt",
			},
		}},
	}
}

func artifactRegistryRepositoryGet() *core.Command {
	return &core.Command{
		Short:      `Retrieve information about a given OCI repository`,
		Long:       `Retrieve information about a given OCI repository.`,
		Namespace:  "artifact-registry",
		Resource:   "repository",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.GetRepositoryRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "repository-id",
				Short:      `ID of the repository to get`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.GetRepositoryRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.GetRepository(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Get a repository",
				Raw:   `scw artifact-registry repository get 11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryRepositoryDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a given repository and all its associated artifacts`,
		Long:       `Delete a given repository and all its associated artifacts.`,
		Namespace:  "artifact-registry",
		Resource:   "repository",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.DeleteRepositoryRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "repository-id",
				Short:      `ID of the repository to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.DeleteRepositoryRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.DeleteRepository(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Delete a repository",
				Raw:   `scw artifact-registry repository delete 11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryArtifactList() *core.Command {
	return &core.Command{
		Short:      `List Artifacts`,
		Long:       `List Artifacts.`,
		Namespace:  "artifact-registry",
		Resource:   "artifact",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.ListArtifactsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of returned artifacts, defaults to ` + "`" + `created_at_asc` + "`" + ``,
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
				Name:       "repository-id",
				Short:      `Repository ID on which to filter the returned artifacts`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tags-filter",
				Short:      `Filter on artifacts that are tagged or untagged (sha256 addressed)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"all",
					"tagged_only",
					"untagged_only",
				},
			},
			core.RegionArgSpec(
				scw.RegionItMil,
				scw.Region(core.AllLocalities),
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.ListArtifactsRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			if request.Region == scw.Region(core.AllLocalities) {
				opts = append(opts, scw.WithRegions(api.Regions()...))
				request.Region = ""
			}
			resp, err := api.ListArtifacts(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Artifacts, nil
		},
		Examples: []*core.Example{
			{
				Short: "List all artifacts for a repository",
				Raw:   `scw artifact-registry artifact list repository-id=11111111-1111-1111-1111-111111111111`,
			},
		},
		View: &core.View{Fields: []*core.ViewField{
			{
				FieldName: "ID",
			},
			{
				FieldName: "Name",
			},
			{
				FieldName: "Digest",
			},
			{
				FieldName: "RepositoryID",
			},
			{
				FieldName: "Tags",
			},
			{
				FieldName: "Size",
			},
			{
				FieldName: "Status",
			},
			{
				FieldName: "CreatedAt",
			},
		}},
	}
}

func artifactRegistryArtifactGet() *core.Command {
	return &core.Command{
		Short:      `Retrieve information about a given artifact`,
		Long:       `Retrieve information about a given artifact.`,
		Namespace:  "artifact-registry",
		Resource:   "artifact",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.GetArtifactRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "artifact-id",
				Short:      `ID of the artifact to get`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.GetArtifactRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.GetArtifact(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Get an artifact",
				Raw:   `scw artifact-registry artifact get 11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryArtifactDelete() *core.Command {
	return &core.Command{
		Short:      `Delete one or many artifact(s), all its/their associated tags and all its/their associated blobs`,
		Long:       `Delete one or many artifact(s), all its/their associated tags and all its/their associated blobs.`,
		Namespace:  "artifact-registry",
		Resource:   "artifact",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.DeleteArtifactsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "artifact-ids.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.DeleteArtifactsRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)
			e = api.DeleteArtifacts(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "artifact",
				Verb:     "delete",
			}, nil
		},
		Examples: []*core.Example{
			{
				Short: "Delete an artifact",
				Raw:   `scw artifact-registry artifact delete artifact-id.0=11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryArtifactCreateTag() *core.Command {
	return &core.Command{
		Short:      `Bind a given tag name to an artifact`,
		Long:       `Bind a given tag name to an artifact.`,
		Namespace:  "artifact-registry",
		Resource:   "artifact",
		Verb:       "create-tag",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.CreateArtifactTagRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "name",
				Short:      `Name of the tag`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "artifact-id",
				Short:      `ID of the artifact to attach the tag to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.CreateArtifactTagRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.CreateArtifactTag(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Add a tag on an artifact",
				Raw:   `scw artifact-registry artifact create-tag name=v1.0.0 artifact-id=11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}

func artifactRegistryArtifactDeleteTags() *core.Command {
	return &core.Command{
		Short:      `Remove one or many tag(s) from the artifact`,
		Long:       `The artifact is not deleted.`,
		Namespace:  "artifact-registry",
		Resource:   "artifact",
		Verb:       "delete-tags",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[artifactregistry.DeleteArtifactTagsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "names.{index}",
				Short:      `Names of the tags to delete`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "artifact-id",
				Short:      `ID of the artifact to detach the tag from`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.RegionArgSpec(scw.RegionItMil),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*artifactregistry.DeleteArtifactTagsRequest)

			client := core.ExtractClient(ctx)
			api := artifactregistry.NewAPI(client)

			return api.DeleteArtifactTags(request, scw.WithContext(ctx))
		},
		Examples: []*core.Example{
			{
				Short: "Remove tags from an artifact",
				Raw:   `scw artifact-registry artifact delete-tags names.0=v1.0.0 names.1=latest artifact-id=11111111-1111-1111-1111-111111111111`,
			},
		},
	}
}
