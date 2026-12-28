package instance

import (
	"fmt"
	"reflect"
	"strconv"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	instance "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
)

// GetCommands returns instance commands.
//
// This function:
// - Gets the generated commands
// - Register handwritten marshalers
// - Apply handwritten overrides (of Command.Run and Command.View)
// - Merge handwritten commands
func GetCommands() *core.Commands {
	cmds := core.NewCommands(
		instancePlacementGroup(),
		instancePrivateNetworkInterface(),
		instanceSecurityGroup(),
		instanceServerType(),
		instanceSnapshot(),
		instanceTemplate(),
		instanceUserData(),
		instanceVolumeType(),
		instanceVolume(),
		instancePlacementGroupList(),
		instancePlacementGroupCreate(),
		instancePlacementGroupGet(),
		instancePlacementGroupUpdate(),
		instancePlacementGroupDelete(),
		instancePrivateNetworkInterfaceList(),
		instancePrivateNetworkInterfaceCreate(),
		instancePrivateNetworkInterfaceGet(),
		instancePrivateNetworkInterfaceUpdate(),
		instancePrivateNetworkInterfaceDelete(),
		instanceSecurityGroupList(),
		instanceSecurityGroupCreate(),
		instanceSecurityGroupGet(),
		instanceSecurityGroupUpdate(),
		instanceSecurityGroupDelete(),
		instanceSecurityGroupAddRules(),
		instanceSecurityGroupSetRules(),
		instanceSecurityGroupUpdateRule(),
		instanceSecurityGroupDeleteRules(),
		instanceServerStart(),
		instanceServerReboot(),
		instanceServerPause(),
		instanceServerStop(),
		instanceServerStopAndDelete(),
		instanceServerStartSpot(),
		instanceServerGetCompatibleTypes(),
		instanceServerTypeList(),
		instanceSnapshotList(),
		instanceSnapshotCreate(),
		instanceSnapshotGet(),
		instanceSnapshotUpdate(),
		instanceSnapshotDelete(),
		instanceSnapshotImportFromObjectStorage(),
		instanceSnapshotExportToObjectStorage(),
		instanceTemplateList(),
		instanceTemplateCreate(),
		instanceTemplateGet(),
		instanceTemplateUpdate(),
		instanceTemplateDelete(),
		instanceTemplateListUserDataKeys(),
		instanceTemplateGetUserData(),
		instanceTemplateSetUserData(),
		instanceTemplateDeleteUserData(),
		instanceTemplateGetCloudInit(),
		instanceTemplateSetCloudInit(),
		instanceTemplateCheck(),
		instanceTemplateCreateServer(),
		instanceUserDataList(),
		instanceUserDataSet(),
		instanceUserDataGet(),
		instanceUserDataDelete(),
		instanceUserDataGetCloudInit(),
		instanceUserDataSetCloudInit(),
		instanceVolumeTypeList(),
		instanceVolumeList(),
		instanceVolumeCreate(),
		instanceVolumeGet(),
		instanceVolumeUpdate(),
		instanceVolumeDelete(),
	)

	//
	// Placement Group
	//

	cmds.MustFind("instance", "placement-group", "create").Override(placementGroupCreateBuilder)
	cmds.MustFind("instance", "placement-group", "get").Override(placementGroupGetBuilder)
	cmds.MustFind("instance", "placement-group", "list").Override(placementGroupListBuilder)

	//
	// Private Network Interfaces
	//

	cmds.MustFind("instance", "private-network-interface", "create").
		Override(privateNetworkInterfaceCreateBuilder)
	cmds.MustFind("instance", "private-network-interface", "get").
		Override(privateNetworkInterfaceGetBuilder)
	cmds.MustFind("instance", "private-network-interface", "list").
		Override(privateNetworkInterfaceListBuilder)
	cmds.MustFind("instance", "private-network-interface", "update").
		Override(privateNetworkInterfaceUpdateBuilder)
	cmds.MustFind("instance", "private-network-interface", "delete").
		Override(privateNetworkInterfaceDeleteBuilder)

	human.RegisterEnumFormat(human.EnumFormats[instance.PrivateNetworkInterfaceStatus]{
		instance.PrivateNetworkInterfaceStatusAttaching:     {Color: human.TransitionColor},
		instance.PrivateNetworkInterfaceStatusAvailable:     {Color: human.ValidColor},
		instance.PrivateNetworkInterfaceStatusDetaching:     {Color: human.TransitionColor},
		instance.PrivateNetworkInterfaceStatusSyncing:       {Color: human.TransitionColor},
		instance.PrivateNetworkInterfaceStatusUnknownStatus: {Color: human.UnknownColor},
	})

	//
	// Security Group
	//

	cmds.MustFind("instance", "security-group", "create").Override(securityGroupCreateBuilder)
	cmds.MustFind("instance", "security-group", "get").Override(securityGroupGetBuilder)
	cmds.MustFind("instance", "security-group", "list").Override(securityGroupListBuilder)
	cmds.MustFind("instance", "security-group", "update").Override(securityGroupUpdateBuilder)
	cmds.MustFind("instance", "security-group", "delete").Override(securityGroupDeleteBuilder)
	cmds.MustFind("instance", "security-group", "add-rules").Override(securityGroupAddRulesBuilder)
	cmds.MustFind("instance", "security-group", "set-rules").Override(securityGroupSetRulesBuilder)

	cmds.Merge(core.NewCommands(
		securityGroupClearCommand(),
		securityGroupEditCommand(),
	))

	human.RegisterEnumFormat(human.EnumFormats[instance.SecurityGroupAction]{
		instance.SecurityGroupActionDrop:   {Color: human.InvalidColor},
		instance.SecurityGroupActionAccept: {Color: human.ValidColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[instance.SecurityGroupRuleAction]{
		instance.SecurityGroupRuleActionDrop:   {Color: human.InvalidColor},
		instance.SecurityGroupRuleActionAccept: {Color: human.ValidColor},
	})

	securityGroupRuleFields := []human.Field{
		{Path: "ID"},
		{Path: "Protocol"},
		{Path: "Direction"},
		{Path: "Action"},
		{Path: "SourceIPRange"},
		{Path: "SourcePorts"},
		{Path: "DestinationIPRange", Label: "Dest IP Range"},
		{Path: "DestinationPorts", Label: "Dest Ports"},
	}
	human.RegisterLayout(reflect.TypeFor[instance.SecurityGroup](), human.Layout{
		Sections: []human.Section{
			{Path: "Tags"},
			{Path: "Rules", Fields: securityGroupRuleFields},
			{Path: "DefaultRules", Fields: securityGroupRuleFields},
		},
	})

	human.RegisterFormatFunc(func(r instance.SecurityGroupRulePortRange) (string, error) {
		if r.Start == SecurityGroupRulePortMin && r.End == SecurityGroupRulePortMax {
			return "ALL", nil
		}

		if r.Start == r.End {
			return strconv.Itoa(int(r.Start)), nil
		}

		return fmt.Sprintf("%d-%d", r.Start, r.End), nil
	})

	//
	// Server
	//

	human.RegisterLayout(reflect.TypeFor[instance.Server](), human.Layout{
		Sections: []human.Section{
			{Path: "Volumes"},
			{Path: "PublicNetworkInterface"},
			{
				Path:      "PrivateNetworkInterfaces",
				Omittable: true,
			},
			{Path: "Filesystems", Title: "Server Filesystems", Omittable: true},
			{Path: "Tags", Omittable: true},
			{Path: "RuntimeInfo"},
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[instance.ServerStatus]{
		instance.ServerStatusStarted:       {Color: human.ValidColor},
		instance.ServerStatusStarting:      {Color: human.TransitionColor},
		instance.ServerStatusStopping:      {Color: human.TransitionColor},
		instance.ServerStatusPausing:       {Color: human.TransitionColor},
		instance.ServerStatusRebooting:     {Color: human.TransitionColor},
		instance.ServerStatusLocked:        {Color: human.InvalidColor},
		instance.ServerStatusStopped:       {Color: human.UnknownColor},
		instance.ServerStatusPaused:        {Color: human.UnknownColor},
		instance.ServerStatusUnknownStatus: {Color: human.UnknownColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[instance.ServerPublicNetworkInterfaceStatus]{
		instance.ServerPublicNetworkInterfaceStatusAvailable:     {Color: human.ValidColor},
		instance.ServerPublicNetworkInterfaceStatusSyncing:       {Color: human.TransitionColor},
		instance.ServerPublicNetworkInterfaceStatusUnknownStatus: {Color: human.UnknownColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[instance.ServerPrivateNetworkInterfaceStatus]{
		instance.ServerPrivateNetworkInterfaceStatusAvailable:     {Color: human.ValidColor},
		instance.ServerPrivateNetworkInterfaceStatusAttaching:     {Color: human.TransitionColor},
		instance.ServerPrivateNetworkInterfaceStatusDetaching:     {Color: human.TransitionColor},
		instance.ServerPrivateNetworkInterfaceStatusSyncing:       {Color: human.TransitionColor},
		instance.ServerPrivateNetworkInterfaceStatusDeleting:      {Color: human.TransitionColor},
		instance.ServerPrivateNetworkInterfaceStatusDetachError:   {Color: human.InvalidColor},
		instance.ServerPrivateNetworkInterfaceStatusDeleteError:   {Color: human.InvalidColor},
		instance.ServerPrivateNetworkInterfaceStatusUnknownStatus: {Color: human.UnknownColor},
	})

	cmds.MustFind("instance", "server", "start").Override(serverStartBuilder)
	cmds.MustFind("instance", "server", "reboot").Override(serverRebootBuilder)
	cmds.MustFind("instance", "server", "pause").Override(serverPauseBuilder)
	cmds.MustFind("instance", "server", "stop").Override(serverStopBuilder)
	cmds.MustFind("instance", "server", "stop-and-delete").Override(serverStopAndDeleteBuilder)
	cmds.MustFind("instance", "server", "start-spot").Override(serverStartSpotBuilder)

	cmds.Merge(core.NewCommands(
		serverWaitCommand(),
	))

	//
	// Server-Type
	//

	human.RegisterEnumFormat(human.EnumFormats[instance.ServerTypeAvailability]{
		instance.ServerTypeAvailabilityAvailable:           {Color: human.ValidColor},
		instance.ServerTypeAvailabilityLowStock:            {Color: human.LowColor},
		instance.ServerTypeAvailabilityOutOfStock:          {Color: human.InvalidColor},
		instance.ServerTypeAvailabilityUnavailable:         {Color: human.InvalidColor},
		instance.ServerTypeAvailabilityUnknownAvailability: {Color: human.UnknownColor},
	})

	cmds.MustFind("instance", "server-type", "list").Override(serverTypeListBuilder)

	//
	// Get-Compatible-Types
	//

	human.RegisterLayout(reflect.TypeFor[customCompatibleTypesResponse](), human.Layout{
		Sections: []human.Section{
			{Main: true, Title: "Current Server Type", Path: "CurrentServerType"},
			{Path: "CompatibleServerTypes"},
		},
	})

	cmds.MustFind("instance", "server", "get-compatible-types").Override(getCompatibleTypesBuilder)

	//
	// Snapshot
	//
	cmds.MustFind("instance", "snapshot", "create").Override(snapshotCreateBuilder)
	cmds.MustFind("instance", "snapshot", "get").Override(snapshotGetBuilder)
	cmds.MustFind("instance", "snapshot", "list").Override(snapshotListBuilder)
	cmds.MustFind("instance", "snapshot", "update").Override(snapshotUpdateBuilder)
	cmds.MustFind("instance", "snapshot", "delete").Override(snapshotDeleteBuilder)
	cmds.MustFind("instance", "snapshot", "export-to-object-storage").
		Override(snapshotExportToObjectStorageBuilder)
	cmds.MustFind("instance", "snapshot", "import-from-object-storage").
		Override(snapshotImportToObjectStorageBuilder)
	cmds.Merge(core.NewCommands(
		snapshotWaitCommand(),
	))

	//
	// Templates
	//
	human.RegisterLayout(reflect.TypeFor[instance.Template](), human.Layout{
		Sections: []human.Section{
			{Path: "Tags", Omittable: true},
			{Path: "ServerTags", Omittable: true},
			{Path: "Volumes", Omittable: true},
			{Path: "PrivateNetworks", Omittable: true},
			{Path: "FilesystemIDs", Omittable: true, Title: "Filesystems"},
		},
	})

	cmds.MustFind("instance", "template", "create").Override(TemplateCreateBuilder)
	cmds.MustFind("instance", "template", "get").Override(TemplateGetBuilder)
	cmds.MustFind("instance", "template", "list").Override(TemplateListBuilder)
	cmds.MustFind("instance", "template", "update").Override(TemplateUpdateBuilder)
	cmds.MustFind("instance", "template", "delete").Override(TemplateDeleteBuilder)
	cmds.MustFind("instance", "template", "check").Override(TemplateCheckBuilder)
	cmds.MustFind("instance", "template", "create-server").Override(TemplateCreateServerBuilder)

	cmds.MustFind("instance", "template", "set-user-data").Override(TemplateSetUserDataBuilder)
	cmds.MustFind("instance", "template", "get-user-data").Override(TemplateGetUserDataBuilder)
	cmds.MustFind("instance", "template", "list-user-data-keys").
		Override(TemplateListUserDataKeysBuilder)
	cmds.MustFind("instance", "template", "delete-user-data").
		Override(TemplateDeleteUserDataBuilder)

	cmds.MustFind("instance", "template", "set-cloud-init").Override(TemplateSetCloudInitBuilder)
	cmds.MustFind("instance", "template", "get-cloud-init").Override(TemplateGetCloudInitBuilder)

	//
	// User Data
	//
	cmds.MustFind("instance", "user-data", "set").Override(userDataSetBuilder)
	cmds.MustFind("instance", "user-data", "get").Override(userDataGetBuilder)
	cmds.MustFind("instance", "user-data", "list").Override(userDataListBuilder)
	cmds.MustFind("instance", "user-data", "delete").Override(userDataDeleteBuilder)

	cmds.MustFind("instance", "user-data", "set-cloud-init").Override(userDataSetCloudInitBuilder)
	cmds.MustFind("instance", "user-data", "get-cloud-init").Override(userDataGetCloudInitBuilder)

	//
	// Volume
	//

	human.RegisterEnumFormat(human.EnumFormats[instance.VolumeStatus]{
		instance.VolumeStatusAvailable:     {Color: human.ValidColor},
		instance.VolumeStatusSnapshotting:  {Color: human.TransitionColor},
		instance.VolumeStatusAttaching:     {Color: human.TransitionColor},
		instance.VolumeStatusDetaching:     {Color: human.TransitionColor},
		instance.VolumeStatusCreating:      {Color: human.TransitionColor},
		instance.VolumeStatusMigrating:     {Color: human.TransitionColor},
		instance.VolumeStatusError:         {Color: human.InvalidColor},
		instance.VolumeStatusUnknownStatus: {Color: human.UnknownColor},
	})

	cmds.MustFind("instance", "volume", "create").Override(volumeCreateBuilder)
	cmds.MustFind("instance", "volume", "update").Override(volumeUpdateBuilder)
	cmds.MustFind("instance", "volume", "get").Override(volumeGetBuilder)
	cmds.MustFind("instance", "volume", "list").Override(volumeListBuilder)
	cmds.MustFind("instance", "volume", "delete").Override(volumeDeleteBuilder)
	cmds.Merge(core.NewCommands(
		volumeWaitCommand(),
	))

	//
	// Volume-Type
	//
	cmds.MustFind("instance", "volume-type", "list").Override(volumeTypeListBuilder)

	// Web URLs (--web)

	addWebUrls(cmds)

	return cmds
}
