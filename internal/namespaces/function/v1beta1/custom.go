package function

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	function "github.com/scaleway/scaleway-sdk-go/api/function/v1beta1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("function").Groups = []string{"serverless"}

	if cmdDeploy := functionDeploy(); cmdDeploy != nil {
		cmds.Add(cmdDeploy)
	}

	cmds.Add(functionCockpitCommand())

	human.RegisterEnumFormat(human.EnumFormats[function.NamespaceStatus]{
		function.NamespaceStatusCreating: {Color: human.TransitionColor},
		function.NamespaceStatusDeleting: {Color: human.TransitionColor},
		function.NamespaceStatusError:    {Color: human.InvalidColor},
		function.NamespaceStatusLocked:   {Color: human.InvalidColor},
		function.NamespaceStatusPending:  {Color: human.TransitionColor},
		function.NamespaceStatusReady:    {Color: human.ValidColor},
		function.NamespaceStatusUnknown:  {Color: human.UnknownColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[function.CronStatus]{
		function.CronStatusCreating: {Color: human.TransitionColor},
		function.CronStatusDeleting: {Color: human.TransitionColor},
		function.CronStatusError:    {Color: human.InvalidColor},
		function.CronStatusLocked:   {Color: human.InvalidColor},
		function.CronStatusPending:  {Color: human.TransitionColor},
		function.CronStatusReady:    {Color: human.ValidColor},
		function.CronStatusUnknown:  {Color: human.UnknownColor},
	})
	human.RegisterEnumFormat(human.EnumFormats[function.FunctionStatus]{
		function.FunctionStatusCreated:  {Color: human.ValidColor},
		function.FunctionStatusCreating: {Color: human.TransitionColor},
		function.FunctionStatusDeleting: {Color: human.TransitionColor},
		function.FunctionStatusError:    {Color: human.InvalidColor},
		function.FunctionStatusLocked:   {Color: human.InvalidColor},
		function.FunctionStatusPending:  {Color: human.TransitionColor},
		function.FunctionStatusReady:    {Color: human.ValidColor},
		function.FunctionStatusUnknown:  {Color: human.UnknownColor},
	})

	return cmds
}
