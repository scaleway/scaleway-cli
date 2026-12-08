package container

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/container/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("container").Groups = []string{"serverless"}

	human.RegisterEnumFormat(human.EnumFormats[container.NamespaceStatus]{
		container.NamespaceStatusCreating:      {Color: color.FgBlue},
		container.NamespaceStatusDeleting:      {Color: color.FgBlue},
		container.NamespaceStatusError:         {Color: color.FgRed},
		container.NamespaceStatusLocked:        {Color: color.FgRed},
		container.NamespaceStatusLocking:       {Color: color.FgBlue},
		container.NamespaceStatusReady:         {Color: color.FgGreen},
		container.NamespaceStatusUpdating:      {Color: color.FgBlue},
		container.NamespaceStatusUpgrading:     {Color: color.FgBlue},
		container.NamespaceStatusUnknownStatus: {Color: color.Faint},
	})
	human.RegisterEnumFormat(human.EnumFormats[container.ContainerStatus]{
		container.ContainerStatusCreating:      {Color: color.FgBlue},
		container.ContainerStatusDeleting:      {Color: color.FgBlue},
		container.ContainerStatusError:         {Color: color.FgRed},
		container.ContainerStatusLocked:        {Color: color.FgRed},
		container.ContainerStatusLocking:       {Color: color.FgBlue},
		container.ContainerStatusReady:         {Color: color.FgGreen},
		container.ContainerStatusUnknownStatus: {Color: color.Faint},
		container.ContainerStatusUpdating:      {Color: color.FgBlue},
		container.ContainerStatusUpgrading:     {Color: color.FgBlue},
	})
	human.RegisterEnumFormat(human.EnumFormats[container.DomainStatus]{
		container.DomainStatusCreating:      {Color: color.FgBlue},
		container.DomainStatusDeleting:      {Color: color.FgBlue},
		container.DomainStatusError:         {Color: color.FgRed},
		container.DomainStatusLocked:        {Color: color.FgRed},
		container.DomainStatusLocking:       {Color: color.FgBlue},
		container.DomainStatusReady:         {Color: color.FgGreen},
		container.DomainStatusUnknownStatus: {Color: color.Faint},
		container.DomainStatusUpdating:      {Color: color.FgBlue},
		container.DomainStatusUpgrading:     {Color: color.FgBlue},
	})
	human.RegisterEnumFormat(human.EnumFormats[container.TriggerStatus]{
		container.TriggerStatusCreating:      {Color: color.FgBlue},
		container.TriggerStatusDeleting:      {Color: color.FgBlue},
		container.TriggerStatusError:         {Color: color.FgRed},
		container.TriggerStatusLocked:        {Color: color.FgRed},
		container.TriggerStatusLocking:       {Color: color.FgBlue},
		container.TriggerStatusReady:         {Color: color.FgGreen},
		container.TriggerStatusUnknownStatus: {Color: color.Faint},
		container.TriggerStatusUpdating:      {Color: color.FgBlue},
		container.TriggerStatusUpgrading:     {Color: color.FgBlue},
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
