package k8s

import (
	"context"
	"errors"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	human "github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/k8s/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// GetCommands returns cluster commands.
//
// This function:
// - Gets the generated commands
// - Register handwritten marshalers
// - Apply handwritten overrides (of Command.Run)
func GetCommands() *core.Commands {
	cmds := GetGeneratedCommands()

	cmds.MustFind("k8s").Groups = []string{"container"}

	cmds.Merge(core.NewCommands(
		k8sExecCredentialCommand(),
		k8sKubeconfigCommand(),
		k8sKubeconfigGetCommand(),
		k8sKubeconfigInstallCommand(),
		k8sKubeconfigUninstallCommand(),
		clusterConnectCommand(),
		k8sClusterWaitCommand(),
		k8sNodeWaitCommand(),
		k8sPoolWaitCommand(),
		k8sPoolAddExternalNodeCommand(),
		k8sPoolSetTaintCommand(),
		k8sPoolRemoveTaintCommand(),
		k8sPoolSetStartupTaintCommand(),
		k8sPoolRemoveStartupTaintCommand(),
		k8sPoolSetLabelCommand(),
		k8sPoolRemoveLabelCommand(),
	))

	human.RegisterEnumFormat(human.EnumFormats[k8s.ClusterStatus]{
		k8s.ClusterStatusCreating:     {Color: human.TransitionColor},
		k8s.ClusterStatusReady:        {Color: human.ValidColor},
		k8s.ClusterStatusPoolRequired: {Color: human.InvalidColor},
		k8s.ClusterStatusLocked:       {Color: human.InvalidColor},
		k8s.ClusterStatusUpdating:     {Color: human.TransitionColor},
	})

	human.RegisterLayout(reflect.TypeFor[k8s.Cluster](), human.Layout{
		Sections: []human.Section{
			{Path: "AutoscalerConfig", Title: "Autoscaler configuration"},
			{Path: "AutoUpgrade", Title: "Auto-upgrade settings"},
			{Path: "OpenIDConnectConfig", Title: "Open ID Connect configuration"},
		},
	})

	human.RegisterLayout(reflect.TypeFor[k8s.ListClusterAvailableTypesResponse](), human.Layout{
		Sections: []human.Section{
			{Path: "ClusterTypes"},
		},
	})

	human.RegisterEnumFormat(human.EnumFormats[k8s.NodeStatus]{
		k8s.NodeStatusCreating:      {Color: human.TransitionColor},
		k8s.NodeStatusRebooting:     {Color: human.TransitionColor},
		k8s.NodeStatusReady:         {Color: human.ValidColor},
		k8s.NodeStatusNotReady:      {Color: human.LowColor},
		k8s.NodeStatusCreationError: {Color: human.InvalidColor},
		k8s.NodeStatusLocked:        {Color: human.InvalidColor},
	})

	human.RegisterEnumFormat(human.EnumFormats[k8s.PoolStatus]{
		k8s.PoolStatusScaling:   {Color: human.TransitionColor},
		k8s.PoolStatusReady:     {Color: human.ValidColor},
		k8s.PoolStatusLocked:    {Color: human.InvalidColor},
		k8s.PoolStatusUpgrading: {Color: human.TransitionColor},
		k8s.PoolStatusWarning:   {Color: human.LowColor},
	})

	human.RegisterLayout(reflect.TypeFor[k8s.Pool](), human.Layout{
		Sections: []human.Section{
			{Path: "UpgradePolicy"},
			{Path: "Labels", Title: "Node labels"},
			{Path: "Taints", Title: "Node taints"},
			{Path: "StartupTaints", Title: "Node startup taints"},
		},
	})

	human.RegisterLayout(reflect.TypeFor[k8s.Version](), human.Layout{
		Sections: []human.Section{
			{Path: "AvailableKubeletArgs", Title: "Available Kubelet Arguments"},
			{Path: "AvailableCnis", Title: "Available CNIs"},
			{Path: "AvailableFeatureGates"},
			{Path: "AvailableAdmissionPlugins"},
		},
	})

	cmds.MustFind("k8s", "cluster", "list-available-versions").
		Override(clusterAvailableVersionsListBuilder)
	cmds.MustFind("k8s", "cluster", "create").Override(clusterCreateBuilder)
	cmds.MustFind("k8s", "cluster", "get").Override(clusterGetBuilder)
	cmds.MustFind("k8s", "cluster", "update").Override(clusterUpdateBuilder)
	cmds.MustFind("k8s", "cluster", "upgrade").Override(clusterUpgradeBuilder)
	cmds.MustFind("k8s", "cluster", "delete").Override(clusterDeleteBuilder)
	cmds.MustFind("k8s", "pool", "create").Override(poolCreateBuilder)
	cmds.MustFind("k8s", "pool", "update").Override(poolUpdateBuilder)
	cmds.MustFind("k8s", "pool", "upgrade").Override(poolUpgradeBuilder)
	cmds.MustFind("k8s", "pool", "delete").Override(poolDeleteBuilder)

	cmds.MustFind("k8s", "node", "reboot").Override(nodeRebootBuilder)

	cmds.MustFind("k8s", "version", "list").Override(versionListBuilder)

	cmds.Merge(core.NewCommands(clusterCockpitCommand()))

	return cmds
}

func extractSecretKey(ctx context.Context) (string, error) {
	config, _ := scw.LoadConfigFromPath(core.ExtractConfigPath(ctx))
	profileName := core.ExtractProfileName(ctx)

	switch {
	// Environment variable check
	case core.ExtractEnv(ctx, scw.ScwSecretKeyEnv) != "":
		return core.ExtractEnv(ctx, scw.ScwSecretKeyEnv), nil
	// There is no config file
	case config == nil:
		return "", errors.New("config not provided")
	// Config file with profile name
	case config.Profiles[profileName] != nil && config.Profiles[profileName].SecretKey != nil:
		return *config.Profiles[profileName].SecretKey, nil
	// Default config
	case config.SecretKey != nil:
		return *config.SecretKey, nil
	}

	return "", errors.New("unable to find secret key")
}
