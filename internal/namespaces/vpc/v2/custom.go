package vpc

import (
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/vpc/v2"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("vpc").Groups = []string{"network"}

	cmds.Remove("vpc", "post")
	cmds.MustFind("vpc", "private-network", "get").Override(privateNetworkGetBuilder)
	cmds.MustFind("vpc", "private-network", "delete").Override(privateNetworkDeleteBuilder)

	cmds.Merge(core.NewCommands(
		vpcACLEditCommand(),
		privateNetworkCockpitCommand(),
	))

	human.RegisterLayout(reflect.TypeFor[vpc.PrivateNetwork](), human.Layout{
		Sections: []human.Section{
			{Path: "Subnets", Omittable: true},
		},
	})

	return cmds
}
