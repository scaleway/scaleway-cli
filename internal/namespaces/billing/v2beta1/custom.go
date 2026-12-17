package billing

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	billing "github.com/scaleway/scaleway-sdk-go/api/billing/v2beta1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("billing").Groups = []string{"cost"}

	human.RegisterEnumFormat(human.EnumFormats[billing.DownloadInvoiceRequestFileType]{
		billing.DownloadInvoiceRequestFileTypePdf: {
			Color: color.FgHiBlue,
			Value: "pdf",
		},
	})

	cmds.MustFind("billing", "invoice", "download").Override(invoiceDownloadBuilder)
	cmds.MustFind("billing", "invoice", "export").Override(invoiceExportBuilder)
	cmds.MustFind("billing", "charge", "list").Override(chargeListBuilder)

	return cmds
}
