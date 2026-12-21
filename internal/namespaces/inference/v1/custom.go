package inference

import (
	"reflect"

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
		inference.DeploymentStatusCreating:  {Color: human.TransitionColor},
		inference.DeploymentStatusDeploying: {Color: human.TransitionColor},
		inference.DeploymentStatusDeleting:  {Color: human.TransitionColor},
		inference.DeploymentStatusError:     {Color: human.InvalidColor},
		inference.DeploymentStatusReady:     {Color: human.ValidColor},
		inference.DeploymentStatusLocked:    {Color: human.InvalidColor},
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
