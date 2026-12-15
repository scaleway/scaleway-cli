// This file was automatically generated. DO NOT EDIT.
// If you have any remark or suggestion do not hesitate to open an issue.

package domain

import (
	"context"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/domain/v2beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// always import dependencies
var (
	_ = scw.RegionFrPar
)

func GetGeneratedCommands() *core.Commands {
	return core.NewCommands(
		dnsRoot(),
		domainRoot(),
		dnsZone(),
		dnsRecord(),
		dnsTsigKey(),
		dnsVersion(),
		dnsCertificate(),
		domainTask(),
		domainContact(),
		domainDomain(),
		domainOrder(),
		domainHost(),
		domainTld(),
		domainExternalDomain(),
		dnsZoneList(),
		dnsZoneCreate(),
		dnsZoneUpdate(),
		dnsZoneClone(),
		dnsZoneDelete(),
		dnsRecordList(),
		dnsRecordBulkUpdate(),
		dnsRecordListNameservers(),
		dnsRecordUpdateNameservers(),
		dnsRecordClear(),
		dnsZoneExport(),
		dnsZoneImport(),
		dnsZoneRefresh(),
		dnsVersionList(),
		dnsVersionShow(),
		dnsVersionDiff(),
		dnsVersionRestore(),
		dnsCertificateGet(),
		dnsCertificateCreate(),
		dnsCertificateList(),
		dnsCertificateDelete(),
		dnsTsigKeyGet(),
		dnsTsigKeyDelete(),
		domainTaskList(),
		domainTaskListInboundTransfers(),
		domainTaskRetryInboundTransfer(),
		domainOrderBuy(),
		domainOrderRenew(),
		domainOrderTransfer(),
		domainOrderTrade(),
		domainExternalDomainRegister(),
		domainExternalDomainDelete(),
		domainContactCheckCompatibility(),
		domainContactList(),
		domainContactGet(),
		domainContactUpdate(),
		domainContactCreate(),
		domainDomainList(),
		domainDomainListRenewable(),
		domainDomainGet(),
		domainDomainUpdate(),
		domainDomainLockTransfer(),
		domainDomainUnlockTransfer(),
		domainDomainEnableAutoRenew(),
		domainDomainDisableAutoRenew(),
		domainDomainGetAuthCode(),
		domainDomainEnableDnssec(),
		domainDomainDisableDnssec(),
		domainDomainSearch(),
		domainTldList(),
		domainHostCreate(),
		domainHostList(),
		domainHostUpdate(),
		domainHostDelete(),
	)
}

func dnsRoot() *core.Command {
	return &core.Command{
		Short:     `This API allows you to manage your domains, DNS zones and records`,
		Long:      `This API allows you to manage your domains, DNS zones and records.`,
		Namespace: "dns",
	}
}

func domainRoot() *core.Command {
	return &core.Command{
		Short:     `Domain names - Registrar API`,
		Long:      `Manage your domains and contacts.`,
		Namespace: "domain",
	}
}

func dnsZone() *core.Command {
	return &core.Command{
		Short:     `DNS Zones management`,
		Long:      `DNS Zones management.`,
		Namespace: "dns",
		Resource:  "zone",
	}
}

func dnsRecord() *core.Command {
	return &core.Command{
		Short:     `DNS records management`,
		Long:      `DNS records management.`,
		Namespace: "dns",
		Resource:  "record",
	}
}

func dnsTsigKey() *core.Command {
	return &core.Command{
		Short:     `Transaction SIGnature key management`,
		Long:      `Transaction SIGnature key management.`,
		Namespace: "dns",
		Resource:  "tsig-key",
	}
}

func dnsVersion() *core.Command {
	return &core.Command{
		Short:     `DNS zones version management`,
		Long:      `DNS zones version management.`,
		Namespace: "dns",
		Resource:  "version",
	}
}

func dnsCertificate() *core.Command {
	return &core.Command{
		Short:     `TLS certificate management`,
		Long:      `TLS certificate management.`,
		Namespace: "dns",
		Resource:  "certificate",
	}
}

func domainTask() *core.Command {
	return &core.Command{
		Short:     `Task management`,
		Long:      `Task management.`,
		Namespace: "domain",
		Resource:  "task",
	}
}

func domainContact() *core.Command {
	return &core.Command{
		Short:     `Contact management`,
		Long:      `Contact management.`,
		Namespace: "domain",
		Resource:  "contact",
	}
}

func domainDomain() *core.Command {
	return &core.Command{
		Short:     `Domain management`,
		Long:      `Domain management.`,
		Namespace: "domain",
		Resource:  "domain",
	}
}

func domainOrder() *core.Command {
	return &core.Command{
		Short:     `Domain order operations`,
		Long:      `Domain order operations.`,
		Namespace: "domain",
		Resource:  "order",
	}
}

func domainHost() *core.Command {
	return &core.Command{
		Short:     `Domain host management`,
		Long:      `Domain host management.`,
		Namespace: "domain",
		Resource:  "host",
	}
}

func domainTld() *core.Command {
	return &core.Command{
		Short:     `TLD management`,
		Long:      `TLD management.`,
		Namespace: "domain",
		Resource:  "tld",
	}
}

func domainExternalDomain() *core.Command {
	return &core.Command{
		Short:     `External domain management`,
		Long:      `External domain management.`,
		Namespace: "domain",
		Resource:  "external-domain",
	}
}

func dnsZoneList() *core.Command {
	return &core.Command{
		Short:      `List DNS zones`,
		Long:       `Retrieve the list of DNS zones you can manage and filter DNS zones associated with specific domain names.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ListDNSZonesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "project-id",
				Short:      `Project ID on which to filter the returned DNS zones`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "order-by",
				Short:      `Sort order of the returned DNS zones`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"domain_asc",
					"domain_desc",
					"subdomain_asc",
					"subdomain_desc",
					"created_at_asc",
					"created_at_desc",
					"updated_at_asc",
					"updated_at_desc",
				},
			},
			{
				Name:       "domain",
				Short:      `Domain on which to filter the returned DNS zones`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "dns-zone",
				Short:      `DNS zone on which to filter the returned DNS zones`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "dns-zones.{index}",
				Short:      `DNS zones on which to filter the returned DNS zones`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "created-after",
				Short:      `Only list DNS zones created after this date`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "created-before",
				Short:      `Only list DNS zones created before this date`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "updated-after",
				Short:      `Only list DNS zones updated after this date`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "updated-before",
				Short:      `Only list DNS zones updated before this date`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "organization-id",
				Short:      `Organization ID on which to filter the returned DNS zones`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ListDNSZonesRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListDNSZones(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.DNSZones, nil
		},
		View: &core.View{Fields: []*core.ViewField{
			{
				FieldName: "Subdomain",
			},
			{
				FieldName: "Domain",
			},
			{
				FieldName: "Status",
			},
			{
				FieldName: "UpdatedAt",
			},
			{
				FieldName: "Message",
			},
			{
				FieldName: "ProjectID",
			},
			{
				FieldName: "Ns",
			},
			{
				FieldName: "NsDefault",
			},
			{
				FieldName: "NsMaster",
			},
			{
				FieldName: "LinkedProducts",
			},
		}},
	}
}

func dnsZoneCreate() *core.Command {
	return &core.Command{
		Short:      `Create a DNS zone`,
		Long:       `Create a new DNS zone specified by the domain name, the subdomain and the Project ID.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.CreateDNSZoneRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `Domain in which to create the DNS zone`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "subdomain",
				Short:      `Subdomain of the DNS zone to create`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.CreateDNSZoneRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.CreateDNSZone(request, scw.WithContext(ctx))
		},
	}
}

