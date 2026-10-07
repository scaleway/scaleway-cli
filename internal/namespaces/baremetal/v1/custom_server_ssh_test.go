package baremetal_test

import (
	"fmt"
	"os/exec"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/baremetal/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/iam/v1alpha1"
	baremetalSDK "github.com/scaleway/scaleway-sdk-go/api/baremetal/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
)

// Compatible SSD offers are available in nl-ams-2.
const (
	sshInstallZone = scw.ZoneNlAms2
	sshInstallOS   = "7d1914e1-f4ab-47fc-bd8c-b3a23143e87a" // Ubuntu 24.04 LTS
)

func serverIP(server *baremetalSDK.Server, version baremetalSDK.IPVersion) string {
	for _, serverIP := range server.IPs {
		if serverIP.Version == version {
			return serverIP.Address.String()
		}
	}

	return ""
}

func sshOverrideCommand(
	version baremetalSDK.IPVersion,
	port int,
	username string,
	command string,
	exitCode int,
) core.OverrideExecTestFunc {
	return func(ctx *core.ExecFuncCtx, cmd *exec.Cmd) (int, error) {
		server := ctx.Meta["Server"].(*baremetalSDK.Server)
		expected := fmt.Sprintf(
			"ssh %s -p %d -l %s -t",
			serverIP(server, version),
			port,
			username,
		)
		if command != "" {
			expected += " " + command
		}

		assert.Equal(ctx.T, expected, strings.Join(cmd.Args, " "))

		return exitCode, nil
	}
}

func unexpectedSSHExec() core.OverrideExecTestFunc {
	return func(ctx *core.ExecFuncCtx, cmd *exec.Cmd) (int, error) {
		assert.Failf(ctx.T, "ssh should not be called", "command: %s", strings.Join(cmd.Args, " "))

		return 1, nil
	}
}

func baremetalWithIAMCommands() *core.Commands {
	cmds := baremetal.GetCommands()
	cmds.Merge(iam.GetCommands())

	return cmds
}

func Test_ServerSSH(t *testing.T) {
	t.Run("Simple", core.Test(&core.TestConfig{
		Commands: baremetal.GetCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			selectOffer(zone, offerFilterAvailable),
			createServerAndWait(),
		),
		Cmd:          "scw baremetal server ssh {{ .Server.ID }} zone={{ .Server.Zone }}",
		OverrideExec: sshOverrideCommand(baremetalSDK.IPVersionIPv4, 22, "root", "", 0),
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
		AfterFunc:       deleteServer(),
		DisableParallel: true,
	}))

	t.Run("With-Exit-Code", core.Test(&core.TestConfig{
		Commands: baremetal.GetCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			selectOffer(zone, offerFilterAvailable),
			createServerAndWait(),
		),
		Cmd:          "scw baremetal server ssh {{ .Server.ID }} username=admin port=2222 command=\"echo hi\" zone={{ .Server.Zone }}",
		OverrideExec: sshOverrideCommand(baremetalSDK.IPVersionIPv4, 2222, "admin", "echo hi", 130),
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(130),
		),
		AfterFunc:       deleteServer(),
		DisableParallel: true,
	}))

	t.Run("Server-Not-Ready", core.Test(&core.TestConfig{
		Commands: baremetal.GetCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			selectOffer(zone, offerFilterAvailable),
			createServer(),
		),
		Cmd: "scw baremetal server ssh {{ .Server.ID }} zone={{ .Server.Zone }}",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(1),
		),
		AfterFunc:       core.AfterFuncCombine(waitForServer(), deleteServer()),
		DisableParallel: true,
	}))

	t.Run("Stopped-Server", core.Test(&core.TestConfig{
		Commands: baremetal.GetCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			selectOffer(zone, offerFilterAvailable),
			createServerAndWait(),
			core.ExecBeforeCmd(
				"scw baremetal server stop {{ .Server.ID }} zone={{ .Server.Zone }} -w",
			),
		),
		Cmd:          "scw baremetal server ssh {{ .Server.ID }} zone={{ .Server.Zone }}",
		OverrideExec: unexpectedSSHExec(),
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(1),
		),
		AfterFunc:       deleteServer(),
		DisableParallel: true,
	}))

	t.Run("Install-User", core.Test(&core.TestConfig{
		Commands: baremetalWithIAMCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			selectOffer(
				sshInstallZone,
				offerFilterAvailable,
				offerFilterCompatibleOS(sshInstallOS),
			),
			addSSH(),
			createServerAndWait(),
			core.ExecBeforeCmd(
				"scw baremetal server install {{ .Server.ID }} zone={{ .Server.Zone }} hostname=test-ssh-install ssh-key-ids.0={{ .Key.ID }} os-id="+
					sshInstallOS+" -w",
			),
		),
		Cmd:          "scw baremetal server ssh {{ .Server.ID }} zone={{ .Server.Zone }}",
		OverrideExec: sshOverrideCommand(baremetalSDK.IPVersionIPv4, 22, "ubuntu", "", 0),
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
		),
		AfterFunc:       core.AfterFuncCombine(deleteSSH(), deleteServer()),
		DisableParallel: true,
	}))

	t.Run("Install-In-Progress", core.Test(&core.TestConfig{
		Commands: baremetalWithIAMCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			selectOffer(
				sshInstallZone,
				offerFilterAvailable,
				offerFilterCompatibleOS(testOSID),
			),
			addSSH(),
			createServerAndWait(),
			core.ExecBeforeCmd(
				"scw baremetal server install {{ .Server.ID }} zone={{ .Server.Zone }} hostname=test-ssh-install ssh-key-ids.0={{ .Key.ID }} os-id="+
					testOSID,
			),
		),
		Cmd:          "scw baremetal server ssh {{ .Server.ID }} zone={{ .Server.Zone }}",
		OverrideExec: unexpectedSSHExec(),
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(1),
		),
		AfterFunc:       core.AfterFuncCombine(deleteSSH(), deleteServer()),
		DisableParallel: true,
	}))
}
