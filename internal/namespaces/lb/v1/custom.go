package lb

import (
	"reflect"

	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-cli/v2/internal/terminal"
	"github.com/scaleway/scaleway-sdk-go/api/lb/v1"
)

const (
	warningKapsuleTaggedMessage = "This resource is auto managed by Kapsule, all your modifications will be overwritten."
	kapsuleTag                  = "kapsule"
)

func warningKapsuleTaggedMessageView() string {
	return terminal.Style("Warning: ", color.Bold, human.InvalidColor) + warningKapsuleTaggedMessage
}

func GetCommands() *core.Commands {
	human.RegisterEnumFormat(human.EnumFormats[lb.LBTypeStock]{
		lb.LBTypeStockLowStock:   {Color: human.LowColor, Value: "low stock"},
		lb.LBTypeStockAvailable:  {Color: human.ValidColor, Value: "available"},
		lb.LBTypeStockOutOfStock: {Color: human.InvalidColor, Value: "out of stock"},
	})

	human.RegisterEnumFormat(human.EnumFormats[lb.LBStatus]{
		lb.LBStatusError:     {Color: human.InvalidColor, Value: "error"},
		lb.LBStatusLocked:    {Color: human.InvalidColor, Value: "locked"},
		lb.LBStatusMigrating: {Color: human.TransitionColor, Value: "migrating"},
		lb.LBStatusPending:   {Color: human.TransitionColor, Value: "pending"},
		lb.LBStatusReady:     {Color: human.ValidColor, Value: "ready"},
		lb.LBStatusStopped:   {Color: human.UnknownColor, Value: "stopped"},
		lb.LBStatusUnknown:   {Color: human.UnknownColor, Value: "unknown"},
	})

	human.RegisterEnumFormat(human.EnumFormats[lb.CertificateStatus]{
		lb.CertificateStatusError:   {Color: human.InvalidColor, Value: "error"},
		lb.CertificateStatusPending: {Color: human.TransitionColor, Value: "pending"},
		lb.CertificateStatusReady:   {Color: human.ValidColor, Value: "ready"},
	})

	human.RegisterEnumFormat(human.EnumFormats[lb.ACLActionType]{
		lb.ACLActionTypeAllow:    {Color: human.ValidColor, Value: "allow"},
		lb.ACLActionTypeDeny:     {Color: human.InvalidColor, Value: "deny"},
		lb.ACLActionTypeRedirect: {Value: "redirect"},
	})

	human.RegisterEnumFormat(human.EnumFormats[lb.BackendServerStatsHealthCheckStatus]{
		lb.BackendServerStatsHealthCheckStatusPassed: {
			Color: human.ValidColor,
			Value: "passed",
		},
		lb.BackendServerStatsHealthCheckStatusFailed: {
			Color: human.InvalidColor,
			Value: "failed",
		},
		lb.BackendServerStatsHealthCheckStatusUnknown: {
			Color: human.UnknownColor,
			Value: "unknown",
		},
		lb.BackendServerStatsHealthCheckStatusNeutral: {
			Color: human.UnknownColor,
			Value: "neutral",
		},
		lb.BackendServerStatsHealthCheckStatusCondpass: {
			Color: human.TransitionColor,
			Value: "condition passed",
		},
	})
	human.RegisterEnumFormat(human.EnumFormats[lb.BackendServerStatsServerState]{
		lb.BackendServerStatsServerStateStopped: {
			Color: human.InvalidColor,
			Value: "stopped",
		},
		lb.BackendServerStatsServerStateStarting: {
			Color: human.TransitionColor,
			Value: "starting",
		},
		lb.BackendServerStatsServerStateRunning: {
			Color: human.ValidColor,
			Value: "running",
		},
		lb.BackendServerStatsServerStateStopping: {
			Color: human.TransitionColor,
			Value: "stopping",
		},
	})

	human.RegisterLayout(reflect.TypeFor[lb.LB](), human.Layout{
		Sections: []human.Section{
			{Path: "IP", Title: "IPs"},
			{Path: "Instances", Title: "LB Instances"},
		},
	})
	human.RegisterLayout(reflect.TypeFor[lb.Backend](), human.Layout{
		Sections: []human.Section{
			{Path: "HealthCheck"},
			{Path: "Pool"},
			{Path: "LB"},
			{Path: "LB.IP", Title: "IPs"},
			{Path: "LB.Instances", Title: "LB Instances"},
		},
	})
	human.RegisterLayout(reflect.TypeFor[lb.Frontend](), human.Layout{
		Sections: []human.Section{
			{Path: "LB"},
			{Path: "LB.IP", Title: "IPs"},
			{Path: "LB.Instances", Title: "LB Instances"},
			{Path: "Backend"},
			{Path: "Backend.HealthCheck", Title: "Health Check"},
			{Path: "Backend.Pool", Title: "Pool"},
			{Path: "Backend.LB", Title: "Lb"},
			{Path: "Backend.LB.IP", Title: "IPs"},
			{Path: "Backend.LB.Instances", Title: "LB Instances"},
		},
	})
	human.RegisterLayout(reflect.TypeFor[lb.Certificate](), human.Layout{
		Sections: []human.Section{
			{Path: "LB"},
		},
	})
	human.RegisterLayout(reflect.TypeFor[lb.ACL](), human.Layout{
		Sections: []human.Section{
			{Path: "Frontend"},
		},
	})
	human.RegisterLayout(reflect.TypeFor[[]*lb.LB](), human.Layout{
		Sections: []human.Section{{
			Path: "", Main: true,
			Fields: []human.Field{
				{Path: "ID"},
				{Path: "Name"},
				{Path: "Description"},
				{Path: "Status"},
				{Path: "Instances"},
				{Path: "OrganizationID"},
				{Path: "ProjectID"},
				{Path: "IP"},
				{Path: "IpamIPs"},
				{Path: "Tags"},
				{Path: "FrontendCount"},
				{Path: "BackendCount"},
				{Path: "Type"},
				{Path: "SslCompatibilityLevel"},
				{Path: "CreatedAt"},
				{Path: "UpdatedAt"},
				{Path: "PrivateNetworkCount"},
				{Path: "RouteCount"},
				{Path: "Region"},
				{Path: "Zone"},
				{Path: "Srn"},
			},
		}},
	})
	human.RegisterLayout(reflect.TypeFor[[]*lb.PrivateNetwork](), human.Layout{
		Sections: []human.Section{{
			Path: "", Main: true,
			Fields: []human.Field{
				{Path: "IpamIDs"},
				{Path: "DHCPConfig.IPID"},
				{Path: "StaticConfig.IPAddress"},
				{Path: "PrivateNetworkID"},
				{Path: "Status"},
				{Path: "CreatedAt"},
				{Path: "UpdatedAt"},
			},
		}},
	})

	cmds := GetGeneratedCommands()

	cmds.MustFind("lb").Groups = []string{"network"}

	cmds.Add(
		lbWaitCommand(),
	)

	cmds.MustFind("lb", "lb", "create").Override(lbCreateBuilder)
	cmds.MustFind("lb", "lb", "get").Override(lbGetBuilder)
	cmds.MustFind("lb", "lb", "migrate").Override(lbMigrateBuilder)
	cmds.MustFind("lb", "lb", "update").Override(lbUpdateBuilder)
	cmds.MustFind("lb", "lb", "delete").Override(lbDeleteBuilder)
	cmds.MustFind("lb", "lb", "get-stats").Override(lbGetStatsBuilder)

	cmds.MustFind("lb", "backend", "get").Override(backendGetBuilder)
	cmds.MustFind("lb", "backend", "create").Override(backendCreateBuilder)
	cmds.MustFind("lb", "backend", "update").Override(backendUpdateBuilder)
	cmds.MustFind("lb", "backend", "delete").Override(backendDeleteBuilder)
	cmds.MustFind("lb", "backend", "add-servers").Override(backendAddServersBuilder)
	cmds.MustFind("lb", "backend", "remove-servers").Override(backendRemoveServersBuilder)
	cmds.MustFind("lb", "backend", "set-servers").Override(backendSetServersBuilder)
	cmds.MustFind("lb", "backend", "update-healthcheck").Override(backendUpdateHealthcheckBuilder)

	cmds.MustFind("lb", "frontend", "get").Override(frontendGetBuilder)
	cmds.MustFind("lb", "frontend", "create").Override(frontendCreateBuilder)
	cmds.MustFind("lb", "frontend", "update").Override(frontendUpdateBuilder)
	cmds.MustFind("lb", "frontend", "delete").Override(frontendDeleteBuilder)

	cmds.MustFind("lb", "acl", "get").Override(ACLGetBuilder)
	cmds.MustFind("lb", "acl", "create").Override(ACLCreateBuilder)
	cmds.MustFind("lb", "acl", "update").Override(ACLUpdateBuilder)
	cmds.MustFind("lb", "acl", "delete").Override(ACLDeleteBuilder)

	cmds.MustFind("lb", "certificate", "get").Override(certificateGetBuilder)
	cmds.MustFind("lb", "certificate", "create").Override(certificateCreateBuilder)
	cmds.MustFind("lb", "certificate", "update").Override(certificateUpdateBuilder)
	cmds.MustFind("lb", "certificate", "delete").Override(certificateDeleteBuilder)

	cmds.Merge(core.NewCommands(loadBalancerCockpitCommand()))

	return cmds
}
