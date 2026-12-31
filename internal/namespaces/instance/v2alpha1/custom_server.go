package instance

import (
	"context"
	"fmt"
	"reflect"
	"strings"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	instanceSDK "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/logger"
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
	IP                *string
	Stopped           bool
	CloudInit         string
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

	c.ArgSpecs.AddBefore("public-network-interface.ips.{index}.ipam-ip-id", &core.ArgSpec{
		Name:  "ip",
		Short: `Either an IP, an IP ID, ('new', 'ipv4', 'ipv6' or 'both') to create new IPs, 'none' for no public IP (new | ipv4 | ipv6 | both | none | <ipam-id> | <ipam-reserved-address>)`,
		// Default: core.DefaultValueSetter("new"), // TODO: does the default behavior change ?
	})

	c.ArgSpecs.AddBefore("zone", &core.ArgSpec{
		Name:        "cloud-init",
		Short:       "The cloud-init script to use",
		CanLoadFile: true,
	})

	c.ArgsType = reflect.TypeFor[customCreateServerRequest]()

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		//
		// Parse the request
		//
		args := argsI.(*customCreateServerRequest)
		req := args.CreateServerRequest

		volumes, warnings, err := buildCreateServerVolumesRequest(ctx, args)
		if err != nil {
			return nil, err
		}
		req.Volumes = volumes

		ips, ipWarning, err := buildCreateServerIPsRequest(ctx, args)
		if err != nil {
			return nil, err
		}
		req.PublicNetworkInterface = &instance.CreateServerRequestPublicNetworkInterface{
			IPs: ips,
		}

		if ipWarning != "" {
			warnings = append(warnings, ipWarning)
		}

		if args.SecurityGroupID != nil {
			req.PublicNetworkInterface.SecurityGroupID = args.SecurityGroupID
		}

		//
		// Create the server
		//
		instanceAPI := instanceSDK.NewAPI(core.ExtractClient(ctx))
		server, err := instanceAPI.CreateServer(req, scw.WithContext(ctx))
		if err != nil {
			return newServerWithWarningsResponse(nil, warnings...), err
		}

		//
		// Set cloud-init
		//
		if args.CloudInit != "" {
			err = instanceAPI.SetServerCloudInit(&instanceSDK.SetServerCloudInitRequest{
				Zone:     args.Zone,
				ServerID: server.ID,
				Content:  []byte(args.CloudInit),
			}, scw.WithContext(ctx))
			if err != nil {
				logger.Warningf(
					"error while setting up your cloud-init metadata: %s. Note that the server is successfully created.",
					err,
				)
			} else {
				logger.Debugf("cloud-init set")
			}
		}

		//
		// Start server by default
		//
		if !args.Stopped {
			logger.Debugf("starting server")
			_, err := instanceAPI.StartServer(&instanceSDK.StartServerRequest{
				Zone:     args.Zone,
				ServerID: server.ID,
			}, scw.WithContext(ctx))
			if err != nil {
				logger.Warningf(
					"Cannot start the server: %s. Note that the server is successfully created.",
					err,
				)
			} else {
				logger.Debugf("server started")
			}
		}

		// Display warning if server-type is deprecated
		warnings = append(warnings, warnIfServerTypeIsDeprecated(ctx, server)...)

		return newServerWithWarningsResponse(server, warnings...), err
	}

	c.WaitFunc = serverWaitFunc

	return c
}

func serverListBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (i any, err error) {
		rawResp, err := runner(ctx, argsI)
		if err != nil {
			return rawResp, err
		}

		serverList, ok := rawResp.(*instance.ListServersResponse)
		if !ok {
			return rawResp, fmt.Errorf(
				"expected response of type instance.ListServersResponse, got %T",
				rawResp,
			)
		}

		return serverList.Servers, nil
	}

	c.View = &core.View{
		Fields: []*core.ViewField{
			{Label: "ID", FieldName: "ID"},
			{Label: "NAME", FieldName: "Name"},
			{Label: "SERVER TYPE", FieldName: "ServerType"},
			{Label: "STATUS", FieldName: "Status"},
			{Label: "ARCH", FieldName: "Architecture"},
			{Label: "TAGS", FieldName: "Tags"},
			{Label: "ZONE", FieldName: "Zone"},
			{Label: "PLACEMENT GROUP ID", FieldName: "PlacementGroupID"},
			{Label: "PROJECT ID", FieldName: "ProjectID"},
			{Label: "CREATED AT", FieldName: "CreatedAt"},
			{Label: "UPDATED AT", FieldName: "UpdatedAt"},
			{Label: "SRN", FieldName: "Srn"},
		},
	}

	return c
}

func serverGetBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("server-id").Positional = true
	c.ArgSpecs.GetPositionalArg().AutoCompleteFunc = autocompleteServerID

	type customGetServerResponse struct {
		*instance.Server
		Image                    customImage `json:"image"`
		Volumes                  []*customVolume
		PublicNetworkInterface   *customPubNetworkInterface    `json:"public_network_interface"`
		PrivateNetworkInterfaces []*customPrivNetworkInterface `json:"private_network_interfaces"`
		Warnings                 []string                      `json:"warnings"`
	}

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		rawResp, err := runner(ctx, argsI)
		if err != nil {
			return rawResp, err
		}
		server := rawResp.(*instance.Server)

		// Build custom Volumes
		volumes, err := buildCustomVolumes(ctx, server)
		if err != nil {
			return nil, err
		}

		// Build custom Public Network Interfaces
		pubNetwork := &customPubNetworkInterface{}
		if server.PublicNetworkInterface != nil {
			pubNetwork.MacAddress = server.PublicNetworkInterface.MacAddress
			pubNetwork.SecurityGroupID = server.PublicNetworkInterface.SecurityGroupID
			pubNetwork.DNS = server.PublicNetworkInterface.DNS
			pubNetwork.Status = server.PublicNetworkInterface.Status
		}

		// Build custom Private Network Interfaces
		pnis, err := buildCustomPrivateNetworkInterfaces(ctx, server)
		if err != nil {
			return nil, err
		}

		// Add warning if server-type is deprecated
		warnings := warnIfServerTypeIsDeprecated(ctx, server)

		// Infer image name from root volume name
		image := customImage{
			Name: strings.TrimSuffix(volumes[0].Name, "sbs_volume_0"),
		}

		return &customGetServerResponse{
			server,
			image,
			volumes,
			pubNetwork,
			pnis,
			warnings,
		}, nil
	}

	c.View = &core.View{
		Sections: []*core.ViewSection{
			{FieldName: "Image", Title: "Server Image (deprecated)"},
			{FieldName: "Volumes", Title: "Volumes"},
			{FieldName: "PublicNetworkInterface", Title: "Public Network Interface"},
			{FieldName: "PublicIPs", Title: "Public IPs"},
			{FieldName: "PrivateNetworkInterfaces", Title: "Private Network Interfaces"},
			{FieldName: "Filesystems", Title: "Server Filesystems", HideIfEmpty: true},
			{FieldName: "Tags", Title: "Tags", HideIfEmpty: true},
			{FieldName: "RuntimeInfo", Title: "Runtime Info"},
			{FieldName: "Warnings", Title: "Warnings", HideIfEmpty: true},
		},
	}

	return c
}

func serverUpdateBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("server-id").Positional = true
	c.ArgSpecs.GetPositionalArg().AutoCompleteFunc = autocompleteServerID

	// c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
	//	return runner(ctx, argsI)
	//}
	return c
}

func serverDeleteBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	type customDeleteServerRequest struct {
		*instance.DeleteServerRequest
		WithVolumes *withVolumes
	}

	c.ArgSpecs.GetByName("server-id").Positional = true
	c.ArgSpecs.GetPositionalArg().AutoCompleteFunc = autocompleteServerID

	c.ArgSpecs.AddBefore("delete-all-volumes", &core.ArgSpec{
		Name:  "with-volumes",
		Short: "Delete the volumes attached to the server",
		// Default: core.DefaultValueSetter("all"),
		EnumValues: []string{
			string(withVolumesNone),
			string(withVolumesLocal),
			string(withVolumesBlock),
			string(withVolumesRoot),
			string(withVolumesAll),
		},
	})
	c.ArgSpecs.GetByName("delete-all-volumes").OneOfGroup = "VolumeDeletion"
	c.ArgSpecs.GetByName("delete-volume-ids.{index}").OneOfGroup = "VolumeDeletion"
	c.ArgSpecs.GetByName("with-volumes").OneOfGroup = "VolumeDeletion"

	c.ArgSpecs.GetByName("delete-all-ips").Default = core.DefaultValueSetter("false")

	c.ArgsType = reflect.TypeFor[customDeleteServerRequest]()

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		args := argsI.(*customDeleteServerRequest)
		req := args.DeleteServerRequest
		volumesToDelete := []string(nil)

		// Set default behavior for volume deletion to all if no instruction was given
		if args.WithVolumes == nil && args.DeleteAllVolumes == nil && args.DeleteVolumeIDs == nil {
			args.WithVolumes = new(withVolumesAll)
		}

		server, err := instance.NewAPI(core.ExtractClient(ctx)).
			GetServer(&instance.GetServerRequest{
				Zone:     req.Zone,
				ServerID: req.ServerID,
			}, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		// Build a list of the server's volumes filtered by type
		volumesByType := make(map[instance.ServerVolumeVolumeType][]string, len(server.Volumes))
		for i, volume := range server.Volumes {
			volumesByType[volume.VolumeType] = append(volumesByType[volume.VolumeType], volume.ID)
			if args.WithVolumes != nil && *args.WithVolumes == withVolumesRoot && i == 0 {
				break
			}
		}

		if args.WithVolumes != nil {
			switch *args.WithVolumes {
			case withVolumesAll:
				req.DeleteAllVolumes = new(true)

				return runner(ctx, req)
			case withVolumesLocal:
				localVolumes := volumesByType[instance.ServerVolumeVolumeTypeLSSD]
				if len(localVolumes) == len(server.Volumes) {
					req.DeleteAllVolumes = new(true)
				} else {
					volumesToDelete = append(volumesToDelete, localVolumes...)
				}
			case withVolumesBlock:
				blockVolumes := volumesByType[instance.ServerVolumeVolumeTypeSbs]
				if len(blockVolumes) == len(server.Volumes) {
					req.DeleteAllVolumes = new(true)
				} else {
					volumesToDelete = append(volumesToDelete, blockVolumes...)
				}
			}
		}

		// Delete block volumes here if needed
		// if args.WithVolumes != nil &&
		//	(*args.WithVolumes == withVolumesBlock || *args.WithVolumes == withVolumesAll) {
		//	blockVolumes := volumesByType[instance.ServerVolumeVolumeTypeSbs]
		//	for _, blockVolumeID := range blockVolumes {
		//		err = deleteBlockVolume(ctx, blockVolumeID, server.ID, server.Zone)
		//		if err != nil {
		//			return nil, err
		//		}
		//	}
		// }

		// Mark local volumes for deletion if needed
		// if args.WithVolumes != nil &&
		//	(*args.WithVolumes == withVolumesLocal || *args.WithVolumes == withVolumesAll) {
		//	localVolumes := volumesByType[instance.ServerVolumeVolumeTypeLSSD]
		//	for _, localVolumeID := range localVolumes {
		//		instanceVolumesToDelete = append(instanceVolumesToDelete, localVolumeID)
		//	}
		// }

		// Mark scratch volumes for deletion if needed
		// if args.WithVolumes != nil && *args.WithVolumes == withVolumesAll {
		//	scratchVolumes := volumesByType[instance.ServerVolumeVolumeTypeScratch]
		//	for _, scratchVolumeID := range scratchVolumes {
		//		instanceVolumesToDelete = append(instanceVolumesToDelete, scratchVolumeID)
		//	}
		// }

		// req.DeleteVolumeIDs = &instanceVolumesToDelete
		req.DeleteVolumeIDs = &volumesToDelete

		return runner(ctx, req)
	}

	c.Examples = []*core.Example{
		{
			Short:    "Delete a server and all its volumes in the default zone with a given id",
			ArgsJSON: `{"server_id": "11111111-1111-1111-1111-111111111111"}`,
		},
		{
			Short:    "Delete a server and all its volumes in fr-par-1 zone with a given id",
			ArgsJSON: `{"zone":"fr-par-1", "server_id": "11111111-1111-1111-1111-111111111111"}`,
		},
		// TODO: add examples on IPs and PNIs
	}

	return c
}

//
// Manage storage resources
//

func serverAttachVolumeBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("volume-type").Required = true
	c.ArgSpecs.GetByName("volume-id").Required = true

	c.WaitFunc = serverWaitFunc

	return c
}

func serverDetachVolumeBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("volume-id").Required = true

	c.WaitFunc = serverWaitFunc

	return c
}

func serverAttachFilesystemBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("filesystem-id").Required = true

	c.WaitFunc = serverWaitFunc

	return c
}

func serverDetachFilesystemBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("filesystem-id").Required = true

	c.WaitFunc = serverWaitFunc

	return c
}

//
// Manage network resources
//

func serverAttachIPBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	type customAttachIPRequest struct {
		*instance.AttachServerIPRequest
		IP *string
	}

	c.ArgSpecs.GetByName("ip-id").OneOfGroup = "IP"
	c.ArgSpecs.AddBefore("ip-id", &core.ArgSpec{
		Name:       "ip",
		Short:      "UUID of the IPAM IP to attach, or the address",
		OneOfGroup: "IP",
	})

	c.ArgsType = reflect.TypeFor[customAttachIPRequest]()

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		args := argsI.(*customAttachIPRequest)
		req := args.AttachServerIPRequest
		warning := ""

		if args.IP != nil {
			if req.IPID != "" {
				warning = "duplicate argument 'ip' and 'ip-id', ignoring 'ip'"
			} else {
				ipamID, err := getIPAMIPIDFromIP(ctx, *args.IP, args.Zone)
				if err != nil {
					return nil, err
				}

				args.IPID = ipamID
			}
		}

		server, err := runner(ctx, req)

		return newServerWithWarningsResponse(server, warning), err
	}

	c.Examples = []*core.Example{
		{
			Short:    "Attach an IPAM IP to a server by its ID",
			ArgsJSON: `{"server_id": "11111111-1111-1111-1111-111111111111","ip": "11111111-1111-1111-1111-111111111111"}`,
		},
		{
			Short:    "Attach an IPAM IP to a server by its address",
			ArgsJSON: `{"server_id": "11111111-1111-1111-1111-111111111111","ip": "1.2.3.4"}`,
		},
	}

	return c
}

func serverDetachIPBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	type customDetachIPRequest struct {
		*instance.DetachServerIPRequest
		IP *string
	}

	c.ArgSpecs.GetByName("ip-id").OneOfGroup = "IP"
	c.ArgSpecs.AddBefore("ip-id", &core.ArgSpec{
		Name:       "ip",
		Short:      "UUID of the IPAM IP to detach, or the address",
		OneOfGroup: "IP",
	})

	c.ArgsType = reflect.TypeFor[customDetachIPRequest]()

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		args := argsI.(*customDetachIPRequest)
		req := args.DetachServerIPRequest
		warning := ""

		if args.IP != nil {
			if req.IPID != "" {
				warning = "duplicate argument 'ip' and 'ip-id', ignoring 'ip'"
			} else {
				ipamID, err := getIPAMIPIDFromIP(ctx, *args.IP, args.Zone)
				if err != nil {
					return nil, err
				}

				args.IPID = ipamID
			}
		}

		server, err := runner(ctx, req)

		return newServerWithWarningsResponse(server, warning), err
	}

	c.Examples = []*core.Example{
		{
			Short:    "Detach IP from a given server",
			ArgsJSON: `{"server_id": "11111111-1111-1111-1111-111111111111", "ip_id":"11111111-1111-1111-1111-111111111111"}`,
		},
	}

	return c
}

func serverAttachPrivateNetworkInterfaceBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("private-network-interface-id").Required = true
	// c.ArgSpecs.GetByName("volume-id").Required = true

	c.WaitFunc = serverWaitFunc

	return c
}

func serverDetachPrivateNetworkInterfaceBuilder(c *core.Command) *core.Command {
	c.APIVersion = "v2alpha1"

	c.ArgSpecs.GetByName("private-network-interface-id").Required = true

	c.WaitFunc = serverWaitFunc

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

	var zone scw.Zone
	var serverID string

	switch resp := respI.(type) {
	case *ServerWithWarningsResponse:
		zone = resp.Zone
		serverID = resp.ID
	case *instance.Server:
		zone = resp.Zone
		serverID = resp.ID
	}

	return waitForServer(
		ctx,
		serverID,
		zone,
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
