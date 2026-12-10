package jobs

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	jobs "github.com/scaleway/scaleway-sdk-go/api/jobs/v1alpha2"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("jobs").Groups = []string{"serverless"}

	human.RegisterEnumFormat(human.EnumFormats[jobs.JobRunState]{
		jobs.JobRunStateUnknownState: {Color: color.Faint},
		jobs.JobRunStateQueued:       {Color: color.FgBlue},
		jobs.JobRunStateInitialized:  {Color: color.FgBlue},
		jobs.JobRunStateValidated:    {Color: color.FgBlue},
		jobs.JobRunStateRunning:      {Color: color.FgBlue},
		jobs.JobRunStateSucceeded:    {Color: color.FgGreen},
		jobs.JobRunStateFailed:       {Color: color.FgRed},
		jobs.JobRunStateInterrupting: {Color: color.FgBlue},
		jobs.JobRunStateInterrupted:  {Color: color.FgRed},
	})

	cmds.Merge(core.NewCommands(
		jobsRunWait(),
	))

	definitionStartBuilder(cmds.MustFind("jobs", "definition", "start"))

	cmds.Merge(core.NewCommands(definitionCockpitCommand()))

	return cmds
}