func dnsZoneUpdate() *core.Command {
	return &core.Command{
		Short:      `Update a DNS zone`,
		Long:       `Update the name and/or the Organizations for a DNS zone.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.UpdateDNSZoneRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `The full name of the DNS zone to modify. For a root zone (e.g., example.com), enter ` + "`" + `example.com` + "`" + `. For a specific sub-zone (e.g., prod.example.com), enter ` + "`" + `prod.example.com` + "`" + `.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-dns-zone",
				Short:      `Name of the new DNS zone to create`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.UpdateDNSZoneRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.UpdateDNSZone(request, scw.WithContext(ctx))
		},
	}
}

func dnsZoneClone() *core.Command {
	return &core.Command{
		Short:      `Clone a DNS zone`,
		Long:       `Clone an existing DNS zone with all its records into a new DNS zone.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "clone",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.CloneDNSZoneRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone to clone`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "dest-dns-zone",
				Short:      `Destination DNS zone in which to clone the chosen DNS zone`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "overwrite",
				Short:      `Specifies whether or not the destination DNS zone will be overwritten`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "project-id",
				Short:      `Project ID of the destination DNS zone`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.CloneDNSZoneRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.CloneDNSZone(request, scw.WithContext(ctx))
		},
	}
}

func dnsZoneDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a DNS zone`,
		Long:       `Delete a DNS zone and all its records.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.DeleteDNSZoneRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone to delete`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			core.ProjectIDArgSpec(),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.DeleteDNSZoneRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.DeleteDNSZone(request, scw.WithContext(ctx))
		},
	}
}

func dnsRecordList() *core.Command {
	return &core.Command{
		Short: `List records within a DNS zone`,
		Long: `Retrieve a list of DNS records within a DNS zone that has default name servers.
You can filter records by type and name.`,
		Namespace:  "dns",
		Resource:   "record",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ListDNSZoneRecordsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "project-id",
				Short:      `Project ID on which to filter the returned DNS zone records`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "order-by",
				Short:      `Sort order of the returned DNS zone records`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"name_asc",
					"name_desc",
				},
			},
			{
				Name:       "dns-zone",
				Short:      `DNS zone on which to filter the returned DNS zone records`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "name",
				Short:      `Name on which to filter the returned DNS zone records`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "type",
				Short:      `Record type on which to filter the returned DNS zone records`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown",
					"A",
					"AAAA",
					"CNAME",
					"TXT",
					"SRV",
					"TLSA",
					"MX",
					"NS",
					"PTR",
					"CAA",
					"ALIAS",
					"LOC",
					"SSHFP",
					"HINFO",
					"RP",
					"URI",
					"DS",
					"NAPTR",
					"DNAME",
					"SVCB",
					"HTTPS",
				},
			},
			{
				Name:       "id",
				Short:      `Record ID on which to filter the returned DNS zone records`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ListDNSZoneRecordsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListDNSZoneRecords(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Records, nil
		},
		View: &core.View{Fields: []*core.ViewField{
			{
				FieldName: "Name",
			},
			{
				FieldName: "Type",
			},
			{
				FieldName: "Data",
			},
			{
				FieldName: "Priority",
			},
			{
				FieldName: "TTL",
			},
			{
				FieldName: "Comment",
			},
			{
				FieldName: "ID",
			},
			{
				FieldName: "UpdatedAt",
			},
		}},
	}
}

func dnsRecordBulkUpdate() *core.Command {
	return &core.Command{
		Short: `Update records within a DNS zone`,
		Long: `Update records within a DNS zone that has default name servers and perform several actions on your records.

Actions include:
 - add: allows you to add a new record or add a new IP to an existing A record, for example
 - set: allows you to edit a record or edit an IP from an existing A record, for example
 - delete: allows you to delete a record or delete an IP from an existing A record, for example
 - clear: allows you to delete all records from a DNS zone

