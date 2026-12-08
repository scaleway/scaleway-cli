package baremetal

import (
	"context"
	"fmt"
	"slices"
	"strings"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/baremetal/v1"
	productcatalog "github.com/scaleway/scaleway-sdk-go/api/product_catalog/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// Bandwidth in bits per second.
type Bandwidth scw.Size

func (b Bandwidth) String() string {
	v, _ := human.Format(scw.Size(b))

	return v + "/s"
}

type OfferView struct {
	*baremetal.Offer
	KgCo2Equivalent    *float32  `json:"kg_co2_equivalent"`
	M3WaterUsage       *float32  `json:"m3_water_usage"`
	CloudInitSupported bool      `json:"cloud_init_supported"`
	MaxBandwidth       Bandwidth `json:"max_bandwidth"`
	PrivateBandwidth   Bandwidth `json:"private_bandwidth"`
	Bandwidth          Bandwidth `json:"bandwidth"`
}

func serverOfferGetBuilder(c *core.Command) *core.Command {
	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		raw, err := runner(ctx, argsI)
		if err != nil {
			return raw, err
		}

		offer, ok := raw.(*baremetal.Offer)
		if !ok {
			return nil, fmt.Errorf("intercepted an unexpected type %T", raw)
		}

		view := OfferView{
			Offer: offer,
		}
		view.MaxBandwidth = Bandwidth(offer.Bandwidth)
		view.Bandwidth = Bandwidth(offer.Bandwidth)
		view.PrivateBandwidth = Bandwidth(offer.PrivateBandwidth)

		return view, nil
	}

	return c
}

func serverOfferListBuilder(c *core.Command) *core.Command {
	c.View = &core.View{
		Fields: []*core.ViewField{
			{FieldName: "ID"},
			{FieldName: "Name"},
			{FieldName: "Stock"},
			{FieldName: "Disks"},
			{FieldName: "CPUs"},
			{FieldName: "Memories"},
			{FieldName: "Bandwidth"},
			{FieldName: "PrivateBandwidth"},
			{FieldName: "CloudInitSupported"},
		},
	}

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		req := argsI.(*baremetal.ListOffersRequest)

		client := core.ExtractClient(ctx)
		baremetalAPI := baremetal.NewAPI(client)
		offers, err := baremetalAPI.ListOffers(req, scw.WithAllPages())
		if err != nil {
			return nil, err
		}

		productAPI := productcatalog.NewPublicCatalogAPI(client)
		environmentalImpact, err := productAPI.ListPublicCatalogProducts(
			&productcatalog.PublicCatalogAPIListPublicCatalogProductsRequest{
				ProductTypes: []productcatalog.ListPublicCatalogProductsRequestProductType{
					productcatalog.ListPublicCatalogProductsRequestProductTypeElasticMetal,
				},
				Zone: &req.Zone,
			},
			scw.WithAllPages(),
		)
		if err != nil {
			return nil, err
		}

		var unitOfMeasure productcatalog.PublicCatalogProductUnitOfMeasureCountableUnit
		if req.SubscriptionPeriod == "monthly" {
			unitOfMeasure = productcatalog.PublicCatalogProductUnitOfMeasureCountableUnitMonth
			c.View.Fields = append(c.View.Fields, []*core.ViewField{
				{Label: "CO2 (kg/month)", FieldName: "KgCo2Equivalent"},
				{Label: "Water (m³/month)", FieldName: "M3WaterUsage"},
				{FieldName: "PricePerMonth"},
			}...)
		} else {
			unitOfMeasure = productcatalog.PublicCatalogProductUnitOfMeasureCountableUnitHour
			c.View.Fields = append(c.View.Fields, []*core.ViewField{
				{Label: "CO2 (kg/hour)", FieldName: "KgCo2Equivalent"},
				{Label: "Water (m³/hour)", FieldName: "M3WaterUsage"},
				{FieldName: "PricePerHour"},
			}...)
		}

		impactMap := make(map[string]*productcatalog.PublicCatalogProduct)
		for _, impact := range environmentalImpact.Products {
			if impact != nil && impact.UnitOfMeasure.Unit == unitOfMeasure {
				key := strings.TrimSpace(strings.TrimPrefix(impact.Product, "Elastic Metal "))
				impactMap[key] = impact
			}
		}

		var res []OfferView
		for _, offer := range offers.Offers {
			view := OfferView{
				Offer: offer,
			}
			view.CloudInitSupported = slices.Contains(offer.Tags, "cloud-init")
			if impact, ok := impactMap[offer.Name]; ok {
				view.KgCo2Equivalent = impact.EnvironmentalImpactEstimation.KgCo2Equivalent
				view.M3WaterUsage = impact.EnvironmentalImpactEstimation.M3WaterUsage
			}
			view.MaxBandwidth = Bandwidth(offer.Bandwidth)
			view.Bandwidth = Bandwidth(offer.Bandwidth)
			view.PrivateBandwidth = Bandwidth(offer.PrivateBandwidth)

			res = append(res, view)
		}

		return res, nil
	}

	return c
}
