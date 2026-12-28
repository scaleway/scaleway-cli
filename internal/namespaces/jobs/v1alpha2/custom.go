package jobs

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	jobs "github.com/scaleway/scaleway-sdk-go/api/jobs/v1alpha2"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("jobs").Groups = []string{"serverless"}

	human.RegisterEnumFormat(human.EnumFormats[jobs.JobRunState]{
		jobs.JobRunStateUnknownState: {Color: human.UnknownColor},
		jobs.JobRunStateQueued:       {Color: human.TransitionColor},
		jobs.JobRunStateInitialized:  {Color: human.TransitionColor},
		jobs.JobRunStateValidated:    {Color: human.TransitionColor},
		jobs.JobRunStateRunning:      {Color: human.TransitionColor},
		jobs.JobRunStateSucceeded:    {Color: human.ValidColor},
		jobs.JobRunStateFailed:       {Color: human.InvalidColor},
		jobs.JobRunStateInterrupting: {Color: human.TransitionColor},
		jobs.JobRunStateInterrupted:  {Color: human.InvalidColor},
	})

	cmds.Merge(core.NewCommands(
		jobsRunWait(),
	))

	definitionStartBuilder(cmds.MustFind("jobs", "definition", "start"))

	cmds.Merge(core.NewCommands(definitionCockpitCommand()))

	return cmds
}
