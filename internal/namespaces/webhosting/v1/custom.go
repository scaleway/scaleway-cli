package webhosting

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/webhosting/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("webhosting").Groups = []string{"Domain & WebHosting"}

	human.RegisterEnumFormat(human.EnumFormats[webhosting.HostingStatus]{
		webhosting.HostingStatusDeleting:   {Color: color.FgBlue},
		webhosting.HostingStatusDelivering: {Color: color.FgBlue},
		webhosting.HostingStatusError:      {Color: color.FgRed},
		webhosting.HostingStatusLocked:     {Color: color.FgRed},
		webhosting.HostingStatusReady:      {Color: color.FgGreen},
	})

	human.RegisterEnumFormat(human.EnumFormats[webhosting.DNSRecordStatus]{
		webhosting.DNSRecordStatusValid:   {Color: color.FgGreen},
		webhosting.DNSRecordStatusInvalid: {Color: color.FgRed},
	})

	human.RegisterEnumFormat(human.EnumFormats[webhosting.DNSRecordsStatus]{
		webhosting.DNSRecordsStatusValid:   {Color: color.FgGreen},
		webhosting.DNSRecordsStatusInvalid: {Color: color.FgRed},
	})

	human.RegisterEnumFormat(human.EnumFormats[webhosting.NameserverStatus]{
		webhosting.NameserverStatusValid:   {Color: color.FgGreen},
		webhosting.NameserverStatusInvalid: {Color: color.FgRed},
	})

	return cmds
}
