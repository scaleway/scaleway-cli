package tem

import (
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
		tem.DomainStatusChecked:   {Color: human.ValidColor, Value: "checked"},
		tem.DomainStatusInvalid:   {Color: human.InvalidColor, Value: "invalid"},
		tem.DomainStatusLocked:    {Color: human.InvalidColor, Value: "locked"},
		tem.DomainStatusPending:   {Color: human.TransitionColor, Value: "pending"},
		tem.DomainStatusRevoked:   {Color: human.InvalidColor, Value: "revoked"},
		tem.DomainStatusUnchecked: {Color: human.InvalidColor, Value: "unchecked"},
	})

	human.RegisterEnumFormat(human.EnumFormats[tem.EmailStatus]{
		tem.EmailStatusFailed:   {Color: human.InvalidColor, Value: "failed"},
		tem.EmailStatusCanceled: {Color: human.InvalidColor, Value: "canceled"},
		tem.EmailStatusSending:  {Color: human.TransitionColor, Value: "sending"},
		tem.EmailStatusSent:     {Color: human.ValidColor, Value: "sent"},
		tem.EmailStatusNew:      {Color: human.TransitionColor, Value: "new"},
	})

	return cmds
}
