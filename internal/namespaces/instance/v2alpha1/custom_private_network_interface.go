package instance

import (
	"context"
	"fmt"
	"net"
	"reflect"
	"strings"

	"github.com/scaleway/scaleway-cli/v2/core"
	instance "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

func privateNetworkInterfaceCreateBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("private-network-id").Required = true

	return c
}

func privateNetworkInterfaceUpdateBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("private-network-interface-id").Positional = true

	return c
}

func privateNetworkInterfaceDeleteBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("private-network-interface-id").Positional = true

	return c
}

func privateNetworkInterfaceGetBuilder(c *core.Command) *core.Command {
	c.Long += " You can get private network interfaces either by ID or by MAC address. When using the latter, it is recommended to also provide the server-id and/or the private-network-id to narrow search results, depending on the volume of PNIs in the scope."

	type customPrivateNetworkInterfaceGetRequest struct {
		*instance.GetPrivateNetworkInterfaceRequest
		ServerID         *string
		PrivateNetworkID *string
	}

	c.ArgSpecs.GetByName("private-network-interface-id").Short = "The Private Network Interface ID or MAC address"
	c.ArgSpecs.GetByName("private-network-interface-id").Positional = true
	c.ArgSpecs.AddBefore("zone", &core.ArgSpec{
		Name:  "server-id",
		Short: "The ID of the server to filter list results when getting a PNI by MAC address.",
	})
	c.ArgSpecs.AddBefore("zone", &core.ArgSpec{
		Name:  "private-network-id",
		Short: "The ID of the private network to filter list results when getting a PNI by MAC address.",
	})

	c.ArgsType = reflect.TypeFor[customPrivateNetworkInterfaceGetRequest]()

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		args := argsI.(*customPrivateNetworkInterfaceGetRequest)
		request := args.GetPrivateNetworkInterfaceRequest

		if isMacAddress(args.PrivateNetworkInterfaceID) {
			client := core.ExtractClient(ctx)
			api := instance.NewAPI(client)

			listReq := &instance.ListPrivateNetworkInterfacesRequest{
				Zone: args.Zone,
			}

			if args.ServerID != nil {
				listReq.ServerIDs = []string{*args.ServerID}
			}

			if args.PrivateNetworkID != nil {
				listReq.PrivateNetworkIDs = []string{*args.PrivateNetworkID}
			}

			pnis, err := api.ListPrivateNetworkInterfaces(
				listReq,
				scw.WithContext(ctx),
				scw.WithAllPages(),
			)
			if err != nil {
				return nil, err
			}

			found := false
			for _, pni := range pnis.PrivateNetworkInterfaces {
				if strings.EqualFold(pni.MacAddress, args.PrivateNetworkInterfaceID) {
					request.PrivateNetworkInterfaceID = pni.ID
					found = true

					break
				}
			}

			if !found {
				return nil, fmt.Errorf(
					"could not find any PNI with mac address %q",
					args.PrivateNetworkInterfaceID,
				)
			}
		}

		return runner(ctx, request)
	}

	return c
}

func isMacAddress(address string) bool {
	_, err := net.ParseMAC(address)

	return err == nil
}

func privateNetworkInterfaceListBuilder(c *core.Command) *core.Command {
	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		rawResp, err := runner(ctx, argsI)
		if err != nil {
			return rawResp, err
		}

		pniList, ok := rawResp.(*instance.ListPrivateNetworkInterfacesResponse)
		if !ok {
			return "", fmt.Errorf(
				"expected response of type *instance.ListPrivateNetworkInterfacesResponse, got %T",
				rawResp,
			)
		}

		return pniList.PrivateNetworkInterfaces, nil
	}

	c.View = &core.View{
		Fields: []*core.ViewField{
			{
				FieldName: "ID",
			},
			{
				FieldName: "ServerID",
			},
			{
				FieldName: "PrivateNetworkID",
			},
			{
				FieldName: "MacAddress",
			},
			{
				FieldName: "Tags",
			},
			{
				FieldName: "Status",
			},
			{
				FieldName: "IPIDs",
			},
			{
				FieldName: "ProjectID",
			},
			{
				FieldName: "CreatedAt",
			},
			{
				FieldName: "UpdatedAt",
			},
		},
	}

	return c
}
