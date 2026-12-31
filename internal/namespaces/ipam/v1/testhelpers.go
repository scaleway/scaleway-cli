package ipam

import (
	"fmt"

	"github.com/scaleway/scaleway-cli/v2/core"
)

func CreateIPFromPrivateNetwork() core.BeforeFunc {
	return core.ExecStoreBeforeCmd(
		"IPAMIP",
		"scw ipam ip create source.private-network-id={{ .PN.ID }}",
	)
}

func DeleteIP(metaKey string) core.AfterFunc {
	return core.ExecAfterCmd(fmt.Sprintf("scw ipam ip delete {{ .%s.ID }}", metaKey))
}
