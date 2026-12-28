package domain

import (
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
		domain.DNSZoneStatusActive:  {Color: human.ValidColor},
		domain.DNSZoneStatusError:   {Color: human.InvalidColor},
		domain.DNSZoneStatusLocked:  {Color: human.InvalidColor},
		domain.DNSZoneStatusPending: {Color: human.TransitionColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[domain.SSLCertificateStatus]{
		domain.SSLCertificateStatusError:   {Color: human.InvalidColor},
		domain.SSLCertificateStatusNew:     {Color: human.TransitionColor},
		domain.SSLCertificateStatusPending: {Color: human.TransitionColor},
		domain.SSLCertificateStatusSuccess: {Color: human.ValidColor},
		domain.SSLCertificateStatusUnknown: {Color: human.UnknownColor},
	})

	return cmds
}
