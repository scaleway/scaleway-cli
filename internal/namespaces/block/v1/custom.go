package block

import (
	"github.com/fatih/color"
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
		block.VolumeStatusUnknownStatus: {Color: color.Faint},
		block.VolumeStatusCreating:      {Color: color.FgBlue},
		block.VolumeStatusAvailable:     {Color: color.FgGreen},
		block.VolumeStatusInUse:         {Color: color.FgHiGreen},
		block.VolumeStatusDeleting:      {Color: color.FgBlue},
		block.VolumeStatusResizing:      {Color: color.FgBlue},
		block.VolumeStatusError:         {Color: color.FgRed},
		block.VolumeStatusSnapshotting:  {Color: color.FgBlue},
		block.VolumeStatusLocked:        {Color: color.FgRed},
	})
	human.RegisterEnumFormat(human.EnumFormats[block.SnapshotStatus]{
		block.SnapshotStatusUnknownStatus: {Color: color.Faint},
		block.SnapshotStatusCreating:      {Color: color.FgBlue},
		block.SnapshotStatusAvailable:     {Color: color.FgGreen},
		block.SnapshotStatusError:         {Color: color.FgRed},
		block.SnapshotStatusDeleting:      {Color: color.FgBlue},
		block.SnapshotStatusDeleted:       {Color: color.Faint},
		block.SnapshotStatusInUse:         {Color: color.FgHiGreen},
		block.SnapshotStatusLocked:        {Color: color.FgRed},
	})
	human.RegisterEnumFormat(human.EnumFormats[block.ReferenceStatus]{
		block.ReferenceStatusUnknownStatus: {Color: color.Faint},
		block.ReferenceStatusAttaching:     {Color: color.FgBlue},
		block.ReferenceStatusAttached:      {Color: color.FgHiGreen},
		block.ReferenceStatusDetaching:     {Color: color.FgBlue},
		block.ReferenceStatusDetached:      {Color: color.FgGreen},
		block.ReferenceStatusCreating:      {Color: color.FgBlue},
		block.ReferenceStatusError:         {Color: color.FgRed},
	})

	return cmds
}
