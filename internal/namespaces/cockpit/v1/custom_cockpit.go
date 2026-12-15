package cockpit

import (
	"github.com/scaleway/scaleway-cli/v2/core"
)

func cockpitTokenGetBuilder(c *core.Command) *core.Command {
	c.View = &core.View{
		Sections: []*core.ViewSection{
			{
				FieldName: "Scopes",
			},
		},
	}

	return c
}
