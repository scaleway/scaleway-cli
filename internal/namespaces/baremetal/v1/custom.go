package baremetal

import (
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	baremetalV3 "github.com/scaleway/scaleway-cli/v2/internal/namespaces/baremetal/v3"
	"github.com/scaleway/scaleway-sdk-go/api/baremetal/v1"
)

func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("baremetal").Groups = []string{"baremetal"}

	cmds.Merge(core.NewCommands(
		serverWaitCommand(),
		serverAddFlexibleIP(),
	))

	human.RegisterEnumFormat(human.EnumFormats[baremetal.OfferStock]{
		baremetal.OfferStockEmpty:     {Color: human.InvalidColor, Value: "empty"},
		baremetal.OfferStockLow:       {Color: human.LowColor, Value: "low"},
		baremetal.OfferStockAvailable: {Color: human.ValidColor, Value: "available"},
	})

	human.RegisterEnumFormat(human.EnumFormats[baremetal.ServerPingStatus]{
		baremetal.ServerPingStatusPingStatusDown: {
			Color: human.InvalidColor,
			Value: "down",
		},
		baremetal.ServerPingStatusPingStatusUp: {
			Color: human.ValidColor,
			Value: "up",
		},
		baremetal.ServerPingStatusPingStatusUnknown: {
			Color: human.UnknownColor,
			Value: "unknown",
		},
	})

	human.RegisterLayout(reflect.TypeFor[OfferView](), human.Layout{
		Sections: []human.Section{
			{Path: "Disks"},
			{Path: "CPUs", Title: "CPUs"},
			{Path: "Memories"},
			{Path: "Options", Fields: []human.Field{
				{Path: "ID"},
				{Path: "Name"},
				{Path: "Enabled"},
				{Path: "SubscriptionPeriod"},
				{Path: "Price"},
				{Path: "Manageable"},
				{Path: "OsID"},
				{Path: "Type"},
			}},
			{Path: "Bandwidth"},
			{Path: "PrivateBandwidth"},
		},
	})

	human.RegisterLayout(reflect.TypeFor[baremetal.Server](), human.Layout{
		Sections: []human.Section{
			{Path: "IPs", Title: "IPs"},
			{Path: "Options", Fields: []human.Field{
				{Path: "ID"},
				{Path: "Name"},
				{Path: "Status"},
				{Path: "Manageable"},
				{Path: "ExpiresAt"},
				{Path: "Type"},
			}},
			{Path: "Install", Omittable: true},
		},
	})

	cmds.MustFind("baremetal", "server", "create").Override(serverCreateBuilder)
	cmds.MustFind("baremetal", "server", "install").Override(serverInstallBuilder)
	cmds.MustFind("baremetal", "server", "delete").Override(serverDeleteBuilder)
	cmds.MustFind("baremetal", "server", "list").Override(serverListBuilder)

	// Action commands
	cmds.MustFind("baremetal", "server", "start").Override(serverStartBuilder)
	cmds.MustFind("baremetal", "server", "stop").Override(serverStopBuilder)
	cmds.MustFind("baremetal", "server", "reboot").Override(serverRebootBuilder)
	cmds.MustFind("baremetal", "offer", "list").Override(serverOfferListBuilder)
	cmds.MustFind("baremetal", "offer", "get").Override(serverOfferGetBuilder)

	cmds.MergeAll(baremetalV3.GetCommands())

	return cmds
}
