package interlink

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	interlink "github.com/scaleway/scaleway-sdk-go/api/interlink/v1beta1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("interlink").Groups = []string{"network"}

	human.RegisterEnumFormat(human.EnumFormats[interlink.BgpStatus]{
		interlink.BgpStatusDown: {Color: human.InvalidColor},
		interlink.BgpStatusUp:   {Color: human.ValidColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[interlink.LinkStatus]{
		interlink.LinkStatusActive:              {Color: human.ValidColor},
		interlink.LinkStatusAllDown:             {Color: human.InvalidColor},
		interlink.LinkStatusConfiguring:         {Color: human.TransitionColor},
		interlink.LinkStatusDeleted:             {Color: human.InvalidColor},
		interlink.LinkStatusDeprovisioning:      {Color: human.TransitionColor},
		interlink.LinkStatusExpired:             {Color: human.InvalidColor},
		interlink.LinkStatusFailed:              {Color: human.InvalidColor},
		interlink.LinkStatusLimitedConnectivity: {Color: human.LowColor},
		interlink.LinkStatusLocked:              {Color: human.InvalidColor},
		interlink.LinkStatusProvisioning:        {Color: human.TransitionColor},
		interlink.LinkStatusRefused:             {Color: human.InvalidColor},
		interlink.LinkStatusRequested:           {Color: human.TransitionColor},
	})

	return cmds
}
