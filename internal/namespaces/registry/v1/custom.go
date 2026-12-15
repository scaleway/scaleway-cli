package registry

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/registry/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("registry").Groups = []string{"container", "storage"}

	cmds.Merge(core.NewCommands(
		registryLoginCommand(),
		registryLogoutCommand(),
		registryDockerHelperGetCommand(),
		registryDockerHelperEraseCommand(),
		registryDockerHelperListCommand(),
		registryDockerHelperStoreCommand(),
		registryInstallDockerHelperCommand(),
	))

	cmds.MustFind("registry", "tag", "delete").Override(tagDeleteBuilder)
	cmds.MustFind("registry", "tag", "get").Override(tagGetBuilder)
	cmds.MustFind("registry", "tag", "list").Override(tagListBuilder)

	cmds.MustFind("registry", "image", "get").Override(imageGetBuilder)
	cmds.MustFind("registry", "image", "list").Override(imageListBuilder)

	human.RegisterEnumFormat(human.EnumFormats[registry.NamespaceStatus]{
		registry.NamespaceStatusReady:    {Color: color.FgGreen},
		registry.NamespaceStatusLocked:   {Color: color.FgRed},
		registry.NamespaceStatusError:    {Color: color.FgRed},
		registry.NamespaceStatusDeleting: {Color: color.FgBlue},
	})

	human.RegisterEnumFormat(human.EnumFormats[registry.ImageStatus]{
		registry.ImageStatusReady:    {Color: color.FgGreen},
		registry.ImageStatusLocked:   {Color: color.FgRed},
		registry.ImageStatusError:    {Color: color.FgRed},
		registry.ImageStatusDeleting: {Color: color.FgBlue},
	})

	human.RegisterEnumFormat(human.EnumFormats[registry.TagStatus]{
		registry.TagStatusReady:    {Color: color.FgGreen},
		registry.TagStatusLocked:   {Color: color.FgRed},
		registry.TagStatusError:    {Color: color.FgRed},
		registry.TagStatusDeleting: {Color: color.FgBlue},
	})

	return cmds
}
