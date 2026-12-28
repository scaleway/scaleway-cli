package container

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/container/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("container").Groups = []string{"serverless"}

	human.RegisterEnumFormat(human.EnumFormats[container.NamespaceStatus]{
		container.NamespaceStatusCreating:      {Color: human.TransitionColor},
		container.NamespaceStatusDeleting:      {Color: human.TransitionColor},
		container.NamespaceStatusError:         {Color: human.InvalidColor},
		container.NamespaceStatusLocked:        {Color: human.InvalidColor},
		container.NamespaceStatusLocking:       {Color: human.TransitionColor},
		container.NamespaceStatusReady:         {Color: human.ValidColor},
		container.NamespaceStatusUpdating:      {Color: human.TransitionColor},
		container.NamespaceStatusUpgrading:     {Color: human.TransitionColor},
		container.NamespaceStatusUnknownStatus: {Color: human.UnknownColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[container.ContainerStatus]{
		container.ContainerStatusCreating:      {Color: human.TransitionColor},
		container.ContainerStatusDeleting:      {Color: human.TransitionColor},
		container.ContainerStatusError:         {Color: human.InvalidColor},
		container.ContainerStatusLocked:        {Color: human.InvalidColor},
		container.ContainerStatusLocking:       {Color: human.TransitionColor},
		container.ContainerStatusReady:         {Color: human.ValidColor},
		container.ContainerStatusUnknownStatus: {Color: human.UnknownColor},
		container.ContainerStatusUpdating:      {Color: human.TransitionColor},
		container.ContainerStatusUpgrading:     {Color: human.TransitionColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[container.DomainStatus]{
		container.DomainStatusCreating:      {Color: human.TransitionColor},
		container.DomainStatusDeleting:      {Color: human.TransitionColor},
		container.DomainStatusError:         {Color: human.InvalidColor},
		container.DomainStatusLocked:        {Color: human.InvalidColor},
		container.DomainStatusLocking:       {Color: human.TransitionColor},
		container.DomainStatusReady:         {Color: human.ValidColor},
		container.DomainStatusUnknownStatus: {Color: human.UnknownColor},
		container.DomainStatusUpdating:      {Color: human.TransitionColor},
		container.DomainStatusUpgrading:     {Color: human.TransitionColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[container.TriggerStatus]{
		container.TriggerStatusCreating:      {Color: human.TransitionColor},
		container.TriggerStatusDeleting:      {Color: human.TransitionColor},
		container.TriggerStatusError:         {Color: human.InvalidColor},
		container.TriggerStatusLocked:        {Color: human.InvalidColor},
		container.TriggerStatusLocking:       {Color: human.TransitionColor},
		container.TriggerStatusReady:         {Color: human.ValidColor},
		container.TriggerStatusUnknownStatus: {Color: human.UnknownColor},
		container.TriggerStatusUpdating:      {Color: human.TransitionColor},
		container.TriggerStatusUpgrading:     {Color: human.TransitionColor},
	})

	cmds.MustFind("container", "container", "redeploy").Override(containerContainerRedeployBuilder)
	cmds.MustFind("container", "container", "create").Override(containerContainerCreateBuilder)
	cmds.MustFind("container", "container", "update").Override(containerContainerUpdateBuilder)
	cmds.MustFind("container", "namespace", "create").Override(containerNamespaceCreateBuilder)
	cmds.MustFind("container", "namespace", "update").Override(containerNamespaceUpdateBuilder)
	cmds.MustFind("container", "namespace", "delete").Override(containerNamespaceDeleteBuilder)

	// Logs and Metrics
	cmds.Merge(core.NewCommands(
		containerLogs(),
	))

	// Deploy
	if cmdDeploy := containerDeployCommand(); cmdDeploy != nil {
		cmds.Add(cmdDeploy)
	}

	cmds.Add(containerCockpitCommand())

	return cmds
}
