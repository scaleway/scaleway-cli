package instance

import "github.com/scaleway/scaleway-cli/v2/core"

func addWebUrls(cmds *core.Commands) {
	cmds.MustFind("instance").WebURL = "https://console.scaleway.com/instance/servers"

	cmds.MustFind("instance", "placement-group").WebURL = "https://console.scaleway.com/instance/placement-groups"
	cmds.MustFind("instance", "placement-group", "get").WebURL = "https://console.scaleway.com/instance/{{ .Zone }}/placement-groups/{{ .PlacementGroupID }}/overview"

	cmds.MustFind("instance", "private-network-interface", "list").WebURL = "https://console.scaleway.com/instance/{{ .Zone }}/servers/{{ index .ServerIDs 0 }}/network"

	cmds.MustFind("instance", "security-group").WebURL = "https://console.scaleway.com/instance/security-groups"

	cmds.MustFind("instance", "server").WebURL = "https://console.scaleway.com/instance/servers"
	cmds.MustFind("instance", "server", "get").WebURL = "https://console.scaleway.com/instance/servers/{{ .Zone }}/servers/{{ .ServerID }}/overview"

	cmds.MustFind("instance", "snapshot").WebURL = "https://console.scaleway.com/local-storage/{{ .Zone }}/snapshots"

	cmds.MustFind("instance", "volume").WebURL = "https://console.scaleway.com/local-storage/{{ .Zone }}/volumes"
}
