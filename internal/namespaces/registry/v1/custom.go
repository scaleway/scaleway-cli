package registry

import (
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
		registry.NamespaceStatusReady:    {Color: human.ValidColor},
		registry.NamespaceStatusLocked:   {Color: human.InvalidColor},
		registry.NamespaceStatusError:    {Color: human.InvalidColor},
		registry.NamespaceStatusDeleting: {Color: human.TransitionColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[registry.ImageStatus]{
		registry.ImageStatusReady:    {Color: human.ValidColor},
		registry.ImageStatusLocked:   {Color: human.InvalidColor},
		registry.ImageStatusError:    {Color: human.InvalidColor},
		registry.ImageStatusDeleting: {Color: human.TransitionColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[registry.TagStatus]{
		registry.TagStatusReady:    {Color: human.ValidColor},
		registry.TagStatusLocked:   {Color: human.InvalidColor},
		registry.TagStatusError:    {Color: human.InvalidColor},
		registry.TagStatusDeleting: {Color: human.TransitionColor},
	})

	return cmds
}
