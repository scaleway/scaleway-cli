package block

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	block "github.com/scaleway/scaleway-sdk-go/api/block/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("block").Groups = []string{"storage"}

	cmds.Add(volumeWaitCommand())
	cmds.Add(snapshotWaitCommand())

	cmds.MustFind("block", "snapshot", "create").Override(blockSnapshotCreateBuilder)
	cmds.MustFind("block", "volume", "create").Override(blockVolumeCreateBuilder)

	human.RegisterEnumFormat(human.EnumFormats[block.VolumeStatus]{
		block.VolumeStatusUnknownStatus: {Color: human.UnknownColor},
		block.VolumeStatusCreating:      {Color: human.TransitionColor},
		block.VolumeStatusAvailable:     {Color: human.ValidColor},
		block.VolumeStatusInUse:         {Color: human.ValidColor},
		block.VolumeStatusDeleting:      {Color: human.TransitionColor},
		block.VolumeStatusResizing:      {Color: human.TransitionColor},
		block.VolumeStatusError:         {Color: human.InvalidColor},
		block.VolumeStatusSnapshotting:  {Color: human.TransitionColor},
		block.VolumeStatusLocked:        {Color: human.InvalidColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[block.SnapshotStatus]{
		block.SnapshotStatusUnknownStatus: {Color: human.UnknownColor},
		block.SnapshotStatusCreating:      {Color: human.TransitionColor},
		block.SnapshotStatusAvailable:     {Color: human.ValidColor},
		block.SnapshotStatusError:         {Color: human.InvalidColor},
		block.SnapshotStatusDeleting:      {Color: human.TransitionColor},
		block.SnapshotStatusDeleted:       {Color: human.UnknownColor},
		block.SnapshotStatusInUse:         {Color: human.ValidColor},
		block.SnapshotStatusLocked:        {Color: human.InvalidColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[block.ReferenceStatus]{
		block.ReferenceStatusUnknownStatus: {Color: human.UnknownColor},
		block.ReferenceStatusAttaching:     {Color: human.TransitionColor},
		block.ReferenceStatusAttached:      {Color: human.ValidColor},
		block.ReferenceStatusDetaching:     {Color: human.TransitionColor},
		block.ReferenceStatusDetached:      {Color: human.ValidColor},
		block.ReferenceStatusCreating:      {Color: human.TransitionColor},
		block.ReferenceStatusError:         {Color: human.InvalidColor},
	})

	return cmds
}
