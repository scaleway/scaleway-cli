// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

package audit_trail

import (
	"context"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/audit_trail/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// always import dependencies
var (
	_ = scw.RegionFrPar
)

func GetGeneratedCommands() *core.Commands {
	return core.NewCommands(
		auditTrailRoot(),
		auditTrailEvent(),
		auditTrailProduct(),
		auditTrailEventList(),
		auditTrailProductList(),
	)
}

func auditTrailRoot() *core.Command {
	return &core.Command{
		Short:     `This API allows you to ensure accountability and security by recording events and changes performed within your Scaleway Organization.`,
		Long:      `This API allows you to ensure accountability and security by recording events and changes performed within your Scaleway Organization.`,
		Namespace: "audit-trail",
	}
}

func auditTrailEvent() *core.Command {
	return &core.Command{
		Short:     `Represent an entry in the Audit Trail`,
		Long:      `Represent an entry in the Audit Trail.`,
		Namespace: "audit-trail",
		Resource:  "event",
	}
}

func auditTrailProduct() *core.Command {
	return &core.Command{
		Short:     `Product integrated with Audit Trail`,
		Long:      `Product integrated with Audit Trail.`,
		Namespace: "audit-trail",
		Resource:  "product",
	}
}

func auditTrailEventList() *core.Command {
	return &core.Command{
		Short:      `List events`,
		Long:       `Retrieve the list of Audit Trail events for a Scaleway Organization and/or Project. You must specify the ` + "`" + `organization_id` + "`" + ` and optionally, the ` + "`" + `project_id` + "`" + `.`,
		Namespace:  "audit-trail",
		Resource:   "event",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[audit_trail.ListEventsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "project-id",
				Short:      `(Optional) ID of the Project containing the Audit Trail events`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "resource-type",
				Short:      `(Optional) Type of the Scaleway resource`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_type",
					"secm_secret",
					"secm_secret_version",
					"kube_cluster",
					"kube_pool",
					"kube_node",
					"kube_acl",
					"keym_key",
					"iam_user",
					"iam_application",
					"iam_group",
					"iam_policy",
					"iam_api_key",
					"iam_ssh_key",
					"iam_rule",
					"iam_saml",
					"iam_saml_certificate",
					"iam_scim",
					"iam_scim_token",
					"secret_manager_secret",
					"secret_manager_version",
					"key_manager_key",
					"account_user",
					"account_organization",
					"account_project",
					"account_contract_signature",
					"instance_dedicated_pool",
					"instance_server",
					"instance_placement_group",
					"instance_security_group",
					"instance_volume",
					"instance_snapshot",
					"instance_image",
					"instance_template",
					"instance_private_network_interface",
					"apple_silicon_server",
					"baremetal_server",
					"baremetal_setting",
					"ipam_ip",
					"sbs_volume",
					"sbs_snapshot",
					"load_balancer_lb",
					"load_balancer_ip",
					"load_balancer_frontend",
					"load_balancer_backend",
					"load_balancer_route",
					"load_balancer_acl",
					"load_balancer_certificate",
					"sfs_filesystem",
					"vpc_private_network",
					"vpc_vpc",
					"vpc_subnet",
					"vpc_route",
					"vpc_acl",
					"vpc_connector",
					"vpc_ingress_rule",
					"edge_services_plan",
					"edge_services_pipeline",
					"edge_services_vpc_endpoint",
					"edge_services_dns_stage",
					"edge_services_tls_stage",
					"edge_services_cache_stage",
					"edge_services_route_stage",
					"edge_services_route_rules",
					"edge_services_waf_stage",
					"edge_services_backend_stage",
					"s2s_vpn_gateway",
					"s2s_customer_gateway",
					"s2s_routing_policy",
					"s2s_connection",
					"vpc_gw_gateway",
					"vpc_gw_gateway_network",
					"vpc_gw_dhcp",
					"vpc_gw_dhcp_entry",
					"vpc_gw_pat_rule",
					"vpc_gw_ip",
					"audit_trail_export_job",
					"rdb_instance",
					"rdb_instance_backup",
					"rdb_instance_endpoint",
					"rdb_instance_logs",
					"rdb_instance_read_replica",
					"rdb_instance_snapshot",
					"mongodb_instance",
					"mongodb_instance_snapshot",
					"mongodb_instance_endpoint",
					"mongodb_instance_maintenance",
					"apple_silicon_runner",
					"audit_trail_alert_rule",
					"audit_trail_custom_alert_rule",
					"dtwh_deployment",
					"dtwh_deployment_endpoint",
					"dtwh_deployment_database",
					"dtwh_deployment_user",
					"ssdb_database",
					"ssdb_database_backup",
					"observability_datasource",
					"observability_token",
					"observability_exporter",
					"ili_partner",
					"ili_connection",
					"ili_link",
					"ili_routing_policy",
					"autoscaling_group",
					"gapi_dedicated_deployment",
					"gapi_dedicated_model",
					"serverless_containers_namespace",
					"serverless_containers_container",
					"serverless_containers_domain",
					"serverless_containers_trigger",
					"serverless_functions_namespace",
					"serverless_functions_function",
					"serverless_functions_domain",
					"serverless_functions_cron",
					"serverless_functions_trigger",
					"wofl_workflow_definition",
					"wofl_workflow_run",
					"wofl_workflow_version",
					"annotations_key",
					"annotations_value",
					"annotations_binding",
					"serverless_jobs_job_definition",
					"serverless_jobs_job_run",
					"serverless_jobs_secret",
					"serverless_jobs_trigger",
					"kafka_cluster",
					"account_folder",
				},
			},
			{
				Name:       "method-name",
				Short:      `(Optional) Name of the method of the API call performed`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "status",
				Short:      `(Optional) HTTP status code of the request. Returns either ` + "`" + `200` + "`" + ` if the request was successful or ` + "`" + `403` + "`" + ` if the permission was denied`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "recorded-after",
				Short:      `(Optional) The ` + "`" + `recorded_after` + "`" + ` parameter defines the earliest timestamp from which Audit Trail events are retrieved. Returns ` + "`" + `one hour ago` + "`" + ` by default`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "recorded-before",
				Short:      `(Optional) The ` + "`" + `recorded_before` + "`" + ` parameter defines the latest timestamp up to which Audit Trail events are retrieved. Returns ` + "`" + `now` + "`" + ` by default`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "order-by",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"recorded_at_desc",
					"recorded_at_asc",
				},
			},
			{
				Name:       "page-size",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "page-token",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "product-name",
				Short:      `(Optional) Name of the Scaleway product in a hyphenated format`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "service-name",
				Short:      `(Optional) Name of the service of the API call performed`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "resource-id",
				Short:      `(Optional) ID of the Scaleway resource`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "principal-id",
				Short:      `(Optional) ID of the User or IAM application at the origin of the event`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "source-ip",
				Short:      `(Optional) IP address at the origin of the event`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.OrganizationIDArgSpec(),
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.RegionNlAms,
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*audit_trail.ListEventsRequest)

			client := core.ExtractClient(ctx)
			api := audit_trail.NewAPI(client)

			return api.ListEvents(request, scw.WithContext(ctx))
		},
	}
}

func auditTrailProductList() *core.Command {
	return &core.Command{
		Short:      `Retrieve the list of Scaleway resources for which you have Audit Trail events`,
		Long:       `Retrieve the list of Scaleway resources for which you have Audit Trail events.`,
		Namespace:  "audit-trail",
		Resource:   "product",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[audit_trail.ListProductsRequest](),
		ArgSpecs: core.ArgSpecs{
			core.OrganizationIDArgSpec(),
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.RegionNlAms,
			),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*audit_trail.ListProductsRequest)

			client := core.ExtractClient(ctx)
			api := audit_trail.NewAPI(client)

			return api.ListProducts(request, scw.WithContext(ctx))
		},
	}
}
