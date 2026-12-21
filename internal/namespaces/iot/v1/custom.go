package iot

import (
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/iot/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("iot").Groups = []string{"integration"}

	human.RegisterEnumFormat(human.EnumFormats[iot.DeviceMessageFiltersRulePolicy]{
		iot.DeviceMessageFiltersRulePolicyAccept: {
			Color: human.ValidColor,
			Value: "accept",
		},
		iot.DeviceMessageFiltersRulePolicyReject: {
			Color: human.InvalidColor,
			Value: "reject",
		},
	})
	human.RegisterEnumFormat(human.EnumFormats[iot.DeviceStatus]{
		iot.DeviceStatusEnabled:  {Color: human.ValidColor, Value: "enabled"},
		iot.DeviceStatusDisabled: {Color: human.InvalidColor, Value: "disabled"},
		iot.DeviceStatusError:    {Color: human.InvalidColor, Value: "error"},
	})
	human.RegisterEnumFormat(human.EnumFormats[iot.HubStatus]{
		iot.HubStatusDisabled:  {Color: human.InvalidColor, Value: "disabled"},
		iot.HubStatusDisabling: {Color: human.TransitionColor, Value: "disabling"},
		iot.HubStatusEnabling:  {Color: human.TransitionColor, Value: "enabling"},
		iot.HubStatusError:     {Color: human.InvalidColor, Value: "error"},
		iot.HubStatusReady:     {Color: human.ValidColor, Value: "ready"},
	})

	human.RegisterLayout(reflect.TypeFor[*iot.CreateDeviceResponse](), human.Layout{
		Sections: []human.Section{
			{
				Path:   "Device",
				Main:   true,
				Footer: "WARNING: The keys below are displayed only once. Make sure to store them securely",
			},
			{Path: "Certificate.Crt", Title: "Certificate"},
			{Path: "Certificate.Key", Title: "Private Key"},
		},
	})
	human.RegisterLayout(reflect.TypeFor[*iot.CreateNetworkResponse](), human.Layout{
		Sections: []human.Section{
			{
				Path:   "Network",
				Main:   true,
				Footer: "WARNING: The secret below is displayed only once, we do not keep it. Make sure to store it securely",
			},
			{Path: "Secret"},
		},
	})

	cmds.MustFind("iot", "hub", "create").Override(hubCreateBuilder)

	return cmds
}
