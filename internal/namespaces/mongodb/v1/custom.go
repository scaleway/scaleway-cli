package mongodb

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/mongodb/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("mongodb").Groups = []string{"database"}

	human.RegisterEnumFormat(human.EnumFormats[mongodb.InstanceStatus]{
		mongodb.InstanceStatusConfiguring: {
			Color: color.FgBlue,
			Value: "configuring",
		},
		mongodb.InstanceStatusDeleting: {
			Color: color.FgBlue,
			Value: "deleting",
		},
		mongodb.InstanceStatusError: {Color: color.FgRed, Value: "error"},
		mongodb.InstanceStatusInitializing: {
			Color: color.FgBlue,
			Value: "initializing",
		},
		mongodb.InstanceStatusLocked: {Color: color.FgRed, Value: "locked"},
		mongodb.InstanceStatusProvisioning: {
			Color: color.FgBlue,
			Value: "provisioning",
		},
		mongodb.InstanceStatusReady: {
			Color: color.FgGreen,
			Value: "ready",
		},
		mongodb.InstanceStatusSnapshotting: {
			Color: color.FgBlue,
			Value: "snapshotting",
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[mongodb.NodeTypeStock]{
		mongodb.NodeTypeStockAvailable: {
			Color: color.FgGreen,
			Value: "available",
		},
		mongodb.NodeTypeStockLowStock: {
			Color: color.FgYellow,
			Value: "low stock",
		},
		mongodb.NodeTypeStockOutOfStock: {
			Color: color.FgRed,
			Value: "out of stock",
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[mongodb.SnapshotStatus]{
		mongodb.SnapshotStatusCreating: {Color: color.FgBlue, Value: "creating"},
		mongodb.SnapshotStatusDeleting: {Color: color.FgBlue, Value: "deleting"},
		mongodb.SnapshotStatusError:    {Color: color.FgRed, Value: "error"},
		mongodb.SnapshotStatusLocked:   {Color: color.FgRed, Value: "locked"},
		mongodb.SnapshotStatusReady:    {Color: color.FgGreen, Value: "ready"},
		mongodb.SnapshotStatusRestoring: {
			Color: color.FgBlue,
			Value: "restoring",
		},
	})

	cmds.MustFind("mongodb", "instance", "create").Override(instanceCreateBuilder)
	cmds.MustFind("mongodb", "user", "create").Override(userCreateBuilder)

	cmds.Merge(core.NewCommands(
		instanceWaitCommand(),
		instanceConnectCommand(),
	))

	cmds.Merge(core.NewCommands(instanceCockpitCommand()))

	return cmds
}
