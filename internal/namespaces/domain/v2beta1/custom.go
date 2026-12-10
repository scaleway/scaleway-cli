package domain

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	domain "github.com/scaleway/scaleway-sdk-go/api/domain/v2beta1"
)

var domainTypes = []string{
	"A",
	"AAAA",
	"CNAME",
	"TXT",
	"SRV",
	"TLSA",
	"MX",
	"NS",
	"PTR",
	"CAA",
	"ALIAS",
	"LOC",
	"SSHFP",
	"HINFO",
	"RP",
	"URI",
	"DS",
	"NAPTR",
}

const defaultTTL = "3600"

// GetCommands returns dns commands.
//
// This function:
// - Gets the generated commands
// - Register handwritten marshalers
// - Apply handwritten overrides (of Command.Run)
func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("dns").Groups = []string{"Domain & WebHosting"}

	cmds.Merge(core.NewCommands(
		dnsRecordAddCommand(),
		dnsRecordSetCommand(),
		dnsRecordDeleteCommand(),
		dnsRecordImportCommand(),
	))

	cmds.MustFind("dns", "zone", "import").ArgSpecs.GetByName("bind-source.content").CanLoadFile = true

	human.RegisterEnumFormat(human.EnumFormats[domain.DNSZoneStatus]{
		domain.DNSZoneStatusActive:  {Color: color.FgGreen},
		domain.DNSZoneStatusError:   {Color: color.FgRed},
		domain.DNSZoneStatusLocked:  {Color: color.FgRed},
		domain.DNSZoneStatusPending: {Color: color.FgBlue},
	})
	human.RegisterEnumFormat(human.EnumFormats[domain.SSLCertificateStatus]{
		domain.SSLCertificateStatusError:   {Color: color.FgRed},
		domain.SSLCertificateStatusNew:     {Color: color.FgBlue},
		domain.SSLCertificateStatusPending: {Color: color.FgBlue},
		domain.SSLCertificateStatusSuccess: {Color: color.FgGreen},
		domain.SSLCertificateStatusUnknown: {Color: color.Faint},
	})

	return cmds
}
