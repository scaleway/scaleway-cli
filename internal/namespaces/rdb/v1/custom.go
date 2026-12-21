package rdb

import (
	"fmt"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/rdb/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("rdb").Groups = []string{"database"}

	human.RegisterEnumFormat(human.EnumFormats[rdb.ACLRuleAction]{
		rdb.ACLRuleActionAllow: {Color: human.ValidColor, Value: "allow"},
		rdb.ACLRuleActionDeny:  {Color: human.InvalidColor, Value: "deny"},
	})

	human.RegisterEnumFormat(human.EnumFormats[rdb.DatabaseBackupStatus]{
		rdb.DatabaseBackupStatusUnknown: {Color: human.UnknownColor, Value: "unknown"},
		rdb.DatabaseBackupStatusCreating: {
			Color: human.TransitionColor,
			Value: "creating",
		},
		rdb.DatabaseBackupStatusReady: {Color: human.ValidColor, Value: "ready"},
		rdb.DatabaseBackupStatusRestoring: {
			Color: human.TransitionColor,
			Value: "restoring",
		},
		rdb.DatabaseBackupStatusDeleting: {
			Color: human.TransitionColor,
			Value: "deleting",
		},
		rdb.DatabaseBackupStatusError: {Color: human.InvalidColor, Value: "error"},
		rdb.DatabaseBackupStatusExporting: {
			Color: human.TransitionColor,
			Value: "exporting",
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[rdb.InstanceStatus]{
		rdb.InstanceStatusUnknown: {Color: human.UnknownColor, Value: "unknown"},
		rdb.InstanceStatusReady:   {Color: human.ValidColor, Value: "ready"},
		rdb.InstanceStatusProvisioning: {
			Color: human.TransitionColor,
			Value: "provisioning",
		},
		rdb.InstanceStatusConfiguring: {
			Color: human.TransitionColor,
			Value: "configuring",
		},
		rdb.InstanceStatusDeleting: {Color: human.TransitionColor, Value: "deleting"},
		rdb.InstanceStatusError:    {Color: human.InvalidColor, Value: "error"},
		rdb.InstanceStatusAutohealing: {
			Color: human.TransitionColor,
			Value: "auto-healing",
		},
		rdb.InstanceStatusLocked: {Color: human.InvalidColor, Value: "locked"},
		rdb.InstanceStatusInitializing: {
			Color: human.TransitionColor,
			Value: "initialized",
		},
		rdb.InstanceStatusDiskFull:  {Color: human.InvalidColor, Value: "disk_full"},
		rdb.InstanceStatusBackuping: {Color: human.TransitionColor, Value: "backuping"},
	})

	human.RegisterEnumFormat(human.EnumFormats[rdb.InstanceLogStatus]{
		rdb.InstanceLogStatusUnknown:  {Color: human.UnknownColor, Value: "unknown"},
		rdb.InstanceLogStatusReady:    {Color: human.ValidColor, Value: "ready"},
		rdb.InstanceLogStatusCreating: {Color: human.TransitionColor, Value: "creating"},
		rdb.InstanceLogStatusError:    {Color: human.InvalidColor, Value: "error"},
	})

	human.RegisterEnumFormat(human.EnumFormats[rdb.NodeTypeStock]{
		rdb.NodeTypeStockAvailable:  {Color: human.ValidColor, Value: "available"},
		rdb.NodeTypeStockUnknown:    {Color: human.UnknownColor, Value: "unknown"},
		rdb.NodeTypeStockLowStock:   {Color: human.LowColor, Value: "low stock"},
		rdb.NodeTypeStockOutOfStock: {Color: human.InvalidColor, Value: "out of stock"},
	})

	human.RegisterLayout(reflect.TypeFor[CustomACLResult](), human.Layout{
		Sections: []human.Section{
			{Main: true, Path: "Success"},
			{Path: "Rules"},
		},
	})

	rdbInstanceSections := []human.Section{
		{Path: "Endpoint"},
		{Path: "Volume"},
		{Path: "BackupSchedule"},
		{Path: "Settings"},
	}

	human.RegisterLayout(
		reflect.TypeFor[rdb.Instance](),
		human.Layout{Sections: rdbInstanceSections},
	)

	human.RegisterLayout(
		reflect.TypeFor[InstanceView](),
		human.Layout{Sections: rdbInstanceSections},
	)

	human.RegisterLayout(reflect.TypeFor[CreateInstanceResult](), human.Layout{
		Sections: []human.Section{
			{Path: "Endpoint"},
			{Path: "Volume"},
			{Path: "BackupSchedule"},
			{Path: "Settings"},
			{Path: "Password"},
		},
	})

	human.RegisterLayout(reflect.TypeFor[rdbEndpointCustomResult](), human.Layout{
		Sections: []human.Section{
			{Main: true, Path: "Success"},
			{Path: "Endpoints", Fields: []human.Field{
				{Path: "ID"},
				{Path: "IP"},
				{Path: "Port"},
				{Path: "Name"},
				{Path: "Hostname"},
			}},
		},
	})

	human.RegisterLayout(reflect.TypeFor[[]*rdb.Endpoint](), human.Layout{
		Sections: []human.Section{
			{Main: true, Fields: []human.Field{
				{Path: "ID"},
				{Path: "IP"},
				{Path: "Port"},
				{Path: "Name"},
				{Path: "Hostname"},
			}},
		},
	})

	human.RegisterFormatFunc(func(r backupDownloadResult) (string, error) {
		size, err := human.Format(r.Size)
		if err != nil {
			return "", err
		}

		return fmt.Sprintf(
			"Backup downloaded to %s successfully (%s written)",
			r.FileName,
			size,
		), nil
	})

	// Cell-only rendering for the list's BACKUP SCHEDULE column; get/create
	// substitute a display view instead.
	human.RegisterFormatCellFunc(func(s rdb.BackupSchedule) (string, error) {
		if s.Disabled {
			return "Disabled", nil
		}

		return "Enabled", nil
	})

	cmds.Merge(core.NewCommands(
		rdbConfigRoot(),
		rdbConfigGetCommand(),
		aclEditCommand(),
		backupDownloadCommand(),
		backupPruneCommand(),
		backupWaitCommand(),
		databaseGetURLCommand(),
		endpointListCommand(),
		engineSettingsCommand(),
		instanceConnectCommand(),
		instanceWaitCommand(),
		userGetURLCommand(),
		instanceEditSettingsCommand(),
	))
	cmds.MustFind("rdb", "acl", "add").Override(aclAddBuilder)
	cmds.MustFind("rdb", "acl", "delete").Override(aclDeleteBuilder)
	cmds.MustFind("rdb", "acl", "set").Override(aclSetBuilder)

	cmds.MustFind("rdb", "backup", "create").Override(backupCreateBuilder)
	cmds.MustFind("rdb", "backup", "export").Override(backupExportBuilder)
	cmds.MustFind("rdb", "backup", "list").Override(backupListBuilder)
	cmds.MustFind("rdb", "backup", "restore").Override(backupRestoreBuilder)

	cmds.MustFind("rdb", "endpoint", "create").Override(endpointCreateBuilder)
	cmds.MustFind("rdb", "endpoint", "delete").Override(endpointDeleteBuilder)
	cmds.MustFind("rdb", "endpoint", "get").Override(endpointGetBuilder)

	cmds.MustFind("rdb", "engine", "list").Override(engineListBuilder)

	cmds.MustFind("rdb", "instance", "create").Override(instanceCreateBuilder)
	cmds.MustFind("rdb", "instance", "clone").Override(instanceCloneBuilder)
	cmds.MustFind("rdb", "instance", "delete").Override(instanceDeleteBuilder)
	cmds.MustFind("rdb", "instance", "get").Override(instanceGetBuilder)
	cmds.MustFind("rdb", "instance", "update").Override(instanceUpdateBuilder)
	cmds.MustFind("rdb", "instance", "upgrade").Override(instanceUpgradeBuilder)

	// Make database create idempotent
	cmds.MustFind("rdb", "database", "create").Override(databaseCreateBuilder)

	cmds.MustFind("rdb", "user", "create").Override(userCreateBuilder)
	cmds.MustFind("rdb", "user", "list").Override(userListBuilder)

	cmds.MustFind("rdb", "log", "prepare").Override(logPrepareBuilder)
	cmds.Merge(core.NewCommands(
		logDownloadCommand(),
		instanceCockpitCommand(),
	))

	return cmds
}
