package flexibleip

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	flexibleip "github.com/scaleway/scaleway-sdk-go/api/flexibleip/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("fip").Groups = []string{"baremetal"}

	cmds.MustFind("fip", "ip", "create").Override(createIPBuilder)

	human.RegisterEnumFormat(human.EnumFormats[flexibleip.FlexibleIPStatus]{
		flexibleip.FlexibleIPStatusAttached:  {Color: human.ValidColor},
		flexibleip.FlexibleIPStatusDetaching: {Color: human.TransitionColor},
		flexibleip.FlexibleIPStatusError:     {Color: human.InvalidColor},
		flexibleip.FlexibleIPStatusLocked:    {Color: human.InvalidColor},
		flexibleip.FlexibleIPStatusReady:     {Color: human.ValidColor},
		flexibleip.FlexibleIPStatusUnknown:   {Color: human.UnknownColor},
		flexibleip.FlexibleIPStatusUpdating:  {Color: human.TransitionColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[flexibleip.MACAddressStatus]{
		flexibleip.MACAddressStatusUnknown:  {Color: human.UnknownColor},
		flexibleip.MACAddressStatusReady:    {Color: human.ReadyColor},
		flexibleip.MACAddressStatusUpdating: {Color: human.TransitionColor},
		flexibleip.MACAddressStatusUsed:     {Color: human.ValidColor},
		flexibleip.MACAddressStatusError:    {Color: human.InvalidColor},
		flexibleip.MACAddressStatusDeleting: {Color: human.TransitionColor},
	})

	return cmds
}