All edits will be versioned.`,
		Namespace:  "dns",
		Resource:   "record",
		Verb:       "bulk-update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.UpdateDNSZoneRecordsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone in which to update the DNS zone records`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "changes.{index}.add.records.{index}.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.name",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.priority",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.ttl",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.type",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown",
					"A",
					"AAAA",
					"CNAME",
					"TXT",
					"SRV",
					"TLSA",
					"MX",
					"NS",
					"PTR",
					"CAA",
					"ALIAS",
					"LOC",
					"SSHFP",
					"HINFO",
					"RP",
					"URI",
					"DS",
					"NAPTR",
					"DNAME",
					"SVCB",
					"HTTPS",
				},
			},
			{
				Name:       "changes.{index}.add.records.{index}.comment",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.geo-ip-config.matches.{index}.countries.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.geo-ip-config.matches.{index}.continents.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.geo-ip-config.matches.{index}.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.geo-ip-config.default",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.http-service-config.ips.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.http-service-config.must-contain",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.http-service-config.url",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.http-service-config.user-agent",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.http-service-config.strategy",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"random",
					"hashed",
					"all",
				},
			},
			{
				Name:       "changes.{index}.add.records.{index}.weighted-config.weighted-ips.{index}.ip",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.weighted-config.weighted-ips.{index}.weight",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.view-config.views.{index}.subnet",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.view-config.views.{index}.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.add.records.{index}.updated-at",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.id-fields.name",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.id-fields.type",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown",
					"A",
					"AAAA",
					"CNAME",
					"TXT",
					"SRV",
					"TLSA",
					"MX",
					"NS",
					"PTR",
					"CAA",
					"ALIAS",
					"LOC",
					"SSHFP",
					"HINFO",
					"RP",
					"URI",
					"DS",
					"NAPTR",
					"DNAME",
					"SVCB",
					"HTTPS",
				},
			},
			{
				Name:       "changes.{index}.set.id-fields.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.id-fields.ttl",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.name",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.priority",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.ttl",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.type",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown",
					"A",
					"AAAA",
					"CNAME",
					"TXT",
					"SRV",
					"TLSA",
					"MX",
					"NS",
					"PTR",
					"CAA",
					"ALIAS",
					"LOC",
					"SSHFP",
					"HINFO",
					"RP",
					"URI",
					"DS",
					"NAPTR",
					"DNAME",
					"SVCB",
					"HTTPS",
				},
			},
			{
				Name:       "changes.{index}.set.records.{index}.comment",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.geo-ip-config.matches.{index}.countries.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.geo-ip-config.matches.{index}.continents.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.geo-ip-config.matches.{index}.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.geo-ip-config.default",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.http-service-config.ips.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.http-service-config.must-contain",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.http-service-config.url",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.http-service-config.user-agent",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.http-service-config.strategy",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"random",
					"hashed",
					"all",
				},
			},
			{
				Name:       "changes.{index}.set.records.{index}.weighted-config.weighted-ips.{index}.ip",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.weighted-config.weighted-ips.{index}.weight",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.view-config.views.{index}.subnet",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.view-config.views.{index}.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.set.records.{index}.updated-at",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.delete.id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.delete.id-fields.name",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.delete.id-fields.type",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown",
					"A",
					"AAAA",
					"CNAME",
					"TXT",
					"SRV",
					"TLSA",
					"MX",
					"NS",
					"PTR",
					"CAA",
					"ALIAS",
					"LOC",
					"SSHFP",
					"HINFO",
					"RP",
					"URI",
					"DS",
					"NAPTR",
					"DNAME",
					"SVCB",
					"HTTPS",
				},
			},
			{
				Name:       "changes.{index}.delete.id-fields.data",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.delete.id-fields.ttl",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "changes.{index}.clear",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "return-all-records",
				Short:      `Specifies whether or not to return all the records`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "disallow-new-zone-creation",
				Short:      `Disable the creation of the target zone if it does not exist. Target zone creation is disabled by default`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "serial",
				Short:      `Use the provided serial (0) instead of the auto-increment serial`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.UpdateDNSZoneRecordsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.UpdateDNSZoneRecords(request, scw.WithContext(ctx))
		},
	}
}

func dnsRecordListNameservers() *core.Command {
	return &core.Command{
		Short:      `List name servers within a DNS zone`,
		Long:       `Retrieve a list of name servers within a DNS zone and their optional glue records.`,
		Namespace:  "dns",
		Resource:   "record",
		Verb:       "list-nameservers",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ListDNSZoneNameserversRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "project-id",
				Short:      `Project ID on which to filter the returned DNS zone name servers`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "dns-zone",
				Short:      `DNS zone on which to filter the returned DNS zone name servers`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ListDNSZoneNameserversRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.ListDNSZoneNameservers(request, scw.WithContext(ctx))
		},
	}
}

func dnsRecordUpdateNameservers() *core.Command {
	return &core.Command{
		Short:      `Update name servers within a DNS zone`,
		Long:       `Update name servers within a DNS zone and set optional glue records.`,
		Namespace:  "dns",
		Resource:   "record",
		Verb:       "update-nameservers",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.UpdateDNSZoneNameserversRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone in which to update the DNS zone name servers`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "ns.{index}.name",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "ns.{index}.ip.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.UpdateDNSZoneNameserversRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.UpdateDNSZoneNameservers(request, scw.WithContext(ctx))
		},
	}
}

func dnsRecordClear() *core.Command {
	return &core.Command{
		Short: `Clear records within a DNS zone`,
		Long: `Delete all records within a DNS zone that has default name servers.<br/>
All edits will be versioned.`,
		Namespace:  "dns",
		Resource:   "record",
		Verb:       "clear",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ClearDNSZoneRecordsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone to clear`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ClearDNSZoneRecordsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.ClearDNSZoneRecords(request, scw.WithContext(ctx))
		},
	}
}

func dnsZoneExport() *core.Command {
	return &core.Command{
		Short:      `Export a raw DNS zone`,
		Long:       `Export a DNS zone with default name servers, in a specific format.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "export",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ExportRawDNSZoneRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone to export`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "format",
				Short:      `DNS zone format`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				Default:    core.DefaultValueSetter("bind"),
				EnumValues: []string{
					"unknown_raw_format",
					"bind",
				},
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ExportRawDNSZoneRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.ExportRawDNSZone(request, scw.WithContext(ctx))
		},
	}
}

func dnsZoneImport() *core.Command {
	return &core.Command{
		Short:      `Import a raw DNS zone`,
		Long:       `Import and replace the format of records from a given provider, with default name servers.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "import",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ImportRawDNSZoneRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone to import`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "content",
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "format",
				Required:   false,
				Deprecated: true,
				Positional: false,
				EnumValues: []string{
					"unknown_raw_format",
					"bind",
				},
			},
			{
				Name:       "bind-source.content",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "axfr-source.name-server",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "axfr-source.tsig-key.name",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "axfr-source.tsig-key.key",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "axfr-source.tsig-key.algorithm",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ImportRawDNSZoneRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.ImportRawDNSZone(request, scw.WithContext(ctx))
		},
	}
}

