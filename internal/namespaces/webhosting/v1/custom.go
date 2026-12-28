package webhosting

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/webhosting/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("webhosting").Groups = []string{"Domain & WebHosting"}

	human.RegisterEnumFormat(human.EnumFormats[webhosting.HostingStatus]{
		webhosting.HostingStatusDeleting:   {Color: human.TransitionColor},
		webhosting.HostingStatusDelivering: {Color: human.TransitionColor},
		webhosting.HostingStatusError:      {Color: human.InvalidColor},
		webhosting.HostingStatusLocked:     {Color: human.InvalidColor},
		webhosting.HostingStatusReady:      {Color: human.ValidColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[webhosting.DNSRecordStatus]{
		webhosting.DNSRecordStatusValid:   {Color: human.ValidColor},
		webhosting.DNSRecordStatusInvalid: {Color: human.InvalidColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[webhosting.DNSRecordsStatus]{
		webhosting.DNSRecordsStatusValid:   {Color: human.ValidColor},
		webhosting.DNSRecordsStatusInvalid: {Color: human.InvalidColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[webhosting.NameserverStatus]{
		webhosting.NameserverStatusValid:   {Color: human.ValidColor},
		webhosting.NameserverStatusInvalid: {Color: human.InvalidColor},
	})

	cmds.MustFind("webhosting", "database-user", "create").Override(databaseUserCreateBuilder)
	cmds.MustFind("webhosting", "database-user", "change-password").
		Override(databaseUserChangePasswordBuilder)
	cmds.MustFind("webhosting", "ftp-account", "create").Override(ftpAccountCreateBuilder)
	cmds.MustFind("webhosting", "mail-account", "create").Override(mailAccountCreateBuilder)
	cmds.MustFind("webhosting", "mail-account", "change-password").
		Override(mailAccountChangePasswordBuilder)

	return cmds
}
