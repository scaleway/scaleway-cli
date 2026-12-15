package tem

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	tem "github.com/scaleway/scaleway-sdk-go/api/tem/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("tem").Groups = []string{"Domain & WebHosting"}

	cmds.MustFind("tem", "domain", "get").Override(func(c *core.Command) *core.Command {
		c.View = &core.View{
			Sections: []*core.ViewSection{
				{
					FieldName: "Statistics",
				},
			},
		}

		return c
	})

	human.RegisterEnumFormat(human.EnumFormats[tem.DomainStatus]{
		tem.DomainStatusChecked:   {Color: color.FgGreen, Value: "checked"},
		tem.DomainStatusInvalid:   {Color: color.FgRed, Value: "invalid"},
		tem.DomainStatusLocked:    {Color: color.FgRed, Value: "locked"},
		tem.DomainStatusPending:   {Color: color.FgBlue, Value: "pending"},
		tem.DomainStatusRevoked:   {Color: color.FgRed, Value: "revoked"},
		tem.DomainStatusUnchecked: {Color: color.FgRed, Value: "unchecked"},
	})

	human.RegisterEnumFormat(human.EnumFormats[tem.EmailStatus]{
		tem.EmailStatusFailed:   {Color: color.FgRed, Value: "failed"},
		tem.EmailStatusCanceled: {Color: color.FgRed, Value: "canceled"},
		tem.EmailStatusSending:  {Color: color.FgBlue, Value: "sending"},
		tem.EmailStatusSent:     {Color: color.FgGreen, Value: "sent"},
		tem.EmailStatusNew:      {Color: color.FgBlue, Value: "new"},
	})

	return cmds
}
