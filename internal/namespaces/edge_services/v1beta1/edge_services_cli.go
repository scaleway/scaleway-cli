// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

package edge_services

import (
	"context"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/edge_services/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// always import dependencies
var (
	_ = scw.RegionFrPar
)

func GetGeneratedCommands() *core.Commands {
	return core.NewCommands(
		edgeServicesRoot(),
		edgeServicesPlan(),
		edgeServicesPipeline(),
		edgeServicesDNSStage(),
		edgeServicesTLSStage(),
		edgeServicesCacheStage(),
		edgeServicesWafStage(),
		edgeServicesRouteStage(),
		edgeServicesRouteRules(),
		edgeServicesBackendStage(),
		edgeServicesPurgeRequest(),
		edgeServicesPipelineList(),
		edgeServicesPipelineCreate(),
		edgeServicesPipelineGet(),
		edgeServicesPipelineUpdate(),
		edgeServicesPipelineDelete(),
		edgeServicesPipelineListHead(),
		edgeServicesPipelineSetHead(),
		edgeServicesDNSStageList(),
		edgeServicesDNSStageCreate(),
		edgeServicesDNSStageGet(),
		edgeServicesDNSStageUpdate(),
		edgeServicesDNSStageDelete(),
		edgeServicesTLSStageList(),
		edgeServicesTLSStageCreate(),
		edgeServicesTLSStageGet(),
		edgeServicesTLSStageUpdate(),
		edgeServicesTLSStageDelete(),
		edgeServicesCacheStageList(),
		edgeServicesCacheStageCreate(),
		edgeServicesCacheStageGet(),
		edgeServicesCacheStageUpdate(),
		edgeServicesCacheStageDelete(),
		edgeServicesBackendStageList(),
		edgeServicesBackendStageCreate(),
		edgeServicesBackendStageGet(),
		edgeServicesBackendStageUpdate(),
		edgeServicesBackendStageDelete(),
		edgeServicesWafStageList(),
		edgeServicesWafStageCreate(),
		edgeServicesWafStageGet(),
		edgeServicesWafStageUpdate(),
		edgeServicesWafStageDelete(),
		edgeServicesRouteStageList(),
		edgeServicesRouteStageCreate(),
		edgeServicesRouteStageGet(),
		edgeServicesRouteStageUpdate(),
		edgeServicesRouteStageDelete(),
		edgeServicesRouteRulesList(),
		edgeServicesRouteRulesSet(),
		edgeServicesRouteRulesAdd(),
		edgeServicesPurgeRequestList(),
		edgeServicesPurgeRequestCreate(),
		edgeServicesPurgeRequestGet(),
		edgeServicesPlanList(),
		edgeServicesPlanSelect(),
		edgeServicesPlanGet(),
		edgeServicesPlanDelete(),
	)
}

func edgeServicesRoot() *core.Command {
	return &core.Command{
		Short:     `Edge Services API`,
		Long:      ``,
		Namespace: "edge-services",
	}
}

func edgeServicesPlan() *core.Command {
	return &core.Command{
		Short:     `Plan management commands`,
		Long:      `Plan management commands.`,
		Namespace: "edge-services",
		Resource:  "plan",
	}
}

func edgeServicesPipeline() *core.Command {
	return &core.Command{
		Short:     `Pipeline management commands`,
		Long:      `Pipeline management commands.`,
		Namespace: "edge-services",
		Resource:  "pipeline",
	}
}

func edgeServicesDNSStage() *core.Command {
	return &core.Command{
		Short:     `DNS-stage management commands`,
		Long:      `DNS-stage management commands.`,
		Namespace: "edge-services",
		Resource:  "dns-stage",
	}
}

func edgeServicesTLSStage() *core.Command {
	return &core.Command{
		Short:     `TLS-stage management commands`,
		Long:      `TLS-stage management commands.`,
		Namespace: "edge-services",
		Resource:  "tls-stage",
	}
}

func edgeServicesCacheStage() *core.Command {
	return &core.Command{
		Short:     `Cache-stage management commands`,
		Long:      `Cache-stage management commands.`,
		Namespace: "edge-services",
		Resource:  "cache-stage",
	}
}

func edgeServicesWafStage() *core.Command {
	return &core.Command{
		Short:     `WAF-stage management commands`,
		Long:      `WAF-stage management commands.`,
		Namespace: "edge-services",
		Resource:  "waf-stage",
	}
}

func edgeServicesRouteStage() *core.Command {
	return &core.Command{
		Short:     `Route-stage management commands`,
		Long:      `Route-stage management commands.`,
		Namespace: "edge-services",
		Resource:  "route-stage",
	}
}

func edgeServicesRouteRules() *core.Command {
	return &core.Command{
		Short:     `Route-rules management commands`,
		Long:      `Route-rules management commands.`,
		Namespace: "edge-services",
		Resource:  "route-rules",
	}
}

func edgeServicesBackendStage() *core.Command {
	return &core.Command{
		Short:     `Backend-stage management commands`,
		Long:      `Backend-stage management commands.`,
		Namespace: "edge-services",
		Resource:  "backend-stage",
	}
}

func edgeServicesPurgeRequest() *core.Command {
	return &core.Command{
		Short:     `Purge-request management commands`,
		Long:      `Purge-request management commands.`,
		Namespace: "edge-services",
		Resource:  "purge-request",
	}
}

func edgeServicesPipelineList() *core.Command {
	return &core.Command{
		Short:      `List pipelines`,
		Long:       `List all pipelines, for a Scaleway Organization or Scaleway Project. By default, the pipelines returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "pipeline",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListPipelinesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of pipelines in the response`,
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
				Short:      `Pipeline name to filter for. Only pipelines with this string within their name will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "project-id",
				Short:      `Project ID to filter for. Only pipelines from this Project will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "has-backend-stage-lb",
				Short:      `Filter on backend stage. Only pipelines with a Load Balancer origin will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "organization-id",
				Short:      `Organization ID to filter for. Only pipelines from this Organization will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListPipelinesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListPipelines(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Pipelines, nil
		},
	}
}

func edgeServicesPipelineCreate() *core.Command {
	return &core.Command{
		Short:      `Create pipeline`,
		Long:       `Create a new pipeline. You must specify a ` + "`" + `dns_stage_id` + "`" + ` to form a stage-chain that goes all the way to the backend stage (origin), so the HTTP request will be processed according to the stages you created.`,
		Namespace:  "edge-services",
		Resource:   "pipeline",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreatePipelineRequest](),
		ArgSpecs: core.ArgSpecs{
			core.ProjectIDArgSpec(),
			{
				Name:       "name",
				Short:      `Name of the pipeline`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "description",
				Short:      `Description of the pipeline`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreatePipelineRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreatePipeline(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPipelineGet() *core.Command {
	return &core.Command{
		Short:      `Get pipeline`,
		Long:       `Retrieve information about an existing pipeline, specified by its ` + "`" + `pipeline_id` + "`" + `. Its full details, including errors, are returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "pipeline",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetPipelineRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `ID of the requested pipeline`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetPipelineRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetPipeline(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPipelineUpdate() *core.Command {
	return &core.Command{
		Short:      `Update pipeline`,
		Long:       `Update the parameters of an existing pipeline, specified by its ` + "`" + `pipeline_id` + "`" + `. Parameters which can be updated include the ` + "`" + `name` + "`" + `, ` + "`" + `description` + "`" + ` and ` + "`" + `dns_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "pipeline",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.UpdatePipelineRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `ID of the pipeline to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "name",
				Short:      `Name of the pipeline`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "description",
				Short:      `Description of the pipeline`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.UpdatePipelineRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.UpdatePipeline(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPipelineDelete() *core.Command {
	return &core.Command{
		Short:      `Delete pipeline`,
		Long:       `Delete an existing pipeline, specified by its ` + "`" + `pipeline_id` + "`" + `. Deleting a pipeline is permanent, and cannot be undone. Note that all stages linked to the pipeline are also deleted.`,
		Namespace:  "edge-services",
		Resource:   "pipeline",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeletePipelineRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `ID of the pipeline to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeletePipelineRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeletePipeline(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "pipeline",
				Verb:     "delete",
			}, nil
		},
	}
}

func edgeServicesPipelineListHead() *core.Command {
	return &core.Command{
		Short:      `List Head stage for your pipeline.`,
		Long:       `List Head stage for your pipeline.`,
		Namespace:  "edge-services",
		Resource:   "pipeline",
		Verb:       "list-head",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListHeadStagesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `ID of the pipeline to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListHeadStagesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListHeadStages(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.HeadStages, nil
		},
	}
}

func edgeServicesPipelineSetHead() *core.Command {
	return &core.Command{
		Short:      `Configure a entry point to your pipeline. You must specify a ` + "`" + `head stage` + "`" + ` to form a stage-chain that goes all the way to the backend stage (origin), so the HTTP request will be processed according to the stages you created.`,
		Long:       `You must specify either a ` + "`" + `add_new_head_stage` + "`" + ` (to add a new head stage), ` + "`" + `remove_head_stage` + "`" + ` (to remove a head stage) or ` + "`" + `swap_head_stage` + "`" + ` (to replace a head stage).`,
		Namespace:  "edge-services",
		Resource:   "pipeline",
		Verb:       "set-head",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.SetHeadStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `ID of the pipeline to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "add-new-head-stage.new-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "remove-head-stage.remove-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "swap-head-stage.new-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "swap-head-stage.current-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.SetHeadStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.SetHeadStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesDNSStageList() *core.Command {
	return &core.Command{
		Short:      `List DNS stages`,
		Long:       `List all DNS stages, for a Scaleway Organization or Scaleway Project. By default, the DNS stages returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "dns-stage",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListDNSStagesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of DNS stages in the response`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
				},
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID to filter for. Only DNS stages from this pipeline will be returned`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "fqdn",
				Short:      `Fully Qualified Domain Name to filter for (in the format subdomain.example.com). Only DNS stages with this FQDN will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListDNSStagesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListDNSStages(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Stages, nil
		},
	}
}

func edgeServicesDNSStageCreate() *core.Command {
	return &core.Command{
		Short:      `Create DNS stage`,
		Long:       `Create a new DNS stage. You must specify the ` + "`" + `fqdns` + "`" + ` field to customize the domain endpoint, using a domain you already own.`,
		Namespace:  "edge-services",
		Resource:   "dns-stage",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreateDNSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "fqdns.{index}",
				Short:      `Custom Fully Qualified Domain Name to be configured (only 1 FQDN can be setup for now)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tls-stage-id",
				Short:      `TLS stage ID the DNS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "cache-stage-id",
				Short:      `Cache stage ID the DNS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `Backend stage ID the DNS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID the DNS stage belongs to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "wildcard-domain",
				Short:      `Support of wildcard (subdomains) for the given domain (a wildcard certificate is required to make it work). Requires a Professional plan or above`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreateDNSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreateDNSStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesDNSStageGet() *core.Command {
	return &core.Command{
		Short:      `Get DNS stage`,
		Long:       `Retrieve information about an existing DNS stage, specified by its ` + "`" + `dns_stage_id` + "`" + `. Its full details, including FQDNs, are returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "dns-stage",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetDNSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-stage-id",
				Short:      `ID of the requested DNS stage`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetDNSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetDNSStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesDNSStageUpdate() *core.Command {
	return &core.Command{
		Short:      `Update DNS stage`,
		Long:       `Update the parameters of an existing DNS stage, specified by its ` + "`" + `dns_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "dns-stage",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.UpdateDNSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-stage-id",
				Short:      `ID of the DNS stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "fqdns.{index}",
				Short:      `Custom Fully Qualified Domain Name to be configured (only 1 FQDN can be setup for now)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tls-stage-id",
				Short:      `TLS stage ID the DNS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "cache-stage-id",
				Short:      `Cache stage ID the DNS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `Backend stage ID the DNS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "wildcard-domain",
				Short:      `Support of wildcard (subdomains) for the given domain (a wildcard certificate is required to make it work). Requires a Professional plan or above`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.UpdateDNSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.UpdateDNSStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesDNSStageDelete() *core.Command {
	return &core.Command{
		Short:      `Delete DNS stage`,
		Long:       `Delete an existing DNS stage, specified by its ` + "`" + `dns_stage_id` + "`" + `. Deleting a DNS stage is permanent, and cannot be undone.`,
		Namespace:  "edge-services",
		Resource:   "dns-stage",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeleteDNSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-stage-id",
				Short:      `ID of the DNS stage to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeleteDNSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeleteDNSStage(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "dns-stage",
				Verb:     "delete",
			}, nil
		},
	}
}

func edgeServicesTLSStageList() *core.Command {
	return &core.Command{
		Short:      `List TLS stages`,
		Long:       `List all TLS stages, for a Scaleway Organization or Scaleway Project. By default, the TLS stages returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "tls-stage",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListTLSStagesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of TLS stages in the response`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
				},
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID to filter for. Only TLS stages from this pipeline will be returned`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "secret-id",
				Short:      `Secret ID to filter for. Only TLS stages with this Secret ID will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "secret-region",
				Short:      `Secret region to filter for. Only TLS stages with a Secret in this region will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListTLSStagesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListTLSStages(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Stages, nil
		},
	}
}

func edgeServicesTLSStageCreate() *core.Command {
	return &core.Command{
		Short:      `Create TLS stage`,
		Long:       `Create a new TLS stage. You must specify either the ` + "`" + `secrets` + "`" + ` or ` + "`" + `managed_certificate` + "`" + ` fields to customize the SSL/TLS certificate of your endpoint. Choose ` + "`" + `secrets` + "`" + ` if you are using a pre-existing certificate held in Scaleway Secret Manager, or ` + "`" + `managed_certificate` + "`" + ` to let Scaleway generate and manage a Let's Encrypt certificate for your customized endpoint.`,
		Namespace:  "edge-services",
		Resource:   "tls-stage",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreateTLSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "secrets.{index}.secret-id",
				Short:      `ID of the Secret`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "secrets.{index}.region",
				Short:      `Region of the Secret`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "managed-certificate",
				Short:      `True when Scaleway generates and manages a Let's Encrypt certificate for the TLS stage/custom endpoint`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "cache-stage-id",
				Short:      `Cache stage ID the TLS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `Backend stage ID the TLS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID the TLS stage belongs to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "waf-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreateTLSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreateTLSStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesTLSStageGet() *core.Command {
	return &core.Command{
		Short:      `Get TLS stage`,
		Long:       `Retrieve information about an existing TLS stage, specified by its ` + "`" + `tls_stage_id` + "`" + `. Its full details, including secrets and certificate expiration date are returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "tls-stage",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetTLSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "tls-stage-id",
				Short:      `ID of the requested TLS stage`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetTLSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetTLSStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesTLSStageUpdate() *core.Command {
	return &core.Command{
		Short:      `Update TLS stage`,
		Long:       `Update the parameters of an existing TLS stage, specified by its ` + "`" + `tls_stage_id` + "`" + `. Both ` + "`" + `tls_secrets_config` + "`" + ` and ` + "`" + `managed_certificate` + "`" + ` parameters can be updated.`,
		Namespace:  "edge-services",
		Resource:   "tls-stage",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.UpdateTLSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "tls-stage-id",
				Short:      `ID of the TLS stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "tls-secrets-config.tls-secrets.{index}.secret-id",
				Short:      `ID of the Secret`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tls-secrets-config.tls-secrets.{index}.region",
				Short:      `Region of the Secret`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "managed-certificate",
				Short:      `True when Scaleway generates and manages a Let's Encrypt certificate for the TLS stage/custom endpoint`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "cache-stage-id",
				Short:      `Cache stage ID the TLS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `Backend stage ID the TLS stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "waf-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.UpdateTLSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.UpdateTLSStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesTLSStageDelete() *core.Command {
	return &core.Command{
		Short:      `Delete TLS stage`,
		Long:       `Delete an existing TLS stage, specified by its ` + "`" + `tls_stage_id` + "`" + `. Deleting a TLS stage is permanent, and cannot be undone.`,
		Namespace:  "edge-services",
		Resource:   "tls-stage",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeleteTLSStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "tls-stage-id",
				Short:      `ID of the TLS stage to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeleteTLSStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeleteTLSStage(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "tls-stage",
				Verb:     "delete",
			}, nil
		},
	}
}

func edgeServicesCacheStageList() *core.Command {
	return &core.Command{
		Short:      `List cache stages`,
		Long:       `List all cache stages, for a Scaleway Organization or Scaleway Project. By default, the cache stages returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "cache-stage",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListCacheStagesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of cache stages in the response`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
				},
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID to filter for. Only cache stages from this pipeline will be returned`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListCacheStagesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListCacheStages(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Stages, nil
		},
	}
}

func edgeServicesCacheStageCreate() *core.Command {
	return &core.Command{
		Short:      `Create cache stage`,
		Long:       `Create a new cache stage. You must specify the ` + "`" + `fallback_ttl` + "`" + ` field to customize the TTL of the cache.`,
		Namespace:  "edge-services",
		Resource:   "cache-stage",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreateCacheStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "fallback-ttl",
				Short:      `Time To Live (TTL) in seconds. Defines how long content is cached`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				Default:    core.DefaultValueSetter("3600s"),
			},
			{
				Name:       "include-cookies",
				Short:      `Defines whether responses to requests with cookies must be stored in the cache`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `Backend stage ID the cache stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID the Cache stage belongs to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "waf-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreateCacheStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreateCacheStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesCacheStageGet() *core.Command {
	return &core.Command{
		Short:      `Get cache stage`,
		Long:       `Retrieve information about an existing cache stage, specified by its ` + "`" + `cache_stage_id` + "`" + `. Its full details, including Time To Live (TTL), are returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "cache-stage",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetCacheStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "cache-stage-id",
				Short:      `ID of the requested cache stage`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetCacheStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetCacheStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesCacheStageUpdate() *core.Command {
	return &core.Command{
		Short:      `Update cache stage`,
		Long:       `Update the parameters of an existing cache stage, specified by its ` + "`" + `cache_stage_id` + "`" + `. Parameters which can be updated include the ` + "`" + `fallback_ttl` + "`" + `, ` + "`" + `include_cookies` + "`" + ` and ` + "`" + `backend_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "cache-stage",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.UpdateCacheStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "cache-stage-id",
				Short:      `ID of the cache stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "fallback-ttl",
				Short:      `Time To Live (TTL) in seconds. Defines how long content is cached`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "include-cookies",
				Short:      `Defines whether responses to requests with cookies must be stored in the cache`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `Backend stage ID the cache stage will be linked to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "waf-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-stage-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.UpdateCacheStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.UpdateCacheStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesCacheStageDelete() *core.Command {
	return &core.Command{
		Short:      `Delete cache stage`,
		Long:       `Delete an existing cache stage, specified by its ` + "`" + `cache_stage_id` + "`" + `. Deleting a cache stage is permanent, and cannot be undone.`,
		Namespace:  "edge-services",
		Resource:   "cache-stage",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeleteCacheStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "cache-stage-id",
				Short:      `ID of the cache stage to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeleteCacheStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeleteCacheStage(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "cache-stage",
				Verb:     "delete",
			}, nil
		},
	}
}

func edgeServicesBackendStageList() *core.Command {
	return &core.Command{
		Short:      `List backend stages`,
		Long:       `List all backend stages, for a Scaleway Organization or Scaleway Project. By default, the backend stages returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "backend-stage",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListBackendStagesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of backend stages in the response`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
				},
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID to filter for. Only backend stages from this pipeline will be returned`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "bucket-name",
				Short:      `Bucket name to filter for. Only backend stages from this Bucket will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "bucket-region",
				Short:      `Bucket region to filter for. Only backend stages with buckets in this region will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "lb-id",
				Short:      `Load Balancer ID to filter for. Only backend stages with this Load Balancer will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListBackendStagesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListBackendStages(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Stages, nil
		},
	}
}

func edgeServicesBackendStageCreate() *core.Command {
	return &core.Command{
		Short:      `Create backend stage`,
		Long:       `Create a new backend stage. You must specify a type of backend (` + "`" + `scaleway_s3` + "`" + `, ` + "`" + `scaleway_lb` + "`" + `, etc.) to configure the origin.`,
		Namespace:  "edge-services",
		Resource:   "backend-stage",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreateBackendStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "scaleway-s3.bucket-name",
				Short:      `Name of the Bucket`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-s3.bucket-region",
				Short:      `Region of the Bucket`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-s3.is-website",
				Short:      `Defines whether the bucket website feature is enabled`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.id",
				Short:      `ID of the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.zone",
				Short:      `Zone of the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.frontend-id",
				Short:      `ID of the frontend linked to the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.is-ssl",
				Short:      `Defines whether the Load Balancer's frontend handles SSL connections`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.domain-name",
				Short:      `Fully Qualified Domain Name (in the format subdomain.example.com) to use in HTTP requests sent towards your Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.has-websocket",
				Short:      `Defines whether to forward websocket requests to the load balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.health-check-mode",
				Short:      `Health check mode used to probe the Load Balancer to determine whether it is reachable (` + "`" + `tcp` + "`" + ` or ` + "`" + `http` + "`" + `). By default (` + "`" + `tcp` + "`" + `), health checks establish a TCP connection to the Load Balancer. In ` + "`" + `http` + "`" + ` mode, health checks send an HTTP request to the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_healthcheck",
					"tcp",
					"http",
				},
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID the Backend stage belongs to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-serverless-container.region",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-serverless-container.container-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-serverless-function.region",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-serverless-function.function-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreateBackendStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreateBackendStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesBackendStageGet() *core.Command {
	return &core.Command{
		Short:      `Get backend stage`,
		Long:       `Retrieve information about an existing backend stage, specified by its ` + "`" + `backend_stage_id` + "`" + `. Its full details are returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "backend-stage",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetBackendStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "backend-stage-id",
				Short:      `ID of the requested backend stage`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetBackendStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetBackendStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesBackendStageUpdate() *core.Command {
	return &core.Command{
		Short:      `Update backend stage`,
		Long:       `Update the parameters of an existing backend stage, specified by its ` + "`" + `backend_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "backend-stage",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.UpdateBackendStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "backend-stage-id",
				Short:      `ID of the backend stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "scaleway-s3.bucket-name",
				Short:      `Name of the Bucket`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-s3.bucket-region",
				Short:      `Region of the Bucket`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-s3.is-website",
				Short:      `Defines whether the bucket website feature is enabled`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.id",
				Short:      `ID of the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.zone",
				Short:      `Zone of the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.frontend-id",
				Short:      `ID of the frontend linked to the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.is-ssl",
				Short:      `Defines whether the Load Balancer's frontend handles SSL connections`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.domain-name",
				Short:      `Fully Qualified Domain Name (in the format subdomain.example.com) to use in HTTP requests sent towards your Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.lbs.{index}.has-websocket",
				Short:      `Defines whether to forward websocket requests to the load balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-lb.health-check-mode",
				Short:      `Health check mode used to probe the Load Balancer to determine whether it is reachable (` + "`" + `tcp` + "`" + ` or ` + "`" + `http` + "`" + `). By default (` + "`" + `tcp` + "`" + `), health checks establish a TCP connection to the Load Balancer. In ` + "`" + `http` + "`" + ` mode, health checks send an HTTP request to the Load Balancer`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_healthcheck",
					"tcp",
					"http",
				},
			},
			{
				Name:       "scaleway-serverless-container.region",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-serverless-container.container-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-serverless-function.region",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "scaleway-serverless-function.function-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID the Backend stage belongs to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.UpdateBackendStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.UpdateBackendStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesBackendStageDelete() *core.Command {
	return &core.Command{
		Short:      `Delete backend stage`,
		Long:       `Delete an existing backend stage, specified by its ` + "`" + `backend_stage_id` + "`" + `. Deleting a backend stage is permanent, and cannot be undone.`,
		Namespace:  "edge-services",
		Resource:   "backend-stage",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeleteBackendStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "backend-stage-id",
				Short:      `ID of the backend stage to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeleteBackendStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeleteBackendStage(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "backend-stage",
				Verb:     "delete",
			}, nil
		},
	}
}

func edgeServicesWafStageList() *core.Command {
	return &core.Command{
		Short:      `List WAF stages`,
		Long:       `List all WAF stages, for a Scaleway Organization or Scaleway Project. By default, the WAF stages returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "waf-stage",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListWafStagesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of WAF stages in the response`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
				},
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID to filter for. Only WAF stages from this pipeline will be returned`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListWafStagesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListWafStages(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Stages, nil
		},
	}
}

func edgeServicesWafStageCreate() *core.Command {
	return &core.Command{
		Short:      `Create WAF stage`,
		Long:       `Create a new WAF stage. You must specify the ` + "`" + `mode` + "`" + ` and ` + "`" + `paranoia_level` + "`" + ` fields to customize the WAF.`,
		Namespace:  "edge-services",
		Resource:   "waf-stage",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreateWafStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID the WAF stage belongs to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "mode",
				Short:      `Mode defining WAF behavior (` + "`" + `disable` + "`" + `/` + "`" + `log_only` + "`" + `/` + "`" + `enable` + "`" + `)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_mode",
					"disable",
					"log_only",
					"enable",
				},
			},
			{
				Name:       "paranoia-level",
				Short:      `Sensitivity level (` + "`" + `1` + "`" + `,` + "`" + `2` + "`" + `,` + "`" + `3` + "`" + `,` + "`" + `4` + "`" + `) to use when classifying requests as malicious. With a high level, requests are more likely to be classed as malicious, and false positives are expected. With a lower level, requests are more likely to be classed as benign.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "exclusion-rules.rules.{index}.rule-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `ID of the backend stage to forward requests to after the WAF stage`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreateWafStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreateWafStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesWafStageGet() *core.Command {
	return &core.Command{
		Short:      `Get WAF stage`,
		Long:       `Retrieve information about an existing WAF stage, specified by its ` + "`" + `waf_stage_id` + "`" + `. Its full details are returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "waf-stage",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetWafStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "waf-stage-id",
				Short:      `ID of the requested WAF stage`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetWafStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetWafStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesWafStageUpdate() *core.Command {
	return &core.Command{
		Short:      `Update WAF stage`,
		Long:       `Update the parameters of an existing WAF stage, specified by its ` + "`" + `waf_stage_id` + "`" + `. Both ` + "`" + `mode` + "`" + ` and ` + "`" + `paranoia_level` + "`" + ` parameters can be updated.`,
		Namespace:  "edge-services",
		Resource:   "waf-stage",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.UpdateWafStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "waf-stage-id",
				Short:      `ID of the WAF stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "mode",
				Short:      `Mode defining WAF behavior (` + "`" + `disable` + "`" + `/` + "`" + `log_only` + "`" + `/` + "`" + `enable` + "`" + `)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_mode",
					"disable",
					"log_only",
					"enable",
				},
			},
			{
				Name:       "paranoia-level",
				Short:      `Sensitivity level (` + "`" + `1` + "`" + `,` + "`" + `2` + "`" + `,` + "`" + `3` + "`" + `,` + "`" + `4` + "`" + `) to use when classifying requests as malicious. With a high level, requests are more likely to be classed as malicious, and false positives are expected. With a lower level, requests are more likely to be classed as benign.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "exclusion-rules.rules.{index}.rule-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `ID of the backend stage to forward requests to after the WAF stage`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.UpdateWafStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.UpdateWafStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesWafStageDelete() *core.Command {
	return &core.Command{
		Short:      `Delete WAF stage`,
		Long:       `Delete an existing WAF stage, specified by its ` + "`" + `waf_stage_id` + "`" + `. Deleting a WAF stage is permanent, and cannot be undone.`,
		Namespace:  "edge-services",
		Resource:   "waf-stage",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeleteWafStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "waf-stage-id",
				Short:      `ID of the WAF stage to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeleteWafStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeleteWafStage(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "waf-stage",
				Verb:     "delete",
			}, nil
		},
	}
}

func edgeServicesRouteStageList() *core.Command {
	return &core.Command{
		Short:      `List route stages`,
		Long:       `List all route stages, for a given pipeline. By default, the route stages returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "route-stage",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListRouteStagesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of route stages in the response`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
				},
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID to filter for. Only route stages from this pipeline will be returned`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListRouteStagesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListRouteStages(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Stages, nil
		},
	}
}

func edgeServicesRouteStageCreate() *core.Command {
	return &core.Command{
		Short:      `Create route stage`,
		Long:       `Create a new route stage. You must specify the ` + "`" + `waf_stage_id` + "`" + ` or ` + "`" + `backend_stage_id` + "`" + ` fields to customize the route.`,
		Namespace:  "edge-services",
		Resource:   "route-stage",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreateRouteStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID the route stage belongs to`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "waf-stage-id",
				Short:      `ID of the WAF stage HTTP requests should be forwarded to when no rules are matched`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `ID of the backend stage HTTP requests should be forwarded to when no rules are matched`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreateRouteStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreateRouteStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesRouteStageGet() *core.Command {
	return &core.Command{
		Short:      `Get route stage`,
		Long:       `Retrieve information about an existing route stage, specified by its ` + "`" + `route_stage_id` + "`" + `. The summary of the route stage (without route rules) is returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "route-stage",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetRouteStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "route-stage-id",
				Short:      `ID of the requested route stage`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetRouteStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetRouteStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesRouteStageUpdate() *core.Command {
	return &core.Command{
		Short:      `Update route stage`,
		Long:       `Update the parameters of an existing route stage, specified by its ` + "`" + `route_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "route-stage",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.UpdateRouteStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "route-stage-id",
				Short:      `ID of the route stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "waf-stage-id",
				Short:      `ID of the WAF stage HTTP requests should be forwarded to when no rules are matched`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "backend-stage-id",
				Short:      `ID of the backend stage HTTP requests should be forwarded to when no rules are matched`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.UpdateRouteStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.UpdateRouteStage(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesRouteStageDelete() *core.Command {
	return &core.Command{
		Short:      `Delete route stage`,
		Long:       `Delete an existing route stage, specified by its ` + "`" + `route_stage_id` + "`" + `. Deleting a route stage is permanent, and cannot be undone.`,
		Namespace:  "edge-services",
		Resource:   "route-stage",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeleteRouteStageRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "route-stage-id",
				Short:      `ID of the route stage to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeleteRouteStageRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeleteRouteStage(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "route-stage",
				Verb:     "delete",
			}, nil
		},
	}
}

func edgeServicesRouteRulesList() *core.Command {
	return &core.Command{
		Short:      `List route rules`,
		Long:       `List all route rules of an existing route stage, specified by its ` + "`" + `route_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "route-rules",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListRouteRulesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "route-stage-id",
				Short:      `Route stage ID to filter for. Only route rules from this route stage will be returned`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListRouteRulesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.ListRouteRules(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesRouteRulesSet() *core.Command {
	return &core.Command{
		Short:      `Set route rules`,
		Long:       `Set the rules of an existing route stage, specified by its ` + "`" + `route_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "route-rules",
		Verb:       "set",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.SetRouteRulesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "route-stage-id",
				Short:      `ID of the route stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "route-rules.{index}.rule-http-match.method-filters.{index}",
				Short:      `HTTP methods to filter for. A request using any of these methods will be considered to match the rule. Possible values are ` + "`" + `get` + "`" + `, ` + "`" + `post` + "`" + `, ` + "`" + `put` + "`" + `, ` + "`" + `patch` + "`" + `, ` + "`" + `delete` + "`" + `, ` + "`" + `head` + "`" + `, ` + "`" + `options` + "`" + `. All methods will match if none is provided`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_method_filter",
					"get",
					"post",
					"put",
					"patch",
					"delete",
					"head",
					"options",
				},
			},
			{
				Name:       "route-rules.{index}.rule-http-match.path-filter.path-filter-type",
				Short:      `Type of filter to match for the HTTP URL path. For now, all path filters must be written in regex and use the ` + "`" + `regex` + "`" + ` type`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_path_filter",
					"regex",
				},
			},
			{
				Name:       "route-rules.{index}.rule-http-match.path-filter.value",
				Short:      `Value to be matched for the HTTP URL path`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-rules.{index}.rule-http-match.host-filter.host-filter-type",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_host_filter",
					"regex",
				},
			},
			{
				Name:       "route-rules.{index}.rule-http-match.host-filter.value",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-rules.{index}.backend-stage-id",
				Short:      `ID of the backend stage that requests matching the rule should be forwarded to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-rules.{index}.waf-stage-id",
				Short:      `ID of the WAF stage that requests matching the rule should be forwarded to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.SetRouteRulesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.SetRouteRules(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesRouteRulesAdd() *core.Command {
	return &core.Command{
		Short:      `Add route rules`,
		Long:       `Add route rules to an existing route stage, specified by its ` + "`" + `route_stage_id` + "`" + `.`,
		Namespace:  "edge-services",
		Resource:   "route-rules",
		Verb:       "add",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.AddRouteRulesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "route-stage-id",
				Short:      `ID of the route stage to update`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "route-rules.{index}.rule-http-match.method-filters.{index}",
				Short:      `HTTP methods to filter for. A request using any of these methods will be considered to match the rule. Possible values are ` + "`" + `get` + "`" + `, ` + "`" + `post` + "`" + `, ` + "`" + `put` + "`" + `, ` + "`" + `patch` + "`" + `, ` + "`" + `delete` + "`" + `, ` + "`" + `head` + "`" + `, ` + "`" + `options` + "`" + `. All methods will match if none is provided`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_method_filter",
					"get",
					"post",
					"put",
					"patch",
					"delete",
					"head",
					"options",
				},
			},
			{
				Name:       "route-rules.{index}.rule-http-match.path-filter.path-filter-type",
				Short:      `Type of filter to match for the HTTP URL path. For now, all path filters must be written in regex and use the ` + "`" + `regex` + "`" + ` type`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_path_filter",
					"regex",
				},
			},
			{
				Name:       "route-rules.{index}.rule-http-match.path-filter.value",
				Short:      `Value to be matched for the HTTP URL path`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-rules.{index}.rule-http-match.host-filter.host-filter-type",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_host_filter",
					"regex",
				},
			},
			{
				Name:       "route-rules.{index}.rule-http-match.host-filter.value",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-rules.{index}.backend-stage-id",
				Short:      `ID of the backend stage that requests matching the rule should be forwarded to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "route-rules.{index}.waf-stage-id",
				Short:      `ID of the WAF stage that requests matching the rule should be forwarded to`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "after-position",
				Short:      `Add rules after the given position`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "before-position",
				Short:      `Add rules before the given position`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.AddRouteRulesRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.AddRouteRules(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPurgeRequestList() *core.Command {
	return &core.Command{
		Short:      `List purge requests`,
		Long:       `List all purge requests, for a Scaleway Organization or Scaleway Project. This enables you to retrieve a history of all previously-made purge requests. By default, the purge requests returned in the list are ordered by creation date in ascending order, though this can be modified via the ` + "`" + `order_by` + "`" + ` field.`,
		Namespace:  "edge-services",
		Resource:   "purge-request",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.ListPurgeRequestsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of purge requests in the response`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
				},
			},
			{
				Name:       "project-id",
				Short:      `Project ID to filter for. Only purge requests from this Project will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID to filter for. Only purge requests from this pipeline will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "organization-id",
				Short:      `Organization ID to filter for. Only purge requests from this Organization will be returned`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.ListPurgeRequestsRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListPurgeRequests(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.PurgeRequests, nil
		},
	}
}

func edgeServicesPurgeRequestCreate() *core.Command {
	return &core.Command{
		Short:      `Create purge request`,
		Long:       `Create a new purge request. You must specify either the ` + "`" + `all` + "`" + ` field (to purge all content) or a list of ` + "`" + `assets` + "`" + ` (to define the precise assets to purge).`,
		Namespace:  "edge-services",
		Resource:   "purge-request",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.CreatePurgeRequestRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "pipeline-id",
				Short:      `Pipeline ID in which the purge request will be created`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "assets.{index}",
				Short:      `List of asserts to purge`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "all",
				Short:      `Defines whether to purge all content`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.CreatePurgeRequestRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.CreatePurgeRequest(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPurgeRequestGet() *core.Command {
	return &core.Command{
		Short:      `Get purge request`,
		Long:       `Retrieve information about a purge request, specified by its ` + "`" + `purge_request_id` + "`" + `. Its full details, including ` + "`" + `status` + "`" + ` and ` + "`" + `target` + "`" + `, are returned in the response object.`,
		Namespace:  "edge-services",
		Resource:   "purge-request",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetPurgeRequestRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "purge-request-id",
				Short:      `ID of the requested purge request`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetPurgeRequestRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetPurgeRequest(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPlanList() *core.Command {
	return &core.Command{
		Short:      `List plans`,
		Long:       `List all available Edge Services subscription plans.`,
		Namespace:  "edge-services",
		Resource:   "plan",
		Verb:       "list",
		Deprecated: false,
		ArgSpecs:   core.ArgSpecs{},
		Run: func(ctx context.Context, args any) (i any, e error) {

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.ListPlans()
		},
	}
}

func edgeServicesPlanSelect() *core.Command {
	return &core.Command{
		Short:      `Select plan`,
		Long:       `Subscribe to the Edge Services subscription plan of your choice, for the given Scaleway Project.`,
		Namespace:  "edge-services",
		Resource:   "plan",
		Verb:       "select",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.SelectPlanRequest](),
		ArgSpecs: core.ArgSpecs{
			core.ProjectIDArgSpec(),
			{
				Name:       "plan-name",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_name",
					"starter",
					"professional",
					"advanced",
				},
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.SelectPlanRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.SelectPlan(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPlanGet() *core.Command {
	return &core.Command{
		Short:      `Get plan`,
		Long:       `Get the current Edge Services subscription plan for your Scaleway Project.`,
		Namespace:  "edge-services",
		Resource:   "plan",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.GetCurrentPlanRequest](),
		ArgSpecs: core.ArgSpecs{
			core.ProjectIDArgSpec(),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.GetCurrentPlanRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)

			return api.GetCurrentPlan(request, scw.WithContext(ctx))
		},
	}
}

func edgeServicesPlanDelete() *core.Command {
	return &core.Command{
		Short:      `Delete plan`,
		Long:       `Unsubscribe from the current Edge Services subscription plan for your Scaleway Project.`,
		Namespace:  "edge-services",
		Resource:   "plan",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[edge_services.DeleteCurrentPlanRequest](),
		ArgSpecs: core.ArgSpecs{
			core.ProjectIDArgSpec(),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*edge_services.DeleteCurrentPlanRequest)

			client := core.ExtractClient(ctx)
			api := edge_services.NewAPI(client)
			e = api.DeleteCurrentPlan(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "plan",
				Verb:     "delete",
			}, nil
		},
	}
}
