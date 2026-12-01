package instance

import (
	"context"
	"reflect"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

//
// Builders
//

type customCreateServerRequest struct {
	*instance.CreateServerRequest
	SecurityGroupID   *string
	RootVolume        string
	AdditionalVolumes []string
	Image             string
	// CloudInit
}

func serverCreateBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("name").Default = core.RandomValueGenerator("srv")

	c.ArgSpecs.GetByName("public-network-interface.security-group-id").Name = "security-group-id"

	c.ArgSpecs.AddBefore("volumes.{index}.volume-type", &core.ArgSpec{
		Name:  "root-volume",
		Short: "Local root volume of the server",
	})
	c.ArgSpecs.AddBefore("volumes.{index}.volume-type", &core.ArgSpec{
		Name:  "additional-volumes.{index}",
		Short: "Additional local and block volumes attached to your server",
	})

	c.ArgsType = reflect.TypeFor[customCreateServerRequest]()

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		args := argsI.(*customCreateServerRequest)
		req := args.CreateServerRequest

		volumes, warnings, err := buildCreateServerVolumesRequest(ctx, args)
		if err != nil {
			return nil, err
		}
		req.Volumes = volumes

		if args.SecurityGroupID != nil {
			req.PublicNetworkInterface = &instance.CreateServerRequestPublicNetworkInterface{
				SecurityGroupID: args.SecurityGroupID,
			}
		}

		server, err := runner(ctx, req)

		return &ServerWithWarningsResponse{
			Server:   server.(*instance.Server),
			Warnings: warnings,
		}, err
	}

	c.WaitFunc = serverWaitFunc

	return c
}

func serverListBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	return c
}

func serverGetBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.APIVersion = "v2alpha1"

	return c
}

func serverUpdateBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.APIVersion = "v2alpha1"

	// c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
	//	return runner(ctx, argsI)
	//}
	return c
}

func serverDeleteBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.APIVersion = "v2alpha1"

	// c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
	//	return runner(ctx, argsI)
	//}

	return c
}

func serverAttachIPBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.APIVersion = "v2alpha1"

	// c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
	//	return runner(ctx, argsI)
	//}

	return c
}

func serverDetachIPBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.APIVersion = "v2alpha1"

	// c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
	//	return runner(ctx, argsI)
	//}

	return c
}

func serverAttachVolumeBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.APIVersion = "v2alpha1"

	// c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
	//	return runner(ctx, argsI)
	//}

	return c
}

func serverDetachVolumeBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.APIVersion = "v2alpha1"

	// c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
	//	return runner(ctx, argsI)
	//}

	return c
}

type ServerWithWarningsResponse struct {
	*instance.Server
	Warnings []string
}

func serverStartSpotBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("server-id").Positional = true
	c.WaitFunc = func(ctx context.Context, _, respI any) (any, error) {
		return instance.NewAPI(core.ExtractClient(ctx)).
			WaitForServer(&instance.WaitForServerRequest{
				Zone:          respI.(*instance.Server).Zone,
				ServerID:      respI.(*instance.Server).ID,
				Timeout:       new(serverActionTimeout),
				RetryInterval: core.DefaultRetryInterval,
			})
	}

	return c
}

//
// Custom commands
//

type serverWaitRequest struct {
	Zone     scw.Zone
	ServerID string
	Timeout  time.Duration
}

func serverWaitCommand() *core.Command {
	return &core.Command{
		Short:     `Wait for server to reach a stable state`,
		Long:      `Wait for server to reach a stable state. This is similar to using --wait flag on other action commands, but without requiring a new action on the server.`,
		Namespace: "instance",
		Resource:  "server",
		Verb:      "wait",
		Groups:    []string{"workflow"},
		ArgsType:  reflect.TypeFor[serverWaitRequest](),
		Run: func(ctx context.Context, argsI any) (i any, err error) {
			args := argsI.(*serverWaitRequest)

			return instance.NewAPI(core.ExtractClient(ctx)).
				WaitForServer(&instance.WaitForServerRequest{
					Zone:          args.Zone,
					ServerID:      args.ServerID,
					Timeout:       new(args.Timeout),
					RetryInterval: core.DefaultRetryInterval,
				})
		},
		ArgSpecs: core.ArgSpecs{
			core.WaitTimeoutArgSpec(serverActionTimeout),
			{
				Name:       "server-id",
				Short:      `ID of the server affected by the action.`,
				Required:   true,
				Positional: true,
			},
			core.ZoneArgSpec((*instance.API)(nil).Zones()...),
		},
		Examples: []*core.Example{
			{
				Short:    "Wait for a server to reach a stable state",
				ArgsJSON: `{"server_id": "11111111-1111-1111-1111-111111111111"}`,
			},
		},
	}
}

func serverWaitFunc(ctx context.Context, argsI, respI any) (any, error) {
	timeout := new(serverActionTimeout)
	retryInterval := core.DefaultRetryInterval

	switch waitReq := argsI.(type) {
	case *serverWaitRequest:
		timeout = &waitReq.Timeout
	case *instance.WaitForServerRequest:
		if waitReq.Timeout != nil {
			timeout = waitReq.Timeout
		}

		if waitReq.RetryInterval != nil {
			retryInterval = waitReq.RetryInterval
		}
	}

	server, ok := respI.(*instance.Server)
	if !ok {
		server = respI.(*ServerWithWarningsResponse).Server
	}

	return waitForServer(
		ctx,
		server.ID,
		server.Zone,
		timeout,
		retryInterval,
	)
}

func waitForServer(
	ctx context.Context,
	serverID string,
	zone scw.Zone,
	timeout, retryInterval *time.Duration,
) (*instance.Server, error) {
	req := &instance.WaitForServerRequest{
		ServerID:      serverID,
		Zone:          zone,
		Timeout:       timeout,
		RetryInterval: retryInterval,
	}

	return instance.NewAPI(core.ExtractClient(ctx)).
		WaitForServer(req, scw.WithContext(ctx))
}
