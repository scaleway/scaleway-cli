package mongodb

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/mongodb/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("mongodb").Groups = []string{"database"}

	human.RegisterEnumFormat(human.EnumFormats[mongodb.InstanceStatus]{
		mongodb.InstanceStatusConfiguring: {
			Color: human.TransitionColor,
			Value: "configuring",
		},
		mongodb.InstanceStatusDeleting: {
			Color: human.TransitionColor,
			Value: "deleting",
		},
		mongodb.InstanceStatusError: {Color: human.InvalidColor, Value: "error"},
		mongodb.InstanceStatusInitializing: {
			Color: human.TransitionColor,
			Value: "initializing",
		},
		mongodb.InstanceStatusLocked: {Color: human.InvalidColor, Value: "locked"},
		mongodb.InstanceStatusProvisioning: {
			Color: human.TransitionColor,
			Value: "provisioning",
		},
		mongodb.InstanceStatusReady: {
			Color: human.ValidColor,
			Value: "ready",
		},
		mongodb.InstanceStatusSnapshotting: {
			Color: human.TransitionColor,
			Value: "snapshotting",
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[mongodb.NodeTypeStock]{
		mongodb.NodeTypeStockAvailable: {
			Color: human.ValidColor,
			Value: "available",
		},
		mongodb.NodeTypeStockLowStock: {
			Color: human.LowColor,
			Value: "low stock",
		},
		mongodb.NodeTypeStockOutOfStock: {
			Color: human.InvalidColor,
			Value: "out of stock",
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[mongodb.SnapshotStatus]{
		mongodb.SnapshotStatusCreating: {Color: human.TransitionColor, Value: "creating"},
		mongodb.SnapshotStatusDeleting: {Color: human.TransitionColor, Value: "deleting"},
		mongodb.SnapshotStatusError:    {Color: human.InvalidColor, Value: "error"},
		mongodb.SnapshotStatusLocked:   {Color: human.InvalidColor, Value: "locked"},
		mongodb.SnapshotStatusReady:    {Color: human.ValidColor, Value: "ready"},
		mongodb.SnapshotStatusRestoring: {
			Color: human.TransitionColor,
			Value: "restoring",
		},
	})

	cmds.MustFind("mongodb", "instance", "create").Override(instanceCreateBuilder)
	cmds.MustFind("mongodb", "user", "create").Override(userCreateBuilder)

	cmds.Merge(core.NewCommands(
		instanceWaitCommand(),
	))

	cmds.Merge(core.NewCommands(instanceCockpitCommand()))

	return cmds
}