func dnsZoneRefresh() *core.Command {
	return &core.Command{
		Short: `Refresh a DNS zone`,
		Long: `Refresh an SOA DNS zone to reload the records in the DNS zone and update the SOA serial.
You can recreate the given DNS zone and its sub DNS zone if needed.`,
		Namespace:  "dns",
		Resource:   "zone",
		Verb:       "refresh",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RefreshDNSZoneRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Short:      `DNS zone to refresh`,
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "recreate-dns-zone",
				Short:      `Specifies whether or not to recreate the DNS zone`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "recreate-sub-dns-zone",
				Short:      `Specifies whether or not to recreate the sub DNS zone`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RefreshDNSZoneRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.RefreshDNSZone(request, scw.WithContext(ctx))
		},
	}
}

func dnsVersionList() *core.Command {
	return &core.Command{
		Short: `List versions of a DNS zone`,
		Long: `Retrieve a list of a DNS zone's versions.<br/>
The maximum version count is 100. If the count reaches this limit, the oldest version will be deleted after each new modification.`,
		Namespace:  "dns",
		Resource:   "version",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ListDNSZoneVersionsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ListDNSZoneVersionsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListDNSZoneVersions(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Versions, nil
		},
		View: &core.View{Fields: []*core.ViewField{
			{
				FieldName: "ID",
			},
			{
				FieldName: "CreatedAt",
			},
		}},
	}
}

func dnsVersionShow() *core.Command {
	return &core.Command{
		Short:      `List records from a given version of a specific DNS zone`,
		Long:       `Retrieve a list of records from a specific DNS zone version.`,
		Namespace:  "dns",
		Resource:   "version",
		Verb:       "show",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ListDNSZoneVersionRecordsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone-version-id",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ListDNSZoneVersionRecordsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListDNSZoneVersionRecords(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Records, nil
		},
	}
}

func dnsVersionDiff() *core.Command {
	return &core.Command{
		Short:      `Access differences from a specific DNS zone version`,
		Long:       `Access a previous DNS zone version to see the differences from another specific version.`,
		Namespace:  "dns",
		Resource:   "version",
		Verb:       "diff",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.GetDNSZoneVersionDiffRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone-version-id",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.GetDNSZoneVersionDiffRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.GetDNSZoneVersionDiff(request, scw.WithContext(ctx))
		},
	}
}

func dnsVersionRestore() *core.Command {
	return &core.Command{
		Short:      `Restore a DNS zone version`,
		Long:       `Restore and activate a version of a specific DNS zone.`,
		Namespace:  "dns",
		Resource:   "version",
		Verb:       "restore",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RestoreDNSZoneVersionRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone-version-id",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RestoreDNSZoneVersionRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.RestoreDNSZoneVersion(request, scw.WithContext(ctx))
		},
	}
}

func dnsCertificateGet() *core.Command {
	return &core.Command{
		Short:      `Get a DNS zone's TLS certificate`,
		Long:       `Get the DNS zone's TLS certificate. If you do not have a certificate, the output returns ` + "`" + `no certificate found` + "`" + `.`,
		Namespace:  "dns",
		Resource:   "certificate",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.GetSSLCertificateRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.GetSSLCertificateRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.GetSSLCertificate(request, scw.WithContext(ctx))
		},
	}
}

func dnsCertificateCreate() *core.Command {
	return &core.Command{
		Short:      `Create or get the DNS zone's TLS certificate`,
		Long:       `Create a new TLS certificate or retrieve information about an existing TLS certificate.`,
		Namespace:  "dns",
		Resource:   "certificate",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.CreateSSLCertificateRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "alternative-dns-zones.{index}",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.CreateSSLCertificateRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.CreateSSLCertificate(request, scw.WithContext(ctx))
		},
	}
}

func dnsCertificateList() *core.Command {
	return &core.Command{
		Short:      `List a user's TLS certificates`,
		Long:       `List all the TLS certificates a user has created, specified by the user's Project ID and the DNS zone.`,
		Namespace:  "dns",
		Resource:   "certificate",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.ListSSLCertificatesRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
			{
				Name:       "project-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.ListSSLCertificatesRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListSSLCertificates(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Certificates, nil
		},
	}
}

func dnsCertificateDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a TLS certificate`,
		Long:       `Delete an existing TLS certificate specified by its DNS zone. Deleting a TLS certificate is permanent and cannot be undone.`,
		Namespace:  "dns",
		Resource:   "certificate",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.DeleteSSLCertificateRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.DeleteSSLCertificateRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.DeleteSSLCertificate(request, scw.WithContext(ctx))
		},
	}
}

func dnsTsigKeyGet() *core.Command {
	return &core.Command{
		Short:      `Get the DNS zone's TSIG key`,
		Long:       `Retrieve information about the TSIG key of a given DNS zone to allow AXFR requests.`,
		Namespace:  "dns",
		Resource:   "tsig-key",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.GetDNSZoneTsigKeyRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.GetDNSZoneTsigKeyRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)

			return api.GetDNSZoneTsigKey(request, scw.WithContext(ctx))
		},
	}
}

func dnsTsigKeyDelete() *core.Command {
	return &core.Command{
		Short:      `Delete the DNS zone's TSIG key`,
		Long:       `Delete an existing TSIG key specified by its DNS zone. Deleting a TSIG key is permanent and cannot be undone.`,
		Namespace:  "dns",
		Resource:   "tsig-key",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.DeleteDNSZoneTsigKeyRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "dns-zone",
				Required:   true,
				Deprecated: false,
				Positional: true,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.DeleteDNSZoneTsigKeyRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewAPI(client)
			e = api.DeleteDNSZoneTsigKey(request, scw.WithContext(ctx))
			if e != nil {
				return nil, e
			}

			return &core.SuccessResult{
				Resource: "tsig-key",
				Verb:     "delete",
			}, nil
		},
	}
}

