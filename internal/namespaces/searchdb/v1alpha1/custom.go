package searchdb

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	searchdb "github.com/scaleway/scaleway-sdk-go/api/searchdb/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("searchdb").Groups = []string{"database"}
	human.RegisterEnumFormat(human.EnumFormats[searchdb.DeploymentStatus]{
		searchdb.DeploymentStatusUnknownStatus: {Color: human.UnknownColor, Value: "unknown"},
		searchdb.DeploymentStatusReady:         {Color: human.ValidColor, Value: "ready"},
		searchdb.DeploymentStatusCreating:      {Color: human.TransitionColor, Value: "creating"},
		searchdb.DeploymentStatusInitializing:  {Color: human.TransitionColor, Value: "initializing"},
		searchdb.DeploymentStatusUpgrading:     {Color: human.TransitionColor, Value: "upgrading"},
		searchdb.DeploymentStatusDeleting:      {Color: human.TransitionColor, Value: "deleting"},
		searchdb.DeploymentStatusError:         {Color: human.InvalidColor, Value: "error"},
		searchdb.DeploymentStatusLocked:        {Color: human.InvalidColor, Value: "locked"},
		searchdb.DeploymentStatusLocking:       {Color: human.TransitionColor, Value: "locking"},
		searchdb.DeploymentStatusUnlocking:     {Color: human.TransitionColor, Value: "unlocking"},
	})

	human.RegisterEnumFormat(human.EnumFormats[searchdb.NodeTypeStockStatus]{
		searchdb.NodeTypeStockStatusUnknownStock: {Color: human.UnknownColor, Value: "unknown"},
		searchdb.NodeTypeStockStatusLowStock:     {Color: human.LowColor, Value: "low_stock"},
		searchdb.NodeTypeStockStatusOutOfStock:   {Color: human.InvalidColor, Value: "out_of_stock"},
		searchdb.NodeTypeStockStatusAvailable:    {Color: human.ValidColor, Value: "available"},
	})

	cmds.MustFind("searchdb", "deployment", "create").Override(deploymentCreateBuilder)
	cmds.MustFind("searchdb", "user", "create").Override(userCreateBuilder)

	return cmds
}
