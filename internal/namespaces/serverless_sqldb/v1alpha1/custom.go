package serverless_sqldb

import (
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	serverless_sqldb "github.com/scaleway/scaleway-sdk-go/api/serverless_sqldb/v1alpha1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("sdb-sql").Groups = []string{"database"}

	human.RegisterEnumFormat(human.EnumFormats[serverless_sqldb.DatabaseStatus]{
		serverless_sqldb.DatabaseStatusUnknownStatus: {Color: human.UnknownColor},
		serverless_sqldb.DatabaseStatusError:         {Color: human.InvalidColor},
		serverless_sqldb.DatabaseStatusCreating:      {Color: human.TransitionColor},
		serverless_sqldb.DatabaseStatusReady:         {Color: human.ValidColor},
		serverless_sqldb.DatabaseStatusDeleting:      {Color: human.TransitionColor},
		serverless_sqldb.DatabaseStatusRestoring:     {Color: human.TransitionColor},
		serverless_sqldb.DatabaseStatusLocked:        {Color: human.InvalidColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[serverless_sqldb.DatabaseBackupStatus]{
		serverless_sqldb.DatabaseBackupStatusUnknownStatus: {Color: human.UnknownColor},
		serverless_sqldb.DatabaseBackupStatusError:         {Color: human.InvalidColor},
		serverless_sqldb.DatabaseBackupStatusReady:         {Color: human.ValidColor},
		serverless_sqldb.DatabaseBackupStatusLocked:        {Color: human.InvalidColor},
	})

	return cmds
}
