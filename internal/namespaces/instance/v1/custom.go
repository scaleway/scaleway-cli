package instance

import (
	"reflect"
	"strconv"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/instance/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

var (
	oldOrganizationFieldName = "organization"
	newOrganizationFieldName = "organization-id"
	oldProjectFieldName      = "project"
	newProjectFieldName      = "project-id"
)

// helpers
func renameOrganizationIDArgSpec(argSpecs core.ArgSpecs) {
	argSpecs.GetByName(oldOrganizationFieldName).Name = newOrganizationFieldName
}

func renameProjectIDArgSpec(argSpecs core.ArgSpecs) {
	argSpecs.GetByName(oldProjectFieldName).Name = newProjectFieldName
}

// GetCommands returns instance commands.
//
// This function:
// - Gets the generated commands
// - Register handwritten marshalers
// - Apply handwritten overrides (of Command.Run and Command.View)
// - Merge handwritten commands
func GetCommands() *core.Commands {
	cmds := core.NewCommands(
		instanceRoot(),
		instanceImage(),
		instanceIP(),
		instanceServer(),
		instanceServerList(),
		instanceServerGet(),
		instanceServerUpdate(),
		instanceServerListActions(),
		instanceServerAttachVolume(),
		instanceServerDetachVolume(),
		instanceServerAttachFilesystem(),
		instanceServerDetachFilesystem(),
		instanceImageList(),
		instanceImageGet(),
		instanceImageCreate(),
		instanceImageUpdate(),
		instanceImageDelete(),
		instanceIPList(),
		instanceIPCreate(),
		instanceIPGet(),
		instanceIPUpdate(),
		instanceIPDelete(),
		// PlacementGroup commands exclusive to v1
		instancePlacementGroupSet(),
		instancePlacementGroupGetServers(),
		instancePlacementGroupSetServers(),
		instancePlacementGroupUpdateServers(),
		// PrivateNIC commands exclusive to v1
		instancePrivateNic(),
		instancePrivateNicList(),
		instancePrivateNicCreate(),
		instancePrivateNicGet(),
		instancePrivateNicUpdate(),
		instancePrivateNicDelete(),
		// SecurityGroup commands exclusive to v1
		instanceSecurityGroupListDefaultRules(),
		instanceSecurityGroupListRules(),
		instanceSecurityGroupCreateRule(),
		instanceSecurityGroupDeleteRule(),
		instanceSecurityGroupGetRule(),
		// ServerType commands exclusive to v1
		instanceServerTypeGet(),
	)

	//
	// Server
	//

	human.RegisterLayout(reflect.TypeFor[instance.CreateServerResponse](), human.Layout{
		Sections: []human.Section{
			{Main: true, Path: "Server"},
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[instance.ServerState]{
		instance.ServerStateRunning:        {Color: human.ValidColor},
		instance.ServerStateStopped:        {Color: human.UnknownColor, Value: "archived"},
		instance.ServerStateStoppedInPlace: {Color: human.UnknownColor},
		instance.ServerStateStarting:       {Color: human.TransitionColor},
		instance.ServerStateStopping:       {Color: human.TransitionColor},
		instance.ServerStateLocked:         {Color: human.InvalidColor},
	})

	human.RegisterFormatFunc(func(t instance.ServerLocation) (string, error) {
		z, err := scw.ParseZone(t.ZoneID)

		return string(z), err
	})

	human.RegisterFormatFunc(func(t instance.Bootscript) (string, error) {
		return t.Title, nil
	})

	human.RegisterFormatCellFunc(func(t map[string]*instance.VolumeServer) (string, error) {
		return strconv.Itoa(len(t)), nil
	})

	human.RegisterLayout(reflect.TypeFor[[]*instance.Server](), human.Layout{
		Sections: []human.Section{
			{
				Main: true, Fields: []human.Field{
					{Path: "ID"},
					{Path: "Name"},
					{Path: "CommercialType", Label: "Type"},
					{Path: "State"},
					{Path: "Zone"},
					{Path: "PublicIP.Address", Label: "Public IP"},
					{Path: "PrivateIP"},
					{Path: "Tags"},
					{Path: "Image.Name"},
					{Path: "RoutedIPEnabled"},
					{Path: "PlacementGroup"},
					{Path: "ModificationDate"},
					{Path: "CreationDate"},
					{Path: "Volumes"},
					{Path: "Protected"},
					{Path: "SecurityGroup.Name"},
					{Path: "SecurityGroup.ID"},
					{Path: "StateDetail"},
					{Path: "Arch"},
					{Path: "Image.ID"},
					{Path: "Project", Label: "Project ID"},
				},
			},
		},
	})

	cmds.MustFind("instance").Groups = []string{"compute"}

	cmds.MustFind("instance", "server", "list").Override(serverListBuilder)
	cmds.MustFind("instance", "server", "update").Override(serverUpdateBuilder)
	cmds.MustFind("instance", "server", "get").Override(serverGetBuilder)

	cmds.Merge(core.NewCommands(
		serverBackupCommand(),
		serverCreateCommand(),
		serverDeleteCommand(),
		serverSSHCommand(),
		serverEnableRoutedIPCommand(),
		serverAttachIPCommand(),
		serverDetachIPCommand(),
		// Deprecated
		serverActionCommand(),
		serverStandbyCommand(),
		serverTerminateCommand(),
	))

	if cmdConsole := serverConsoleCommand(); cmdConsole != nil {
		cmds.Add(cmdConsole)
	}

	//
	// Server-Type
	//
	cmds.MustFind("instance", "server-type", "get").Override(serverTypeGetBuilder)

	//
	// IP
	//

	human.RegisterLayout(reflect.TypeFor[instance.CreateIPResponse](), human.Layout{
		Sections: []human.Section{
			{Main: true, Path: "IP"},
		},
	})

	cmds.MustFind("instance", "ip", "create").Override(ipCreateBuilder)
	cmds.MustFind("instance", "ip", "list").Override(ipListBuilder)
	cmds.Merge(core.NewCommands(
		ipAttachCommand(),
		ipDetachCommand(),
	))

	//
	// Image
	//
	human.RegisterLayout(reflect.TypeFor[instance.CreateImageResponse](), human.Layout{
		Sections: []human.Section{
			{Main: true, Path: "Image"},
		},
	})
	human.RegisterEnumFormat(human.EnumFormats[instance.ImageState]{
		instance.ImageStateCreating:  {Color: human.TransitionColor},
		instance.ImageStateAvailable: {Color: human.ValidColor},
		instance.ImageStateError:     {Color: human.InvalidColor},
	})

	human.RegisterFormatFunc(func(volumes []*instance.VolumeSummary) (string, error) {
		sizes := make([]scw.Size, 0, len(volumes))
		for _, volume := range volumes {
			if volume != nil {
				sizes = append(sizes, volume.Size)
			}
		}

		return human.Format(sizes)
	})

	human.RegisterLayout(reflect.TypeFor[[]*imageListItem](), human.Layout{
		Sections: []human.Section{
			{Main: true, Fields: []human.Field{
				{Path: "ID"},
				{Path: "Name"},
				{Path: "State"},
				{Path: "Zone"},
				{Path: "Volumes"},
				{Path: "ServerName"},
				{Path: "ServerID"},
				{Path: "Arch"},
				{Path: "Organization", Label: "Organization ID"},
				{Path: "Project", Label: "Project ID"},
				{Path: "CreationDate"},
				{Path: "ModificationDate"},
			}},
		},
	})

	cmds.MustFind("instance", "image", "create").Override(imageCreateBuilder)
	cmds.MustFind("instance", "image", "list").Override(imageListBuilder)
	cmds.MustFind("instance", "image", "delete").Override(imageDeleteBuilder)
	cmds.Merge(core.NewCommands(
		imageWaitCommand(),
	))

	//
	// Security Group Rule
	//
	human.RegisterEnumFormat(human.EnumFormats[instance.SecurityGroupRuleAction]{
		instance.SecurityGroupRuleActionDrop:   {Color: human.InvalidColor},
		instance.SecurityGroupRuleActionAccept: {Color: human.ValidColor},
	})
	human.RegisterLayout(
		reflect.TypeFor[instance.CreateSecurityGroupRuleResponse](),
		human.Layout{
			Sections: []human.Section{
				{Main: true, Path: "Rule"},
			},
		})

	//
	// Builders
	//

	cmds.MustFind("instance", "security-group", "list-default-rules").
		Override(securityGroupListDefaultRulesBuilder)
	cmds.MustFind("instance", "security-group", "list-rules").
		Override(securityGroupListRulesBuilder)
	cmds.MustFind("instance", "security-group", "create-rule").
		Override(securityGroupCreateRuleBuilder)
	cmds.MustFind("instance", "security-group", "delete-rule").
		Override(securityGroupDeleteRuleBuilder)
	cmds.MustFind("instance", "security-group", "get-rule").
		Override(securityGroupGetRuleBuilder)

	//
	// Placement Group
	//

	cmds.MustFind("instance", "placement-group", "set").Override(placementGroupSetBuilder)
	cmds.MustFind("instance", "placement-group", "set-servers").
		Override(placementGroupSetServersBuilder)
	cmds.MustFind("instance", "placement-group", "get-servers").
		Override(placementGroupGetServersBuilder)
	cmds.MustFind("instance", "placement-group", "update-servers").
		Override(placementGroupUpdateServersBuilder)

	//
	// Private NICs
	//
	human.RegisterEnumFormat(human.EnumFormats[instance.PrivateNICState]{
		instance.PrivateNICStateAvailable:    {Color: human.ValidColor},
		instance.PrivateNICStateSyncing:      {Color: human.TransitionColor},
		instance.PrivateNICStateSyncingError: {Color: human.InvalidColor},
	})

	deprecatePrivateNicCommand(cmds.MustFind("instance", "private-nic"))
	deprecatePrivateNicCommand(cmds.MustFind("instance", "private-nic", "create"))
	deprecatePrivateNicCommand(cmds.MustFind("instance", "private-nic", "list"))
	deprecatePrivateNicCommand(cmds.MustFind("instance", "private-nic", "update"))
	deprecatePrivateNicCommand(cmds.MustFind("instance", "private-nic", "delete"))
	cmds.MustFind("instance", "private-nic", "get").Override(privateNicGetBuilder)

	// SSH Utilities

	cmds.Merge(core.NewCommands(
		instanceSSH(),
		sshAddKeyCommand(),
		sshConfigInstallCommand(),
		sshFetchKeysCommand(),
		sshListKeysCommand(),
		sshRemoveKeyCommand(),
		instanceServerGetRdpPassword(),
	))

	// Web URLs (--web)

	addWebUrls(cmds)

	cmds.Merge(core.NewCommands(serverCockpitCommand()))

	return cmds
}
