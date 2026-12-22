package account

import (
	"context"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"sync"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	applesilicon "github.com/scaleway/scaleway-cli/v2/internal/namespaces/applesilicon/v1alpha1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/baremetal/v1"
	block "github.com/scaleway/scaleway-cli/v2/internal/namespaces/block/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/cockpit/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/container/v1"
	file "github.com/scaleway/scaleway-cli/v2/internal/namespaces/file/v1alpha1"
	flexibleip "github.com/scaleway/scaleway-cli/v2/internal/namespaces/flexibleip/v1alpha1"
	function "github.com/scaleway/scaleway-cli/v2/internal/namespaces/function/v1beta1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/inference/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/ipam/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/k8s/v1"
	key_manager "github.com/scaleway/scaleway-cli/v2/internal/namespaces/key_manager/v1alpha1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/lb/v1"
	mongodb "github.com/scaleway/scaleway-cli/v2/internal/namespaces/mongodb/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/object/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/rdb/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/redis/v1"
	registry "github.com/scaleway/scaleway-cli/v2/internal/namespaces/registry/v1"
	s2s_vpn "github.com/scaleway/scaleway-cli/v2/internal/namespaces/s2s_vpn/v1alpha1"
	searchdb "github.com/scaleway/scaleway-cli/v2/internal/namespaces/searchdb/v1alpha1"
	secret "github.com/scaleway/scaleway-cli/v2/internal/namespaces/secret/v1beta1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/vpc/v2"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/vpcgw/v2"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/webhosting/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type ListRequest struct {
	ProjectID *string  `arg:"project-id" json:"project_id"`
	Zones     []string `arg:"zones"      json:"zones"`
	Products  []string `arg:"products"   json:"products"`
}

var registerOnce sync.Once

// registerProducts registers the fetcher and deleter of every product covered by
// list-resources and prune.
func registerProducts() {
	registerOnce.Do(func() {
		zone := func(d fetch.Deleter[scw.Zone]) {
			fetch.RegisterDeleter(func() fetch.Deleter[scw.Zone] { return d })
		}
		region := func(d fetch.Deleter[scw.Region]) {
			fetch.RegisterDeleter(func() fetch.Deleter[scw.Region] { return d })
		}

		zone(&applesilicon.DeleteServers{})
		zone(&baremetal.DeleteServers{})
		zone(&block.DeleteSnapshots{})
		zone(&block.DeleteVolumes{})
		zone(&flexibleip.DeleteFlexibleIPs{})
		zone(&instance.DeleteIPs{})
		zone(&instance.DeleteSecurityGroups{})
		zone(&instance.DeleteServers{})
		zone(&instance.DeleteSnapshots{})
		zone(&instance.DeleteVolumes{})
		zone(&redis.DeleteClusters{})
		zone(&vpcgw.DeleteGateways{})
		zone(&vpcgw.DeleteIPs{})
		region(&cockpit.DeleteDataSources{})
		region(&cockpit.DeleteTokens{})
		region(&container.DeleteNamespaces{})
		region(&file.DeleteFileSystems{})
		region(&function.DeleteNamespaces{})
		region(&inference.DeleteDeployments{})
		region(&ipam.DeleteIPs{})
		region(&k8s.DeleteClusters{})
		region(&key_manager.DeleteKeys{})
		region(&lb.DeleteLoadBalancers{})
		region(&mongodb.DeleteInstances{})
		region(&mongodb.DeleteSnapshots{})
		region(&object.DeleteBuckets{})
		region(&rdb.DeleteBackups{})
		region(&rdb.DeleteInstances{})
		region(&rdb.DeleteSnapshots{})
		region(&registry.DeleteNamespaces{})
		region(&s2s_vpn.DeleteVpnGateways{})
		region(&searchdb.DeleteDeployments{})
		region(&secret.DeleteSecrets{})
		region(&vpc.DeletePrivateNetworks{})
		region(&vpc.DeleteVPCs{})
		region(&webhosting.DeleteHostings{})
	})
}

// resourceFilterArgSpecs returns the project-id, zones and products arguments
// shared by list-resources and prune.
func resourceFilterArgSpecs(projectIDShort string) core.ArgSpecs {
	registerProducts()

	return core.ArgSpecs{
		{
			Name:         "project-id",
			Short:        projectIDShort,
			Positional:   true,
			ValidateFunc: core.ValidateProjectID(),
			Default: func(ctx context.Context) (value string, doc string) {
				client := core.ExtractClient(ctx)
				projectID, _ := client.GetDefaultProjectID()

				return projectID, projectID
			},
		},
		{
			Name:  "zones.{index}",
			Short: `Filter by zones (comma-separated, e.g. fr-par-1,nl-ams-1). If empty, all zones are queried`,
		},
		{
			Name: "products.{index}",
			Short: "Filter by products (comma-separated, e.g. " + strings.Join(
				fetch.AllProductKeys(),
				",",
			) + "). If empty, all products are queried",
			EnumValues: fetch.AllProductKeys(),
		},
	}
}

