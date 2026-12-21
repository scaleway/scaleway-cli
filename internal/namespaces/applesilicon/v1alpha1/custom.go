package applesilicon

import (
	"fmt"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/core/human"
	applesilicon "github.com/scaleway/scaleway-sdk-go/api/applesilicon/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.Merge(core.NewCommands(
		serverSSHCommand(),
		serverWaitCommand(),
	))

	cmds.MustFind("apple-silicon").Groups = []string{"baremetal"}

	human.RegisterLayout(reflect.TypeFor[*applesilicon.OS](), human.Layout{
		Sections: []human.Section{
			{
				Path: "CompatibleServerTypes",
			},
		},
	})
	human.RegisterFormatFunc(func(cpu applesilicon.ServerTypeCPU) (string, error) {
		return fmt.Sprintf("%s (%d cores)", cpu.Name, cpu.CoreCount), nil
	})
	human.RegisterFormatFunc(func(disk applesilicon.ServerTypeDisk) (string, error) {
		return human.Format(disk.Capacity)
	})
	human.RegisterFormatFunc(func(memory applesilicon.ServerTypeMemory) (string, error) {
		return human.Format(memory.Capacity)
	})

	human.RegisterEnumFormat(human.EnumFormats[applesilicon.ServerTypeStock]{
		applesilicon.ServerTypeStockLowStock: {
			Color: human.LowColor,
			Value: "low stock",
		},
		applesilicon.ServerTypeStockNoStock: {
			Color: human.InvalidColor,
			Value: "no stock",
		},
		applesilicon.ServerTypeStockHighStock: {
			Color: human.ValidColor,
			Value: "high stock",
		},
	})
	human.RegisterEnumFormat(human.EnumFormats[applesilicon.ServerStatus]{
		applesilicon.ServerStatusError: {Color: human.InvalidColor, Value: "error"},
		applesilicon.ServerStatusReady: {
			Color: human.ValidColor,
			Value: "ready",
		},
		applesilicon.ServerStatusRebooting: {
			Color: human.TransitionColor,
			Value: "rebooting",
		},
		applesilicon.ServerStatusStarting: {
			Color: human.TransitionColor,
			Value: "starting",
		},
		applesilicon.ServerStatusUpdating: {
			Color: human.TransitionColor,
			Value: "updating",
		},
	})

	cmds.MustFind("apple-silicon", "server", "create").Override(serverCreateBuilder)
	cmds.MustFind("apple-silicon", "server", "reboot").Override(serverRebootBuilder)
	cmds.MustFind("apple-silicon", "server", "delete").Override(serverDeleteBuilder)

	cmds.MustFind("apple-silicon", "server-type", "list").Override(serverTypeBuilder)

	return cmds
}
