package function

import (
	"github.com/fatih/color"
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
		function.NamespaceStatusCreating: {Color: color.FgBlue},
		function.NamespaceStatusDeleting: {Color: color.FgBlue},
		function.NamespaceStatusError:    {Color: color.FgRed},
		function.NamespaceStatusLocked:   {Color: color.FgRed},
		function.NamespaceStatusPending:  {Color: color.FgBlue},
		function.NamespaceStatusReady:    {Color: color.FgGreen},
		function.NamespaceStatusUnknown:  {Color: color.Faint},
	})
	human.RegisterEnumFormat(human.EnumFormats[function.CronStatus]{
		function.CronStatusCreating: {Color: color.FgBlue},
		function.CronStatusDeleting: {Color: color.FgBlue},
		function.CronStatusError:    {Color: color.FgRed},
		function.CronStatusLocked:   {Color: color.FgRed},
		function.CronStatusPending:  {Color: color.FgBlue},
		function.CronStatusReady:    {Color: color.FgGreen},
		function.CronStatusUnknown:  {Color: color.Faint},
	})
	human.RegisterEnumFormat(human.EnumFormats[function.FunctionStatus]{
		function.FunctionStatusCreated:  {Color: color.FgGreen},
		function.FunctionStatusCreating: {Color: color.FgBlue},
		function.FunctionStatusDeleting: {Color: color.FgBlue},
		function.FunctionStatusError:    {Color: color.FgRed},
		function.FunctionStatusLocked:   {Color: color.FgRed},
		function.FunctionStatusPending:  {Color: color.FgBlue},
		function.FunctionStatusReady:    {Color: color.FgGreen},
		function.FunctionStatusUnknown:  {Color: color.Faint},
	})

	return cmds
}