func domainTaskList() *core.Command {
	return &core.Command{
		Short: `List tasks`,
		Long: `List all operations performed on the account.
You can filter the list of tasks by domain name.`,
		Namespace:  "domain",
		Resource:   "task",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIListTasksRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "project-id",
				Short:      `Filter tasks by project ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "domain",
				Short:      `Filter tasks by domain name.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "types.{index}",
				Short:      `Filter tasks by type.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown",
					"create_domain",
					"create_external_domain",
					"renew_domain",
					"transfer_domain",
					"trade_domain",
					"lock_domain_transfer",
					"unlock_domain_transfer",
					"enable_dnssec",
					"disable_dnssec",
					"update_domain",
					"update_contact",
					"delete_domain",
					"cancel_task",
					"generate_ssl_certificate",
					"renew_ssl_certificate",
					"send_message",
					"delete_domain_expired",
					"delete_external_domain",
					"create_host",
					"update_host",
					"delete_host",
					"move_project",
					"transfer_online_domain",
				},
			},
			{
				Name:       "statuses.{index}",
				Short:      `Filter tasks by status.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unavailable",
					"new",
					"waiting_payment",
					"pending",
					"success",
					"error",
				},
			},
			{
				Name:       "order-by",
				Short:      `Sort order of the returned tasks.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"domain_desc",
					"domain_asc",
					"type_asc",
					"type_desc",
					"status_asc",
					"status_desc",
					"updated_at_asc",
					"updated_at_desc",
				},
			},
			{
				Name:       "organization-id",
				Short:      `Filter tasks by organization ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIListTasksRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListTasks(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Tasks, nil
		},
	}
}

func domainTaskListInboundTransfers() *core.Command {
	return &core.Command{
		Short: `List inbound domain transfers`,
		Long: `List all inbound transfer operations on the account.
You can filter the list of inbound transfers by domain name.`,
		Namespace:  "domain",
		Resource:   "task",
		Verb:       "list-inbound-transfers",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIListInboundTransfersRequest](),
		ArgSpecs: core.ArgSpecs{
			core.ProjectIDArgSpec(),
			{
				Name:       "domain",
				Short:      `Filter inbound transfers by domain name.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.OrganizationIDArgSpec(),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIListInboundTransfersRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListInboundTransfers(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.InboundTransfers, nil
		},
	}
}

func domainTaskRetryInboundTransfer() *core.Command {
	return &core.Command{
		Short:      `Retry the inbound transfer of a domain`,
		Long:       `Request a retry for the transfer of a domain from another registrar to Scaleway Domains and DNS.`,
		Namespace:  "domain",
		Resource:   "task",
		Verb:       "retry-inbound-transfer",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIRetryInboundTransferRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain being transferred.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "auth-code",
				Short:      `An optional new auth code to replace the previous one for the retry.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIRetryInboundTransferRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.RetryInboundTransfer(request, scw.WithContext(ctx))
		},
	}
}

func domainOrderBuy() *core.Command {
	return &core.Command{
		Short: `Purchase domains`,
		Long: `Request the registration of domain names.
You can provide a domain's already existing contact or a new contact.`,
		Namespace:  "domain",
		Resource:   "order",
		Verb:       "buy",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIBuyDomainsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domains.{index}",
				Short:      `List of domains to purchase.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "duration-in-years",
				Short:      `Duration in years for the domain registration. Subject to TLD-specific minimum and maximum constraints.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "owner-contact-id",
				Short:      `ID of the existing contact to use as the domain's owner.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "owner-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "owner-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "owner-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "owner-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.contact-id",
				Short:      `ID of the contact to update.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format). Not updatable; returns an error if changed.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "owner-contact-update.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "owner-contact-update.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "owner-contact-update.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-update.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact-id",
				Short:      `ID of the existing contact to use as the domain's administrative contact. Optional; falls back to the owner contact if omitted.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "administrative-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "administrative-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "administrative-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact-id",
				Short:      `ID of the existing contact to use as the domain's technical contact. Optional; falls back to the owner contact if omitted.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "technical-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "technical-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "technical-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "technical-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "auto-renew",
				Short:      `Enable the ` + "`" + `auto renew` + "`" + ` feature for all the requested domains. This means the domain will be automatically renewed before its expiry date.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIBuyDomainsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.BuyDomains(request, scw.WithContext(ctx))
		},
	}
}

func domainOrderRenew() *core.Command {
	return &core.Command{
		Short:      `Renew domains`,
		Long:       `Request the renewal of one or more domain names.`,
		Namespace:  "domain",
		Resource:   "order",
		Verb:       "renew",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIRenewDomainsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domains.{index}",
				Short:      `List of domains to renew.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "duration-in-years",
				Short:      `Duration in years for the domain renewal. Subject to TLD-specific minimum and maximum constraints.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "force-late-renewal",
				Short:      `Confirm the late renewal (incurs extra fees).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIRenewDomainsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.RenewDomains(request, scw.WithContext(ctx))
		},
	}
}

