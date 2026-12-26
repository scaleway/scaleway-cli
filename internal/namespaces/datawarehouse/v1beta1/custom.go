package datawarehouse

import (
	"github.com/scaleway/scaleway-cli/v2/core"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("datawarehouse").Groups = []string{"database"}
	cmds.MustFind("datawarehouse", "deployment", "create").Override(deploymentCreateBuilder)
	cmds.MustFind("datawarehouse", "deployment", "update").Override(deploymentUpdateBuilder)
	cmds.MustFind("datawarehouse", "deployment", "delete").Override(deploymentDeleteBuilder)
	cmds.MustFind("datawarehouse", "user", "create").Override(userCreateBuilder)
	cmds.MustFind("datawarehouse", "user", "update").Override(userUpdateBuilder)

	cmds.Merge(core.NewCommands(deploymentCockpitCommand(), deploymentWaitCommand()))

	return cmds
}
