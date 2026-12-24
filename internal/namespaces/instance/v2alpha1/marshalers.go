package instance

import (
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core/human"
	instance "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
)

var serverStatusMarshalSpecs = human.EnumFormats[instance.ServerStatus]{
	instance.ServerStatusStarted:       {Color: color.FgGreen},
	instance.ServerStatusStarting:      {Color: color.FgBlue},
	instance.ServerStatusStopping:      {Color: color.FgBlue},
	instance.ServerStatusPausing:       {Color: color.FgBlue},
	instance.ServerStatusRebooting:     {Color: color.FgBlue},
	instance.ServerStatusLocked:        {Color: color.FgRed},
	instance.ServerStatusStopped:       {Color: color.Faint},
	instance.ServerStatusPaused:        {Color: color.Faint},
	instance.ServerStatusUnknownStatus: {Color: color.Faint},
}

var serverPublicNetworkInterfaceStatusMarshalSpecs = human.EnumFormats[instance.ServerPublicNetworkInterfaceStatus]{
	instance.ServerPublicNetworkInterfaceStatusAvailable:     {Color: color.FgGreen},
	instance.ServerPublicNetworkInterfaceStatusSyncing:       {Color: color.FgBlue},
	instance.ServerPublicNetworkInterfaceStatusUnknownStatus: {Color: color.Faint},
}

var serverPrivateNetworkInterfaceStatusMarshalSpecs = human.EnumFormats[instance.ServerPrivateNetworkInterfaceStatus]{
	instance.ServerPrivateNetworkInterfaceStatusAvailable:     {Color: color.FgGreen},
	instance.ServerPrivateNetworkInterfaceStatusAttaching:     {Color: color.FgBlue},
	instance.ServerPrivateNetworkInterfaceStatusDetaching:     {Color: color.FgBlue},
	instance.ServerPrivateNetworkInterfaceStatusSyncing:       {Color: color.FgBlue},
	instance.ServerPrivateNetworkInterfaceStatusDeleting:      {Color: color.FgBlue},
	instance.ServerPrivateNetworkInterfaceStatusDetachError:   {Color: color.FgRed},
	instance.ServerPrivateNetworkInterfaceStatusDeleteError:   {Color: color.FgRed},
	instance.ServerPrivateNetworkInterfaceStatusUnknownStatus: {Color: color.Faint},
}

// serverMarshalerFunc marshals a v2 instance.Server.
//
// Obsolete: replaced by the human.RegisterLayout(instance.Server{}, ...) call
// in custom.go (human.Marshal/MarshalOpt no longer exist).
// func serverMarshalerFunc(i any, opt *human.MarshalOpt) (string, error) {
//	type tmp instance.Server
//	server := tmp(i.(instance.Server))
//
//	opt.Sections = []*human.MarshalSection{
//		{
//			FieldName: "Volumes",
//			Title:     "Volumes",
//		},
//		{
//			FieldName: "PublicNetworkInterface",
//			Title:     "Public Network Interface",
//		},
//		{
//			FieldName:   "PrivateNetworkInterfaces",
//			Title:       "Private Network Interfaces",
//			HideIfEmpty: true,
//		},
//		{
//			FieldName:   "Filesystems",
//			Title:       "Server Filesystems",
//			HideIfEmpty: true,
//		},
//		{
//			FieldName:   "Tags",
//			Title:       "Tags",
//			HideIfEmpty: true,
//		},
//		{
//			FieldName: "RuntimeInfo",
//			Title:     "Runtime Info",
//		},
//	}
//
//	// Replace empty lists by nil for HideIfEmpty to properly detect them
//	if len(server.PrivateNetworkInterfaces) == 0 {
//		server.PrivateNetworkInterfaces = nil
//	}
//
//	if len(server.Filesystems) == 0 {
//		server.Filesystems = nil
//	}
//
//	if len(server.Tags) == 0 {
//		server.Tags = nil
//	}
//
//	str, err := human.Marshal(server, opt)
//	if err != nil {
//		return "", err
//	}
//
//	return str, nil
// }

//// serverWithWarningsMarshalerFunc marshals a ServerWithWarningsResponse by
//// reusing the server display and appending the Warnings as a section.
// func serverWithWarningsMarshalerFunc(i any, opt *human.MarshalOpt) (string, error) {
//	serverWithWarnings := i.(ServerWithWarningsResponse)
//
//	str, err := serverMarshalerFunc(*serverWithWarnings.Server, opt)
//	if err != nil {
//		return "", err
//	}
//
//	warningsStr, err := human.Marshal(
//		serverWithWarnings.Warnings,
//		&human.MarshalOpt{
//			Title: "Warnings",
//
//			//SubOptions:
//		},
//	)
//	if err != nil {
//		return "", err
//	}
//
//	return str + "\n\n" + warningsStr, nil
// }