func domainOrderTransfer() *core.Command {
	return &core.Command{
		Short:      `Transfer a domain`,
		Long:       `Request the transfer of a domain from another registrar to Scaleway Domains and DNS.`,
		Namespace:  "domain",
		Resource:   "order",
		Verb:       "transfer",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPITransferInDomainRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domains.{index}.domain",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "domains.{index}.auth-code",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
			{
				Name:       "owner-contact-id",
				Short:      `ID of the existing contact to use as the domain's owner.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "owner-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "owner-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "owner-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "owner-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact-id",
				Short:      `ID of the existing contact to use as the domain's administrative contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "administrative-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "administrative-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "administrative-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact-id",
				Short:      `ID of the existing contact to use as the domain's technical contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "technical-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "technical-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "technical-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "technical-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPITransferInDomainRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.TransferInDomain(request, scw.WithContext(ctx))
		},
	}
}

func domainOrderTrade() *core.Command {
	return &core.Command{
		Short: `Trade a domain's contact`,
		Long: `Request to change a domain's contact owner.<br/>
If you specify the ` + "`" + `organization_id` + "`" + ` of the domain's new owner, the contact will change from the current owner's Scaleway account to the new owner's Scaleway account.<br/>
If the new owner's current contact information is not available, the first ever contact they have created for previous domains is taken into account to operate the change.<br/>
If the new owner has never created a contact to register domains before, an error message displays.`,
		Namespace:  "domain",
		Resource:   "order",
		Verb:       "trade",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPITradeDomainRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to trade (change of owner/registrant).`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "project-id",
				Short:      `Project ID to associate with the domain after the trade. Also used to filter the new owner's contacts.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact-id",
				Short:      `ID of the existing contact to use as the domain's new owner.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "new-owner-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "new-owner-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "new-owner-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "new-owner-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "new-owner-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPITradeDomainRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.TradeDomain(request, scw.WithContext(ctx))
		},
	}
}

func domainExternalDomainRegister() *core.Command {
	return &core.Command{
		Short:      `Register an external domain`,
		Long:       `Request the registration of an external domain name.`,
		Namespace:  "domain",
		Resource:   "external-domain",
		Verb:       "register",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIRegisterExternalDomainRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The external domain name to register.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			core.ProjectIDArgSpec(),
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIRegisterExternalDomainRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.RegisterExternalDomain(request, scw.WithContext(ctx))
		},
	}
}

func domainExternalDomainDelete() *core.Command {
	return &core.Command{
		Short:      `Delete an external domain`,
		Long:       `Delete an external domain name.`,
		Namespace:  "domain",
		Resource:   "external-domain",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIDeleteExternalDomainRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The external domain name to delete.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIDeleteExternalDomainRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.DeleteExternalDomain(request, scw.WithContext(ctx))
		},
	}
}

func domainContactCheckCompatibility() *core.Command {
	return &core.Command{
		Short: `Check if contacts are compatible with a domain or a TLD`,
		Long: `Check whether contacts are compatible with a domain or a TLD.
If contacts are not compatible with either the domain or the TLD, the information that needs to be corrected is returned.`,
		Namespace:  "domain",
		Resource:   "contact",
		Verb:       "check-compatibility",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPICheckContactsCompatibilityRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domains.{index}",
				Short:      `List of domains to check contacts compatibility against.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tlds.{index}",
				Short:      `List of TLDs to check contacts compatibility against.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-id",
				Short:      `ID of the existing contact to check as the domain's owner.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "owner-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "owner-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "owner-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "owner-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact-id",
				Short:      `ID of the existing contact to check as the domain's administrative contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "administrative-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "administrative-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "administrative-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact-id",
				Short:      `ID of the existing contact to check as the domain's technical contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "technical-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "technical-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "technical-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "technical-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPICheckContactsCompatibilityRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.CheckContactsCompatibility(request, scw.WithContext(ctx))
		},
	}
}

func domainContactList() *core.Command {
	return &core.Command{
		Short: `List contacts`,
		Long: `Retrieve the list of contacts and their associated domains and roles.
You can filter the list by domain name.`,
		Namespace:  "domain",
		Resource:   "contact",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIListContactsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `Filter contacts by domain name.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "project-id",
				Short:      `Filter contacts by project ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "role",
				Short:      `Filter contacts by role (owner, administrative, technical).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_role",
					"owner",
					"administrative",
					"technical",
				},
			},
			{
				Name:       "email-status",
				Short:      `Filter contacts by email validation status.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"email_status_unknown",
					"validated",
					"not_validated",
					"invalid_email",
				},
			},
			{
				Name:       "order-by",
				Short:      `Sort order of the returned contacts`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"created_at_asc",
					"created_at_desc",
					"email_asc",
					"email_desc",
					"domains_count_asc",
					"domains_count_desc",
				},
			},
			{
				Name:       "status",
				Short:      `Filter by contact status`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"status_unknown",
					"active",
					"pending",
				},
			},
			{
				Name:       "legal-form",
				Short:      `Filter by legal form`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "email",
				Short:      `Filter by email address`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "search",
				Short:      `Fuzzy search in firstname, lastname, email, and company_name`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "compatibility-domains.{index}",
				Short:      `Reference domains to evaluate each listed contact against. Does not filter the list.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "compatibility-role",
				Short:      `Role the listed contacts are evaluated as, only meaningful with compatibility_domains. Defaults to owner.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_role",
					"owner",
					"administrative",
					"technical",
				},
			},
			{
				Name:       "organization-id",
				Short:      `Filter contacts by organization ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIListContactsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListContacts(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Contacts, nil
		},
	}
}

func domainContactGet() *core.Command {
	return &core.Command{
		Short:      `Get a contact`,
		Long:       `Retrieve a contact's details from the registrar using the given contact's ID.`,
		Namespace:  "domain",
		Resource:   "contact",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIGetContactRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "contact-id",
				Short:      `ID of the contact to retrieve.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIGetContactRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.GetContact(request, scw.WithContext(ctx))
		},
	}
}

func domainContactUpdate() *core.Command {
	return &core.Command{
		Short:      `Update contact`,
		Long:       `Edit the contact's information.`,
		Namespace:  "domain",
		Resource:   "contact",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIUpdateContactRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "contact-id",
				Short:      `ID of the contact to update.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format). Not updatable; returns an error if changed.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIUpdateContactRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.UpdateContact(request, scw.WithContext(ctx))
		},
	}
}

func domainContactCreate() *core.Command {
	return &core.Command{
		Short:      `Create contact`,
		Long:       `Create a new contact with the provided information.`,
		Namespace:  "domain",
		Resource:   "contact",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPICreateContactRequest](),
		ArgSpecs: core.ArgSpecs{
			core.ProjectIDArgSpec(),
			{
				Name:       "legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPICreateContactRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.CreateContact(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainList() *core.Command {
	return &core.Command{
		Short:      `List domains`,
		Long:       `Retrieve the list of domains you own.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIListDomainsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of the returned domains.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"domain_asc",
					"domain_desc",
				},
			},
			{
				Name:       "registrar",
				Short:      `Filter domains by registrar.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "status",
				Short:      `Filter domains by status.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"status_unknown",
					"active",
					"creating",
					"create_error",
					"renewing",
					"renew_error",
					"xfering",
					"xfer_error",
					"expired",
					"expiring",
					"updating",
					"checking",
					"locked",
					"deleting",
				},
			},
			{
				Name:       "project-id",
				Short:      `Filter domains by project ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "is-external",
				Short:      `Filter domains by whether they are external (not managed by Scaleway as registrar).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "domain",
				Short:      `Filter domains by domain name.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "organization-id",
				Short:      `Filter domains by organization ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIListDomainsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListDomains(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Domains, nil
		},
	}
}

