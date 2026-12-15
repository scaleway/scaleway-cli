package searchdb

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	searchdb "github.com/scaleway/scaleway-sdk-go/api/searchdb/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("searchdb").Groups = []string{"database"}
	human.RegisterEnumFormat(human.EnumFormats[searchdb.DeploymentStatus]{
		searchdb.DeploymentStatusUnknownStatus: {Color: color.Faint, Value: "unknown"},
		searchdb.DeploymentStatusReady:         {Color: color.FgGreen, Value: "ready"},
		searchdb.DeploymentStatusCreating:      {Color: color.FgBlue, Value: "creating"},
		searchdb.DeploymentStatusInitializing:  {Color: color.FgBlue, Value: "initializing"},
		searchdb.DeploymentStatusUpgrading:     {Color: color.FgBlue, Value: "upgrading"},
		searchdb.DeploymentStatusDeleting:      {Color: color.FgBlue, Value: "deleting"},
		searchdb.DeploymentStatusError:         {Color: color.FgRed, Value: "error"},
		searchdb.DeploymentStatusLocked:        {Color: color.FgRed, Value: "locked"},
		searchdb.DeploymentStatusLocking:       {Color: color.FgBlue, Value: "locking"},
		searchdb.DeploymentStatusUnlocking:     {Color: color.FgBlue, Value: "unlocking"},
	})

	human.RegisterEnumFormat(human.EnumFormats[searchdb.NodeTypeStockStatus]{
		searchdb.NodeTypeStockStatusUnknownStock: {Color: color.Faint, Value: "unknown"},
		searchdb.NodeTypeStockStatusLowStock:     {Color: color.FgYellow, Value: "low_stock"},
		searchdb.NodeTypeStockStatusOutOfStock:   {Color: color.FgRed, Value: "out_of_stock"},
		searchdb.NodeTypeStockStatusAvailable:    {Color: color.FgGreen, Value: "available"},
	})

	cmds.MustFind("searchdb", "deployment", "create").Override(deploymentCreateBuilder)
	cmds.MustFind("searchdb", "user", "create").Override(userCreateBuilder)

	return cmds
}