func listResources() *core.Command {
	return &core.Command{
		Short:     `List all resources across all zones`,
		Long:      `List all resources across all zones and products. Results are grouped by locality and product. Errors are aggregated and not fail-fast.`,
		Namespace: "account",
		Resource:  "project",
		Verb:      "list-resources",
		ArgsType:  reflect.TypeFor[ListRequest](),
		ArgSpecs: resourceFilterArgSpecs(
			`Filter by project ID. If none is passed the default project ID will be used`,
		),
		Run: runListResources,
		View: &core.View{
			Fields: []*core.ViewField{
				{
					FieldName: "Locality",
				},
				{
					FieldName: "Product",
				},
				{
					FieldName: "Resource",
				},
				{
					FieldName: "ID",
				},
				{
					FieldName: "Name",
				},
			},
		},
	}
}

func runListResources(ctx context.Context, argsI any) (any, error) {
	request := argsI.(*ListRequest)

	zones := ResolveZones(request.Zones)
	if len(zones) == 0 {
		return []fetch.ResourceResult{}, nil
	}

	products := ResolveProducts(request.Products)
	if len(products) == 0 {
		return []fetch.ResourceResult{}, nil
	}

	return FetchAllResources(ctx, zones, products, *request.ProjectID), nil
}

// FetchAllResources lists all resources of a Project across the given zones and
// products. Errors are aggregated and logged as warnings, not fail-fast.
func FetchAllResources(
	ctx context.Context,
	zones []scw.Zone,
	products []string,
	projectID string,
) []fetch.ResourceResult {
	var allResults []fetch.ResourceResult
	var resultsMu sync.Mutex

	var fetchErrors []string
	var errorsMu sync.Mutex

	var wg sync.WaitGroup

	// Bound concurrency to be gentle on API rate limits
	sem := make(chan struct{}, 50)

	queried := make(map[string]bool)
	var mu sync.Mutex

	for _, zone := range zones {
		for _, product := range products {
			wg.Add(1)
			go func(zone scw.Zone, product string) {
				defer wg.Done()
				sem <- struct{}{}
				defer func() { <-sem }()

				fetcher, ok := fetch.GetFetcher(product)
				if !ok {
					return
				}

				queryKey := BuildQueryKey(fetcher, zone, product)

				mu.Lock()
				if queried[queryKey] {
					mu.Unlock()

					return
				}
				queried[queryKey] = true
				mu.Unlock()

				resources, err := fetcher.FetchAny(ctx, zone, projectID)
				if err != nil {
					errorsMu.Lock()
					fetchErrors = append(fetchErrors,
						fmt.Sprintf("error fetching %s in %s: %v", product, zone, err))
					errorsMu.Unlock()

					return
				}

				if len(resources) == 0 {
					return
				}

				productName := fetcher.Namespace()
				resourceName := fetcher.Resource()
				for i := range resources {
					resources[i].Product = productName
					resources[i].Resource = resourceName
				}

				resultsMu.Lock()
				defer resultsMu.Unlock()

				allResults = append(allResults, resources...)
			}(zone, product)
		}
	}

	wg.Wait()

	for _, e := range fetchErrors {
		core.ExtractLogger(ctx).Warningf("%s\n", e)
	}

	SortResults(allResults)

	return allResults
}

// SortResults sorts results by locality, product, resource and ID.
func SortResults(results []fetch.ResourceResult) {
	sort.Slice(results, func(i, j int) bool {
		if results[i].Locality != results[j].Locality {
			return results[i].Locality < results[j].Locality
		}
		if results[i].Product != results[j].Product {
			return results[i].Product < results[j].Product
		}
		if results[i].Resource != results[j].Resource {
			return results[i].Resource < results[j].Resource
		}

		return results[i].ID < results[j].ID
	})
}

// BuildQueryKey builds a deduplication key: "product:zone" for zone fetchers,
// "product:region" for region fetchers.
func BuildQueryKey(fetcher fetch.FetcherAny, zone scw.Zone, product string) string {
	switch fetcher.LocalityType() {
	case fetch.LocalityTypeRegion:
		region, err := zone.Region()
		if err != nil {
			return product + ":" + zone.String()
		}

		return product + ":" + region.String()
	default:
		return product + ":" + zone.String()
	}
}

func ResolveZones(requested []string) []scw.Zone {
	if len(requested) > 0 {
		zones := make([]scw.Zone, 0, len(requested))
		for _, z := range requested {
			zones = append(zones, scw.Zone(z))
		}

		return zones
	}

	return scw.AllZones
}

func ResolveProducts(requested []string) []string {
	registerProducts()

	if len(requested) > 0 {
		return requested
	}

	return fetch.AllProductKeys()
}
