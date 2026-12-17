package annotations

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	annotationsSDK "github.com/scaleway/scaleway-sdk-go/api/annotations/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	human.RegisterFormatFunc(func(key annotationsSDK.BindingKey) (string, error) {
		return key.Name, nil
	})
	human.RegisterFormatFunc(func(value annotationsSDK.BindingValue) (string, error) {
		return value.Name, nil
	})

	cmds.MustFind("annotations", "key-value", "list").Override(keyValueListBuilder)

	return cmds
}
