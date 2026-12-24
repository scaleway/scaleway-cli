package vpcgw

import (
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/vpcgw/v2"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()
	for _, cmd := range cmds.GetAll() {
		if cmd.Verb != "" {
			cmd.Aliases = append(cmd.Aliases, cmd.Verb+"-v2")
		}
	}

	cmds.MustFind("vpc-gw").Groups = []string{"network"}

	human.RegisterEnumFormat(human.EnumFormats[vpcgw.GatewayNetworkStatus]{
		vpcgw.GatewayNetworkStatusAttaching:     {Color: human.TransitionColor},
		vpcgw.GatewayNetworkStatusConfiguring:   {Color: human.TransitionColor},
		vpcgw.GatewayNetworkStatusCreated:       {Color: human.ValidColor},
		vpcgw.GatewayNetworkStatusDetaching:     {Color: human.TransitionColor},
		vpcgw.GatewayNetworkStatusReady:         {Color: human.ValidColor},
		vpcgw.GatewayNetworkStatusUnknownStatus: {Color: human.UnknownColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[vpcgw.GatewayStatus]{
		vpcgw.GatewayStatusUnknownStatus: {Color: human.UnknownColor},
		vpcgw.GatewayStatusAllocating:    {Color: human.TransitionColor},
		vpcgw.GatewayStatusConfiguring:   {Color: human.TransitionColor},
		vpcgw.GatewayStatusDeleting:      {Color: human.TransitionColor},
		vpcgw.GatewayStatusFailed:        {Color: human.InvalidColor},
		vpcgw.GatewayStatusRunning:       {Color: human.ValidColor},
		vpcgw.GatewayStatusStopped:       {Color: human.InvalidColor},
		vpcgw.GatewayStatusLocked:        {Color: human.InvalidColor},
		vpcgw.GatewayStatusStopping:      {Color: human.TransitionColor},
	})

	human.RegisterLayout(reflect.TypeFor[vpcgw.Gateway](), human.Layout{
		Sections: []human.Section{
			{Path: "IPv4", Title: "IPv4"},
			{Path: "GatewayNetworks", Title: "GatewayNetworks"},
		},
	})

	cmds.MustFind("vpc-gw", "gateway-type", "list").Override(vpcgwGatewayTypeListBuilder)
	cmds.MustFind("vpc-gw", "gateway", "create").Override(gatewayCreateBuilder)
	cmds.MustFind("vpc-gw", "gateway-network", "create").Override(gatewayNetworkCreateBuilder)
	cmds.MustFind("vpc-gw", "gateway-network", "delete").Override(gatewayNetworkDeleteBuilder)

	cmds.Merge(core.NewCommands(
		vpcgwPATRulesEditCommand(),
	))

	return cmds
}
