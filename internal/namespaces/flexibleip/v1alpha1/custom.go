package flexibleip

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	flexibleip "github.com/scaleway/scaleway-sdk-go/api/flexibleip/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("fip").Groups = []string{"baremetal"}

	cmds.MustFind("fip", "ip", "create").Override(createIPBuilder)

	human.RegisterEnumFormat(human.EnumFormats[flexibleip.FlexibleIPStatus]{
		flexibleip.FlexibleIPStatusAttached:  {Color: color.FgGreen},
		flexibleip.FlexibleIPStatusDetaching: {Color: color.FgBlue},
		flexibleip.FlexibleIPStatusError:     {Color: color.FgRed},
		flexibleip.FlexibleIPStatusLocked:    {Color: color.FgRed},
		flexibleip.FlexibleIPStatusReady:     {Color: color.FgGreen},
		flexibleip.FlexibleIPStatusUnknown:   {Color: color.Faint},
		flexibleip.FlexibleIPStatusUpdating:  {Color: color.FgBlue},
	})
	human.RegisterEnumFormat(human.EnumFormats[flexibleip.MACAddressStatus]{
		flexibleip.MACAddressStatusUnknown:  {Color: color.Faint},
		flexibleip.MACAddressStatusReady:    {Color: color.FgCyan},
		flexibleip.MACAddressStatusUpdating: {Color: color.FgBlue},
		flexibleip.MACAddressStatusUsed:     {Color: color.FgGreen},
		flexibleip.MACAddressStatusError:    {Color: color.FgRed},
		flexibleip.MACAddressStatusDeleting: {Color: color.FgBlue},
	})

	return cmds
}
