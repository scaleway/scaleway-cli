package applesilicon

import (
	"fmt"
	"reflect"

	"github.com/fatih/color"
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
			Color: color.FgYellow,
			Value: "low stock",
		},
		applesilicon.ServerTypeStockNoStock: {
			Color: color.FgRed,
			Value: "no stock",
		},
		applesilicon.ServerTypeStockHighStock: {
			Color: color.FgGreen,
			Value: "high stock",
		},
	})
	human.RegisterEnumFormat(human.EnumFormats[applesilicon.ServerStatus]{
		applesilicon.ServerStatusError: {Color: color.FgRed, Value: "error"},
		applesilicon.ServerStatusReady: {
			Color: color.FgGreen,
			Value: "ready",
		},
		applesilicon.ServerStatusRebooting: {
			Color: color.FgBlue,
			Value: "rebooting",
		},
		applesilicon.ServerStatusStarting: {
			Color: color.FgBlue,
			Value: "starting",
		},
		applesilicon.ServerStatusUpdating: {
			Color: color.FgBlue,
			Value: "updating",
		},
	})

	cmds.MustFind("apple-silicon", "server", "create").Override(serverCreateBuilder)
	cmds.MustFind("apple-silicon", "server", "reboot").Override(serverRebootBuilder)
	cmds.MustFind("apple-silicon", "server", "delete").Override(serverDeleteBuilder)

	cmds.MustFind("apple-silicon", "server-type", "list").Override(serverTypeBuilder)

	return cmds
}
