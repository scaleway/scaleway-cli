package baremetal

import (
	"context"
	"errors"
	"fmt"
	"net"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/ssh"
	baremetal "github.com/scaleway/scaleway-sdk-go/api/baremetal/v1"
)

func serverSSHCommand() *core.Command {
	return &core.Command{
		Short:     `SSH into a server`,
		Long:      `Connect to distant server via the SSH protocol.`,
		Namespace: "baremetal",
		Verb:      "ssh",
		Resource:  "server",
		Groups:    []string{"utility"},
		ArgsType:  reflect.TypeFor[ssh.Request](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "server-id",
				Short:      "Server ID to SSH into",
				Required:   true,
				Positional: true,
			},
			{
				Name:  "username",
				Short: "Username used for the SSH connection (defaults to the server install user, or root if the server is not installed)",
			},
			{
				Name:    "port",
				Short:   "Port used for the SSH connection",
				Default: core.DefaultValueSetter("22"),
			},
			{
				Name:  "command",
				Short: "Command to execute on the remote server",
			},
			core.ZoneArgSpec((*baremetal.API)(nil).Zones()...),
		},
		Run:            serverSSHRun,
		ExcludeFromMCP: true,
	}
}

func serverSSHRun(ctx context.Context, argsI any) (i any, e error) {
	args := argsI.(*ssh.Request)

	client := core.ExtractClient(ctx)
	api := baremetal.NewAPI(client)
	serverResp, err := api.GetServer(&baremetal.GetServerRequest{
		Zone:     args.Zone,
		ServerID: args.ServerID,
	})
	if err != nil {
		return nil, err
	}

	if serverResp.Status != baremetal.ServerStatusReady {
		var hint string
		switch serverResp.Status {
		case baremetal.ServerStatusStopped:
			hint = fmt.Sprintf(
				"Start the server with: %s baremetal server start %s zone=%s --wait",
				core.ExtractBinaryName(ctx),
				serverResp.ID,
				serverResp.Zone,
			)
		case baremetal.ServerStatusOrdered,
			baremetal.ServerStatusDelivering,
			baremetal.ServerStatusStarting,
			baremetal.ServerStatusResetting,
			baremetal.ServerStatusMigrating:
			hint = fmt.Sprintf(
				"Wait for the server to be ready with: %s baremetal server wait %s zone=%s",
				core.ExtractBinaryName(ctx),
				serverResp.ID,
				serverResp.Zone,
			)
		}

		return nil, &core.CliError{
			Err:     errors.New("server is not ready"),
			Details: fmt.Sprintf("server %s is in %s status", serverResp.ID, serverResp.Status),
			Hint:    hint,
		}
	}

	if serverResp.Install != nil &&
		serverResp.Install.Status != baremetal.ServerInstallStatusCompleted {
		return nil, &core.CliError{
			Err: errors.New("server is not ready"),
			Details: fmt.Sprintf(
				"server %s installation is in %s status",
				serverResp.ID,
				serverResp.Install.Status,
			),
			Hint: fmt.Sprintf(
				"Wait for the installation to complete with: %s baremetal server wait %s zone=%s",
				core.ExtractBinaryName(ctx),
				serverResp.ID,
				serverResp.Zone,
			),
		}
	}

	ip, err := serverSSHIP(ctx, serverResp)
	if err != nil {
		return nil, err
	}

	if args.Username == "" {
		if serverResp.Install != nil && serverResp.Install.User != "" {
			args.Username = serverResp.Install.User
		} else {
			args.Username = "root"
		}
	}

	return ssh.Connect(ctx, *args, ip.String())
}

// serverSSHIP returns the public IPv4 to connect to.
func serverSSHIP(ctx context.Context, server *baremetal.Server) (net.IP, error) {
	for _, ip := range server.IPs {
		if ip.Version == baremetal.IPVersionIPv4 {
			return ip.Address, nil
		}
	}

	return nil, &core.CliError{
		Err: errors.New("server does not have a public IPv4 to connect to"),
		Hint: fmt.Sprintf(
			"Add a public IP to the server with: %s baremetal server add-flexible-ip %s ip-type=IPv4 zone=%s",
			core.ExtractBinaryName(ctx),
			server.ID,
			server.Zone,
		),
	}
}
