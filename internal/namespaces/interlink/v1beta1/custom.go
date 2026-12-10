package interlink

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	interlink "github.com/scaleway/scaleway-sdk-go/api/interlink/v1beta1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("interlink").Groups = []string{"network"}

	human.RegisterEnumFormat(human.EnumFormats[interlink.BgpStatus]{
		interlink.BgpStatusDown: {Color: color.FgRed},
		interlink.BgpStatusUp:   {Color: color.FgGreen},
	})

	human.RegisterEnumFormat(human.EnumFormats[interlink.LinkStatus]{
		interlink.LinkStatusActive:              {Color: color.FgGreen},
		interlink.LinkStatusAllDown:             {Color: color.FgRed},
		interlink.LinkStatusConfiguring:         {Color: color.FgBlue},
		interlink.LinkStatusDeleted:             {Color: color.FgRed},
		interlink.LinkStatusDeprovisioning:      {Color: color.FgBlue},
		interlink.LinkStatusExpired:             {Color: color.FgRed},
		interlink.LinkStatusFailed:              {Color: color.FgRed},
		interlink.LinkStatusLimitedConnectivity: {Color: color.FgYellow},
		interlink.LinkStatusLocked:              {Color: color.FgRed},
		interlink.LinkStatusProvisioning:        {Color: color.FgBlue},
		interlink.LinkStatusRefused:             {Color: color.FgRed},
		interlink.LinkStatusRequested:           {Color: color.FgBlue},
	})

	return cmds
}
