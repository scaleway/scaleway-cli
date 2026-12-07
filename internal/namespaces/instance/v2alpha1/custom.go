package instance

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/core/human"
	instanceSDK "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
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
		instanceRoot(),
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
		instanceServer(),
		instanceServerList(),
		instanceServerCreate(),
		instanceServerGet(),
		instanceServerUpdate(),
		instanceServerDelete(),
		instanceServerAttachVolume(),
		instanceServerDetachVolume(),
		instanceServerAttachFilesystem(),
		instanceServerDetachFilesystem(),
		instanceServerAttachIP(),
		instanceServerDetachIP(),
		instanceServerSetDefaultIP(),
		instanceServerAttachPrivateNetworkInterface(),
		instanceServerDetachPrivateNetworkInterface(),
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
	human.RegisterMarshalerFunc(
		instanceSDK.PrivateNetworkInterfaceStatus(""),
		human.EnumMarshalFunc(privateNetworkInterfaceStateMarshalSpecs),
	)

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

	//
	// Security Group
	//
	human.RegisterMarshalerFunc(instanceSDK.SecurityGroup{}, securityGroupMarshalerFunc)
	human.RegisterMarshalerFunc([]*instanceSDK.SecurityGroupRule{}, securityGroupRulesMarshalerFunc)
	human.RegisterMarshalerFunc(
		instanceSDK.SecurityGroupRulePortRange{},
		securityGroupRulePortRangeMarshalerFunc,
	)
	human.RegisterMarshalerFunc(
		instanceSDK.SecurityGroupAction(""),
		human.EnumMarshalFunc(securityGroupActionMarshalSpecs),
	)
	human.RegisterMarshalerFunc(
		instanceSDK.SecurityGroupRuleAction(""),
		human.EnumMarshalFunc(securityGroupRuleActionMarshalSpecs),
	)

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

	//
	// Server
	//
	human.RegisterMarshalerFunc(instanceSDK.Server{}, serverMarshalerFunc)
	human.RegisterMarshalerFunc(
		instanceSDK.ServerStatus(""),
		human.EnumMarshalFunc(serverStatusMarshalSpecs),
	)
	human.RegisterMarshalerFunc(
		instanceSDK.ServerPublicNetworkInterfaceStatus(""),
		human.EnumMarshalFunc(serverPublicNetworkInterfaceStatusMarshalSpecs),
	)
	human.RegisterMarshalerFunc(
		instanceSDK.ServerPrivateNetworkInterfaceStatus(""),
		human.EnumMarshalFunc(serverPrivateNetworkInterfaceStatusMarshalSpecs),
	)

	cmds.MustFind("instance").Groups = []string{"compute"}

	cmds.MustFind("instance", "server", "create").Override(serverCreateBuilder)
	cmds.MustFind("instance", "server", "list").Override(serverListBuilder)
	cmds.MustFind("instance", "server", "get").Override(serverGetBuilder)
	cmds.MustFind("instance", "server", "update").Override(serverUpdateBuilder)
	cmds.MustFind("instance", "server", "delete").Override(serverDeleteBuilder)

	cmds.MustFind("instance", "server", "attach-ip").Override(serverAttachIPBuilder)
	cmds.MustFind("instance", "server", "detach-ip").Override(serverDetachIPBuilder)
	cmds.MustFind("instance", "server", "attach-volume").Override(serverAttachVolumeBuilder)
	cmds.MustFind("instance", "server", "detach-volume").Override(serverDetachVolumeBuilder)
	cmds.MustFind("instance", "server", "attach-filesystem").Override(serverAttachFilesystemBuilder)
	cmds.MustFind("instance", "server", "detach-filesystem").Override(serverDetachFilesystemBuilder)
	cmds.MustFind("instance", "server", "attach-private-network-interface").
		Override(serverAttachPrivateNetworkInterfaceBuilder)
	cmds.MustFind("instance", "server", "detach-private-network-interface").
		Override(serverDetachPrivateNetworkInterfaceBuilder)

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
	human.RegisterMarshalerFunc(
		instanceSDK.ServerTypeAvailability(""),
		human.EnumMarshalFunc(serverTypesAvailabilityMarshalSpecs),
	)
	human.RegisterMarshalerFunc([]*customServerType{}, serverTypesListMarshalerFunc)

	cmds.MustFind("instance", "server-type", "list").Override(serverTypeListBuilder)

	//
	// Get-Compatible-Types
	//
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
	human.RegisterMarshalerFunc(instanceSDK.Template{}, templateMarshalerFunc)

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
	human.RegisterMarshalerFunc(
		instanceSDK.VolumeStatus(""),
		human.EnumMarshalFunc(volumeStatusMarshalSpecs),
	)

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
