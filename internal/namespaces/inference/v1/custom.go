package inference

import (
	"reflect"

	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/inference/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("inference").Groups = []string{"ai"}

	cmds.MustFind("inference", "deployment", "create").Override(deploymentCreateBuilder)
	cmds.MustFind("inference", "deployment", "delete").Override(deploymentDeleteBuilder)

	cmds.Add(listServerlessModels())

	human.RegisterEnumFormat(human.EnumFormats[inference.DeploymentStatus]{
		inference.DeploymentStatusCreating:  {Color: color.FgBlue},
		inference.DeploymentStatusDeploying: {Color: color.FgBlue},
		inference.DeploymentStatusDeleting:  {Color: color.FgBlue},
		inference.DeploymentStatusError:     {Color: color.FgRed},
		inference.DeploymentStatusReady:     {Color: color.FgGreen},
		inference.DeploymentStatusLocked:    {Color: color.FgRed},
	})

	human.RegisterLayout(reflect.TypeFor[*inference.Deployment](), human.Layout{
		Sections: []human.Section{
			{Path: "Endpoints", Fields: []human.Field{
				{Path: "ID"},
				{Path: "URL"},
				{Path: "DisableAuth"},
			}},
		},
	})

	return cmds
}