func domainDomainListRenewable() *core.Command {
	return &core.Command{
		Short:      `List domains that can be renewed`,
		Long:       `Retrieve the list of domains you own that can be renewed. You can also see the maximum renewal duration in years for your domains that are renewable.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "list-renewable",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIListRenewableDomainsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "order-by",
				Short:      `Sort order of the returned renewable domains.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"domain_asc",
					"domain_desc",
				},
			},
			{
				Name:       "project-id",
				Short:      `Filter renewable domains by project ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "organization-id",
				Short:      `Filter renewable domains by organization ID.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIListRenewableDomainsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListRenewableDomains(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Domains, nil
		},
	}
}

func domainDomainGet() *core.Command {
	return &core.Command{
		Short:      `Get domain`,
		Long:       `Retrieve a specific domain and display the domain's information.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "get",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIGetDomainRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to retrieve.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIGetDomainRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.GetDomain(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainUpdate() *core.Command {
	return &core.Command{
		Short: `Update a domain's contacts`,
		Long: `Update contacts for a specific domain or create a new contact.<br/>
If you add the same contact for multiple roles (owner, administrative, technical), only one ID will be created and used for all of the roles.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIUpdateDomainRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to update.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact-id",
				Short:      `ID of the existing contact to use as the domain's technical contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "technical-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "technical-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "technical-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "technical-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "technical-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "technical-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact-id",
				Short:      `Deprecated. ID of the existing contact to use as the domain's owner.`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "owner-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "owner-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "owner-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "owner-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "owner-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "owner-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact-id",
				Short:      `ID of the existing contact to use as the domain's administrative contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.legal-form",
				Short:      `Legal form of the contact (individual, corporate, association, other).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"individual",
					"corporate",
					"association",
					"other",
				},
			},
			{
				Name:       "administrative-contact.firstname",
				Short:      `First name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lastname",
				Short:      `Last name of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-name",
				Short:      `Company name of the contact (required for corporate legal forms).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email",
				Short:      `Email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.email-alt",
				Short:      `Alternative email address of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.phone-number",
				Short:      `Phone number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.fax-number",
				Short:      `Fax number of the contact, normalized to +CC.NationalNumber format.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-1",
				Short:      `First line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.address-line-2",
				Short:      `Second line of the contact's address.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.zip",
				Short:      `Postal code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.city",
				Short:      `City of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.country",
				Short:      `Country code of the contact (ISO 3166-1 alpha-2 format).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.vat-identification-code",
				Short:      `VAT identification code of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.company-identification-code",
				Short:      `Company identification code of the contact (SIRET/SIREN for French contacts, any format for others).`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.lang",
				Short:      `Preferred language of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"unknown_language_code",
					"en_US",
					"fr_FR",
					"de_DE",
				},
			},
			{
				Name:       "administrative-contact.resale",
				Short:      `Indicates whether the contact's information can be resold.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.mode",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"mode_unknown",
					"individual",
					"company_identification_code",
					"duns",
					"local",
					"association",
					"trademark",
					"code_auth_afnic",
				},
			},
			{
				Name:       "administrative-contact.extension-fr.individual-info.whois-opt-in",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.duns-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.duns-info.local-id",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.association-info.publication-jo-page",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.trademark-info.trademark-inpi",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-fr.code-auth-afnic-info.code-auth-afnic",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-eu.european-citizenship",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.whois-opt-in",
				Short:      `Indicates whether the contact's information is published in the WHOIS database.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.state",
				Short:      `State or region of the contact.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form",
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"legal_form_unknown",
					"other",
					"non_dutch_eu_company",
					"non_dutch_legal_form_enterprise_subsidiary",
					"limited_company",
					"limited_company_in_formation",
					"cooperative",
					"limited_partnership",
					"sole_company",
					"european_economic_interest_group",
					"religious_entity",
					"partnership",
					"public_company",
					"mutual_benefit_company",
					"residential",
					"shipping_company",
					"foundation",
					"association",
					"trading_partnership",
					"natural_person",
				},
			},
			{
				Name:       "administrative-contact.extension-nl.legal-form-registration-number",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.european-citizenship",
				Short:      `This option is useless anymore`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.tax-code",
				Short:      `Tax_code is renamed to pin`,
				Required:   false,
				Deprecated: true,
				Positional: false,
			},
			{
				Name:       "administrative-contact.extension-it.pin",
				Short:      `Domain name registrant's Taxcode (mandatory / only optional when the trustee is used)`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.question",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "administrative-contact.questions.{index}.answer",
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIUpdateDomainRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.UpdateDomain(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainLockTransfer() *core.Command {
	return &core.Command{
		Short:      `Lock the transfer of a domain`,
		Long:       `Lock the transfer of a domain. This means that the domain cannot be transferred and the authorization code cannot be requested to your current registrar.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "lock-transfer",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPILockDomainTransferRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to lock for transfer.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPILockDomainTransferRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.LockDomainTransfer(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainUnlockTransfer() *core.Command {
	return &core.Command{
		Short:      `Unlock the transfer of a domain`,
		Long:       `Unlock the transfer of a domain. This means that the domain can be transferred and the authorization code can be requested to your current registrar.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "unlock-transfer",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIUnlockDomainTransferRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to unlock for transfer.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIUnlockDomainTransferRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.UnlockDomainTransfer(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainEnableAutoRenew() *core.Command {
	return &core.Command{
		Short:      `Enable auto renew`,
		Long:       `Enable the ` + "`" + `auto renew` + "`" + ` feature for a domain. This means the domain will be automatically renewed before its expiry date.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "enable-auto-renew",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIEnableDomainAutoRenewRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to enable auto renew for.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIEnableDomainAutoRenewRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.EnableDomainAutoRenew(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainDisableAutoRenew() *core.Command {
	return &core.Command{
		Short:      `Disable auto renew`,
		Long:       `Disable the ` + "`" + `auto renew` + "`" + ` feature for a domain. This means the domain will not be renewed before its expiry date.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "disable-auto-renew",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIDisableDomainAutoRenewRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to disable auto renew for.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIDisableDomainAutoRenewRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.DisableDomainAutoRenew(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainGetAuthCode() *core.Command {
	return &core.Command{
		Short: `Get a domain's authorization code`,
		Long: `Retrieve the authorization code to transfer an unlocked domain. The output returns an error if the domain is locked.
Some TLDs may have a different procedure to retrieve the authorization code. In that case, the information displays in the message field.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "get-auth-code",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIGetDomainAuthCodeRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to retrieve the authorization code for.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIGetDomainAuthCodeRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.GetDomainAuthCode(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainEnableDnssec() *core.Command {
	return &core.Command{
		Short:      `Update domain DNSSEC`,
		Long:       `If your domain uses another registrar and has the default Scaleway NS, you have to **update the DS record at your registrar**.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "enable-dnssec",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIEnableDomainDNSSECRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to enable DNSSEC for.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "ds-record.key-id",
				Short:      `The key tag of the DS record.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "ds-record.algorithm",
				Short:      `The cryptographic algorithm of the DNSKEY used for the DS record.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"rsamd5",
					"dh",
					"dsa",
					"rsasha1",
					"dsa_nsec3_sha1",
					"rsasha1_nsec3_sha1",
					"rsasha256",
					"rsasha512",
					"ecc_gost",
					"ecdsap256sha256",
					"ecdsap384sha384",
					"ed25519",
					"ed448",
				},
			},
			{
				Name:       "ds-record.digest.type",
				Short:      `The digest type of the DS record.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"sha_1",
					"sha_256",
					"gost_r_34_11_94",
					"sha_384",
				},
			},
			{
				Name:       "ds-record.digest.digest",
				Short:      `The digest string of the DS record.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "ds-record.digest.public-key.key",
				Short:      `The public key string.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "ds-record.public-key.key",
				Short:      `The public key string.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIEnableDomainDNSSECRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.EnableDomainDNSSEC(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainDisableDnssec() *core.Command {
	return &core.Command{
		Short:      `Disable a domain's DNSSEC`,
		Long:       `Disable DNSSEC for a domain.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "disable-dnssec",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIDisableDomainDNSSECRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to disable DNSSEC for.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIDisableDomainDNSSECRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.DisableDomainDNSSEC(request, scw.WithContext(ctx))
		},
	}
}

func domainDomainSearch() *core.Command {
	return &core.Command{
		Short: `Search available domains`,
		Long: `Search a domain or a maximum of 10 domains that are available.

If the TLD list is empty or not set, the search returns the results from the most popular TLDs.`,
		Namespace:  "domain",
		Resource:   "domain",
		Verb:       "search",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPISearchAvailableDomainsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domains.{index}",
				Short:      `A list of domain to search, TLD is optional`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "tlds.{index}",
				Short:      `Array of tlds to search on`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "strict-search",
				Short:      `Search exact match`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "include-exact-match",
				Short:      `If an exact match is found, include it in response as a separate element`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPISearchAvailableDomainsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.SearchAvailableDomains(request, scw.WithContext(ctx))
		},
	}
}

func domainTldList() *core.Command {
	return &core.Command{
		Short:      `List TLD offers`,
		Long:       `Retrieve the list of TLDs and offers associated with them.`,
		Namespace:  "domain",
		Resource:   "tld",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIListTldsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "tlds.{index}",
				Short:      `Array of TLDs to return`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "order-by",
				Short:      `Sort order of the returned TLDs`,
				Required:   false,
				Deprecated: false,
				Positional: false,
				EnumValues: []string{
					"name_asc",
					"name_desc",
				},
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIListTldsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListTlds(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Tlds, nil
		},
	}
}

func domainHostCreate() *core.Command {
	return &core.Command{
		Short:      `Create a hostname for a domain`,
		Long:       `Create a hostname for a domain with glue IPs.`,
		Namespace:  "domain",
		Resource:   "host",
		Verb:       "create",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPICreateDomainHostRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to create the hostname for.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "name",
				Short:      `The hostname to create.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "ips.{index}",
				Short:      `List of glue IP addresses associated with the hostname.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPICreateDomainHostRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.CreateDomainHost(request, scw.WithContext(ctx))
		},
	}
}

func domainHostList() *core.Command {
	return &core.Command{
		Short:      `List a domain's hostnames`,
		Long:       `List a domain's hostnames using their glue IPs.`,
		Namespace:  "domain",
		Resource:   "host",
		Verb:       "list",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIListDomainHostsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name to list hostnames for.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIListDomainHostsRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)
			opts := []scw.RequestOption{scw.WithAllPages(), scw.WithContext(ctx)}
			resp, err := api.ListDomainHosts(request, opts...)
			if err != nil {
				return nil, err
			}

			return resp.Hosts, nil
		},
	}
}

func domainHostUpdate() *core.Command {
	return &core.Command{
		Short:      `Update a domain's hostname`,
		Long:       `Update a domain's hostname with glue IPs.`,
		Namespace:  "domain",
		Resource:   "host",
		Verb:       "update",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIUpdateDomainHostRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name of the hostname to update.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "name",
				Short:      `The hostname to update.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "ips.{index}",
				Short:      `New list of glue IP addresses associated with the hostname. Optional.`,
				Required:   false,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIUpdateDomainHostRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.UpdateDomainHost(request, scw.WithContext(ctx))
		},
	}
}

func domainHostDelete() *core.Command {
	return &core.Command{
		Short:      `Delete a domain's hostname`,
		Long:       `Delete a domain's hostname.`,
		Namespace:  "domain",
		Resource:   "host",
		Verb:       "delete",
		Deprecated: false,
		ArgsType:   reflect.TypeFor[domain.RegistrarAPIDeleteDomainHostRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "domain",
				Short:      `The domain name of the hostname to delete.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
			{
				Name:       "name",
				Short:      `The hostname to delete.`,
				Required:   true,
				Deprecated: false,
				Positional: false,
			},
		},
		Run: func(ctx context.Context, args any) (i any, e error) {
			request := args.(*domain.RegistrarAPIDeleteDomainHostRequest)

			client := core.ExtractClient(ctx)
			api := domain.NewRegistrarAPI(client)

			return api.DeleteDomainHost(request, scw.WithContext(ctx))
		},
	}
}
