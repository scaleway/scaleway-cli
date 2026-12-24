package instance

import (
	"context"
	"errors"
	"fmt"
	"net"
	"strconv"
	"strings"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/terminal"
	"github.com/scaleway/scaleway-sdk-go/api/block/v1"
	instance "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/api/ipam/v1"
	pcu "github.com/scaleway/scaleway-sdk-go/api/product_catalog/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/api/vpc/v2"
	"github.com/scaleway/scaleway-sdk-go/logger"
	"github.com/scaleway/scaleway-sdk-go/namegenerator"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/scaleway/scaleway-sdk-go/validation"
)

type ServerWithWarningsResponse struct {
	*instance.Server
	Warnings []string
}

func newServerWithWarningsResponse(server any, warnings ...string) *ServerWithWarningsResponse {
	if server == nil {
		return &ServerWithWarningsResponse{Warnings: warnings}
	}

	if s, ok := server.(*instance.Server); ok {
		return &ServerWithWarningsResponse{Server: s, Warnings: warnings}
	}

	return &ServerWithWarningsResponse{Warnings: warnings}
}

func autocompleteServerID(
	ctx context.Context,
	prefix string,
	request any,
) core.AutocompleteSuggestions {
	req := request.(*instance.GetServerRequest)
	api := instance.NewAPI(core.ExtractClient(ctx))
	resp, err := api.ListServers(&instance.ListServersRequest{
		Zone: req.Zone,
	}, scw.WithAllPages())
	if err != nil {
		return nil
	}

	suggestion := core.AutocompleteSuggestions{}
	for _, s := range resp.Servers {
		if strings.HasPrefix(s.ID, prefix) {
			suggestion = append(suggestion, core.Suggestion{Value: s.ID, Description: s.Name})
		}
	}

	return suggestion
}

//
// Create/Update server
//

func buildCreateServerVolumesRequest(ctx context.Context, args *customCreateServerRequest,
) ([]*instance.CreateServerRequestServerVolume, []string, error) {
	warnings := []string(nil)

	if len(args.Volumes) > 0 {
		if args.RootVolume != "" {
			warnings = append(
				warnings,
				"duplicate argument 'root-volume' and 'volumes.0', ignoring 'root-volume'",
			)
		}
		if len(args.AdditionalVolumes) > 0 && len(args.Volumes) > 1 {
			warnings = append(
				warnings,
				"duplicate argument 'additional-volumes' and 'volumes.1', ignoring 'additional-volumes'",
			)
		}

		return args.Volumes, warnings, nil
	}

	if args.RootVolume != "" {
		volumeReq, err := parseRootOrAdditionalVolume(ctx, args.RootVolume, args.Zone)
		if err != nil {
			return nil, warnings, err
		}

		args.Volumes = append(args.Volumes, volumeReq)
	}

	for _, volumeFlags := range args.AdditionalVolumes {
		volumeReq, err := parseRootOrAdditionalVolume(ctx, volumeFlags, args.Zone)
		if err != nil {
			return nil, warnings, err
		}

		if volumeReq.NewVolume != nil {
			volumeReq.NewVolume.Name = namegenerator.GetRandomName("cli-srv-vol")
		}

		args.Volumes = append(args.Volumes, volumeReq)
	}

	// Choose bootable volume
	if args.Image != "" {
		for i, volume := range args.Volumes {
			if volume.VolumeType == instance.CreateServerRequestServerVolumeVolumeTypeSbs ||
				volume.VolumeType == instance.CreateServerRequestServerVolumeVolumeTypeLSSD {
				args.Volumes[i].NewVolume.ImageLabel = &args.Image
				args.Volumes[i].NewVolume.Name = args.Image

				break
			}
		}
	}

	for i, volume := range args.Volumes {
		if volume.NewVolume != nil && volume.NewVolume.Name == "" {
			args.Volumes[i].NewVolume.Name = namegenerator.GetRandomName("cli-srv-vol")
		}
	}

	return args.Volumes, warnings, nil
}

func parseRootOrAdditionalVolume(
	ctx context.Context,
	flagV string,
	zone scw.Zone,
) (*instance.CreateServerRequestServerVolume, error) {
	volumeReq := &instance.CreateServerRequestServerVolume{}
	parts := strings.Split(strings.TrimSpace(flagV), ":")

	// Format 'block:10G:5000'
	if len(parts) == 3 {
		iops, err := strconv.ParseUint(parts[2], 10, 32)
		if err != nil {
			return nil, fmt.Errorf("invalid volume iops %s in %s volume", parts[2], flagV)
		}
		volumeReq.NewVolume = &instance.CreateServerRequestCreateVolume{
			PerfIops: new(uint32(iops)),
		}
		parts = parts[0:2]
	}

	if len(parts) == 2 {
		switch parts[0] {
		case "l", "local":
			volumeReq.VolumeType = instance.CreateServerRequestServerVolumeVolumeTypeLSSD
		case "sbs", "b", "block":
			volumeReq.VolumeType = instance.CreateServerRequestServerVolumeVolumeTypeSbs
		case "s", "scratch":
			volumeReq.VolumeType = instance.CreateServerRequestServerVolumeVolumeTypeScratch

		default:
			return nil, fmt.Errorf("invalid volume type %s in %s volume", parts[0], flagV)
		}

		// Format 'local:11111111-1111-1111-1111-111111111111' --> UUID = snapshot ID
		if validation.IsUUID(parts[1]) {
			baseSnapshotID := new(parts[1])

			if volumeReq.NewVolume != nil {
				volumeReq.NewVolume.BaseSnapshotID = baseSnapshotID
			} else {
				volumeReq.NewVolume = &instance.CreateServerRequestCreateVolume{
					BaseSnapshotID: baseSnapshotID,
				}
			}
		} else {
			size, err := humanize.ParseBytes(parts[1])
			if err != nil {
				return nil, fmt.Errorf("invalid size format %s in %s volume", parts[1], flagV)
			}

			if volumeReq.NewVolume != nil {
				volumeReq.NewVolume.Size = new(scw.Size(size))
			} else {
				volumeReq.NewVolume = &instance.CreateServerRequestCreateVolume{
					Size: new(scw.Size(size)),
				}
			}
		}

		return volumeReq, nil
	}

	// Format '11111111-1111-1111-1111-111111111111' --> UUID = volume ID
	if len(parts) == 1 && validation.IsUUID(parts[0]) {
		volumeReq.VolumeID = new(parts[0])
		volumeReq.VolumeType = getVolumeTypeFromVolumeIDAndZone(ctx, parts[0], zone)

		return volumeReq, nil
	}

	return nil, &core.CliError{
		Err:     fmt.Errorf("invalid volume format '%s'", flagV),
		Details: "",
		Hint:    `You must provide either a UUID ("11111111-1111-1111-1111-111111111111"), a local volume size ("local:100G" or "l:100G") or a block volume size ("block:100G" or "b:100G").`,
	}
}

func getVolumeTypeFromVolumeIDAndZone(
	ctx context.Context,
	id string,
	zone scw.Zone,
) instance.CreateServerRequestServerVolumeVolumeType {
	client := core.ExtractClient(ctx)

	volume, err := instance.NewVolumeAPI(client).GetVolume(&instance.VolumeAPIGetVolumeRequest{
		Zone:     zone,
		VolumeID: id,
	}, scw.WithContext(ctx))
	if err != nil {
		if _, err = block.NewAPI(client).GetVolume(&block.GetVolumeRequest{
			Zone:     zone,
			VolumeID: id,
		}, scw.WithContext(ctx)); err != nil {
			return instance.CreateServerRequestServerVolumeVolumeTypeUnknownVolumeType
		}

		return instance.CreateServerRequestServerVolumeVolumeTypeSbs
	}

	return instance.CreateServerRequestServerVolumeVolumeType(volume.VolumeType)
}

func buildCreateServerIPsRequest(ctx context.Context, args *customCreateServerRequest,
) (ipsReq []*instance.CreateServerRequestServerIP, warning string, err error) {
	requestedViaPublicNetworkInterface := args.PublicNetworkInterface != nil &&
		len(args.PublicNetworkInterface.IPs) > 0
	requestedViaIPArg := args.IP != nil

	if requestedViaPublicNetworkInterface {
		if requestedViaIPArg {
			warning = "duplicate argument 'ip' and 'public-network-interface.ips', ignoring 'ip'"
		}

		return args.PublicNetworkInterface.IPs, warning, nil
	}

	ipsReq, err = parseIP(ctx, args.IP, args.Zone)

	return ipsReq, "", err
}

// AddIP takes an ip argument and change requests accordingly.
// ip could be:
//   - "new"
//   - An IPAM IP's UUID
//   - An IPAM IP's address
//   - "dynamic"
//   - "none"
func parseIP(
	ctx context.Context,
	ip *string,
	zone scw.Zone,
) ([]*instance.CreateServerRequestServerIP, error) {
	ipReq := []*instance.CreateServerRequestServerIP(nil)
	newIPv4Request := instance.CreateServerRequestServerIP{
		NewIP: &instance.CreateServerRequestBookIP{
			Type: instance.CreateServerRequestBookIPIPTypeZonalIPv4,
		},
	}
	newIPv6Request := instance.CreateServerRequestServerIP{
		NewIP: &instance.CreateServerRequestBookIP{
			Type: instance.CreateServerRequestBookIPIPTypeZonalIPv6,
		},
	}

	switch {
	case ip == nil:
		// Set default behavior for volume deletion to all if no instruction was given
		return append(ipReq, &newIPv4Request), nil
	case *ip == "new" || *ip == "ipv4":
		return append(ipReq, &newIPv4Request), nil
	case *ip == "ipv6":
		return append(ipReq, &newIPv6Request), nil
	case *ip == "both":
		ipReq = append(ipReq, &newIPv4Request)
		ipReq = append(ipReq, &newIPv6Request)

		return ipReq, nil
	case validation.IsUUID(*ip):
		return append(ipReq, &instance.CreateServerRequestServerIP{
			IpamIPID: ip,
		}), nil
	case net.ParseIP(*ip) != nil:
		ipamID, err := getIPAMIPIDFromIP(ctx, *ip, zone)
		if err != nil {
			return nil, err
		}

		return append(ipReq, &instance.CreateServerRequestServerIP{
			IpamIPID: &ipamID,
		}), nil
	case *ip == "dynamic":
		return nil, errors.New("dynamic IPs are no longer supported")
	case *ip == "none":
		return nil, nil
	default:
		return nil, fmt.Errorf(
			`invalid IP "%s", should be either 'new', 'ipv4', 'ipv6', 'both', 'none', an IPAM IP address' ID or a reserved IPAM IP address`,
			*ip,
		)
	}
}

func getIPAMIPIDFromIP(ctx context.Context, ip string, zone scw.Zone) (string, error) {
	logger.Debugf("searching for IP address %q in IPAM IPs", ip)

	client := core.ExtractClient(ctx)
	ipamIPs, err := ipam.NewAPI(client).ListIPs(&ipam.ListIPsRequest{
		Zonal: new(zone.String()),
	}, scw.WithAllPages(), scw.WithContext(ctx))
	if err != nil {
		return "", err
	}

	for _, ipamIP := range ipamIPs.IPs {
		if ipamIP.Address.IP.String() == ip {
			return ipamIP.ID, nil
		}
	}

	return "", fmt.Errorf(
		"could not find address %q among IPAM IPs in zone %s",
		ip,
		zone,
	)
}

//
// Get server
//

// type customServer struct { // TODO: could we drop this struct ??
//	ID                 string                      `json:"id"`
//	Name               string                      `json:"name"`
//	ProjectID          string                      `json:"project_id"`
//	ServerType         string                      `json:"server_type"`        // fka commercial_type
//	PlacementGroupID   *string                     `json:"placement_group_id"` // fka placement_group
//	DedicatedPoolID    *string                     `json:"dedicated_pool_id"`
//	Status             instance.ServerStatus       `json:"status"` // fka state
//	StatusDetail       string                      `json:"status_detail"`
//	Architecture       instance.ServerArchitecture `json:"architecture"` // fka arch
//	CreatedAt          *time.Time                  `json:"created_at"`   // fka creation_date
//	UpdatedAt          *time.Time                  `json:"updated_at"`   // fka modification_date
//	RescueMode         bool                        `json:"rescue_mode"`
//	BootVolumeID       *string                     `json:"boot_volume_id"`
//	WindowsRdpPassword *instance.ServerRDPPassword `json:"windows_rdp_password"` // fka admin_password_encryption_ssh_key_id + admin_password_encrypted_value
//	Srn                string                      `json:"srn"`
//	Zone               scw.Zone                    `json:"zone"`
//
//	Image                    string                                    `json:"image"` // added for backwards compatibility
//	Volumes                  []*instance.ServerVolume                  `json:"volumes"`
//	PublicNetworkInterface   *instance.ServerPublicNetworkInterface    `json:"public_network_interface"`
//	PublicIPs                []*instance.ServerIP                      `json:"public_ips"`
//	PrivateNetworkInterfaces []*instance.ServerPrivateNetworkInterface `json:"private_network_interfaces"` // fka private_ip
//	Filesystems              []*instance.ServerFilesystem              `json:"filesystems"`
//	Tags                     []string                                  `json:"tags"`
//	RuntimeInfo              *instance.ServerRuntimeInfo               `json:"runtime_info"`
//}

// TODO: remove this comment later
// Dropped attributes (only in v1)
// dynamic_ip_required  routed_ip_enabled  hostname  protected ipv6  boot_type  location  end_of_service
// Moved attributes
// mac_address and security_group --> public_network_interface

// func customServerFromInstanceServer(server *instance.Server) *customServer {
//	//if server == nil {
//	//	return &CustomServer{Warnings: warnings}
//	//}
//
//	cs := &customServer{
//		ID:                 server.ID,
//		Name:               server.Name,
//		ProjectID:          server.ProjectID,
//		ServerType:         server.ServerType,
//		PlacementGroupID:   server.PlacementGroupID,
//		DedicatedPoolID:    server.DedicatedPoolID,
//		Status:             server.Status,
//		StatusDetail:       server.StatusDetail,
//		Architecture:       server.Architecture,
//		CreatedAt:          server.CreatedAt,
//		UpdatedAt:          server.UpdatedAt,
//		RescueMode:         server.RescueMode,
//		BootVolumeID:       server.BootVolumeID,
//		WindowsRdpPassword: server.WindowsRdpPassword,
//		Srn:                server.Srn,
//		Zone:               server.Zone,
//
//		Volumes:                  server.Volumes,
//		PublicNetworkInterface:   server.PublicNetworkInterface,
//		PrivateNetworkInterfaces: server.PrivateNetworkInterfaces,
//		Filesystems:              server.Filesystems,
//		Tags:                     server.Tags,
//		RuntimeInfo:              server.RuntimeInfo,
//	}
//
//	//if server.PublicNetworkInterface != nil {
//	//	cs.PublicIPs = server.PublicNetworkInterface.IPs
//	//}
//	//
//	//if len(server.Filesystems) > 0 {
//	//	cs.Filesystems = server.Filesystems
//	//}
//	//
//	//if len(server.Tags) > 0 {
//	//	cs.Tags = server.Tags
//	//}
//
//	return cs
//}

type customVolume struct {
	ID         string       `json:"id"`
	Name       string       `json:"name"`
	Size       scw.Size     `json:"size"`
	VolumeType string       `json:"volume_type"`
	IOPS       string       `json:"iops"`
	Status     customStatus `json:"status"`
	CreatedAt  *time.Time   `json:"created_at"`
	UpdatedAt  *time.Time   `json:"updated_at"`
	// Boot             bool       `json:"boot"`
	// Zone             string     `json:"zone"`
}

// customStatus holds a volume status coming from either the block or the
// instance API. Both enums are string-based, so they can be converted to
// customStatus and marshaled through the marshaler registered on this type
// (see instanceOrBlockVolumeStatusMarshalSpecs).
type customStatus string

type customPubNetworkInterface struct {
	MacAddress      string                                      `json:"mac_address"`
	SecurityGroupID string                                      `json:"security_group_id"`
	DNS             string                                      `json:"dns"`
	Status          instance.ServerPublicNetworkInterfaceStatus `json:"status"`
}

func buildCustomVolumes(ctx context.Context, server *instance.Server) ([]*customVolume, error) {
	volumes := make([]*customVolume, 0, len(server.Volumes))
	client := core.ExtractClient(ctx)
	blockAPI := block.NewAPI(client)

	for _, volume := range server.Volumes {
		customVol := &customVolume{
			ID: volume.ID,
		}

		blockVol, _ := blockAPI.GetVolume(&block.GetVolumeRequest{
			VolumeID: volume.ID,
			Zone:     server.Zone,
		}, scw.WithContext(ctx))
		if blockVol != nil {
			customVol.Name = blockVol.Name
			customVol.Size = blockVol.Size
			customVol.VolumeType = blockVol.Type
			customVol.Status = customStatus(blockVol.Status)
			customVol.CreatedAt = blockVol.CreatedAt
			customVol.UpdatedAt = blockVol.UpdatedAt
			if blockVol.Specs != nil && blockVol.Specs.PerfIops != nil {
				switch *blockVol.Specs.PerfIops {
				case 5000:
					customVol.IOPS = "5K"
				case 15000:
					customVol.IOPS = "15K"
				}
			}
		} else {
			instanceVol, err := instance.NewVolumeAPI(client).
				GetVolume(&instance.VolumeAPIGetVolumeRequest{
					VolumeID: volume.ID,
					Zone:     server.Zone,
				}, scw.WithContext(ctx))
			if err != nil {
				return nil, err
			}
			customVol.Name = instanceVol.Name
			customVol.Size = instanceVol.Size
			customVol.VolumeType = instanceVol.VolumeType.String()
			customVol.Status = customStatus(instanceVol.Status)
			customVol.CreatedAt = instanceVol.CreatedAt
			customVol.UpdatedAt = instanceVol.UpdatedAt
		}

		volumes = append(volumes, customVol)
	}

	return volumes, nil
}

type customPrivNetworkInterface struct {
	ID                 string                                       `json:"id"`
	MacAddress         string                                       `json:"mac_address"`
	PrivateNetworkName string                                       `json:"private_network_name"`
	PrivateNetworkID   string                                       `json:"private_network_id"`
	Status             instance.ServerPrivateNetworkInterfaceStatus `json:"status"`
	SecurityGroupID    string                                       `json:"security_group_id"`
	IPIDs              []string                                     `json:"ip_ids"`
}

func buildCustomPrivateNetworkInterfaces(
	ctx context.Context,
	server *instance.Server,
) ([]*customPrivNetworkInterface, error) {
	vpcAPI := vpc.NewAPI(core.ExtractClient(ctx))
	pnis := make([]*customPrivNetworkInterface, 0, len(server.PrivateNetworkInterfaces))

	for _, pni := range server.PrivateNetworkInterfaces {
		region, err := server.Zone.Region()
		if err != nil {
			return nil, err
		}
		pn, err := vpcAPI.GetPrivateNetwork(&vpc.GetPrivateNetworkRequest{
			PrivateNetworkID: pni.PrivateNetworkID,
			Region:           region,
		}, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}
		pnis = append(pnis, &customPrivNetworkInterface{
			ID:                 pni.ID,
			PrivateNetworkID:   pni.PrivateNetworkID,
			PrivateNetworkName: pn.Name,
			MacAddress:         pni.MacAddress,
			Status:             pni.Status,
			SecurityGroupID:    pni.SecurityGroupID,
			IPIDs:              pni.IPIDs,
		})
	}

	return pnis, nil
}

type customImage struct {
	Name string
}

func warnIfServerTypeIsDeprecated(ctx context.Context, server *instance.Server) []string {
	pcuProduct, err := fetchServerTypeFromPCU(ctx, server.ServerType, &server.Zone)
	if err != nil {
		return []string{
			fmt.Sprintf(
				"unable to determine lifecycle status for server-type %q: %s",
				server.ServerType,
				err.Error(),
			),
		}
	}

	if pcuProduct.EndOfLifeAt == nil {
		return nil
	}

	eosDate := pcuProduct.EndOfLifeAt.Format(time.DateOnly)
	warning := make([]string, 0, 2)
	warning = append(warning, terminal.Style(
		fmt.Sprintf(
			"Warning: server type %q will soon reach EndOfService",
			server.ServerType,
		),
		color.Bold,
		color.FgYellow,
	))

	compatibleTypes, err := instance.NewAPI(core.ExtractClient(ctx)).
		ListServerCompatibleTypes(&instance.ListServerCompatibleTypesRequest{
			Zone:     server.Zone,
			ServerID: server.ID,
			PageSize: new(uint32(5)),
		}, scw.WithContext(ctx))
	if err != nil {
		return warning
	}

	listSize := len(compatibleTypes.ServerTypes)
	compatibleTypesListString := strings.Builder{}
	for i, serverType := range compatibleTypes.ServerTypes {
		compatibleTypesListString.WriteString(serverType.Name)
		if i < listSize-1 {
			compatibleTypesListString.WriteString(", ")
		}
	}

	details := fmt.Sprintf(`
	Your Instance will reach End of Service by %s. You can check the exact date on the Scaleway console. We recommend that you migrate your Instance before that.
	Here are the %d best options for %q, ordered by relevance: [%s]
	You can check the full list of compatible server types:
		- on the Scaleway console
		- using the CLI command 'scw instance server get-compatible-types %s zone=%s'`,
		eosDate,
		listSize,
		server.ServerType,
		compatibleTypesListString.String(),
		server.ID,
		server.Zone,
	)

	return append(warning, details)
}

func fetchServerTypeFromPCU(
	ctx context.Context,
	serverType string,
	zone *scw.Zone,
) (*pcu.PublicCatalogProduct, error) {
	pcuAPI := pcu.NewPublicCatalogAPI(core.ExtractClient(ctx))

	pcuProduct, err := pcuAPI.ListPublicCatalogProducts(
		&pcu.PublicCatalogAPIListPublicCatalogProductsRequest{
			Page:     nil,
			PageSize: nil,
			ProductTypes: []pcu.ListPublicCatalogProductsRequestProductType{
				pcu.ListPublicCatalogProductsRequestProductTypeInstance,
			},
			Zone:   zone,
			APIIDs: []string{serverType},
		},
		scw.WithContext(ctx),
	)

	if pcuProduct == nil {
		return nil, fmt.Errorf(
			"expected exactly 1 product named %q from PCU, got 0 (nil result)",
			serverType,
		)
	} else if len(pcuProduct.Products) != 1 {
		return nil, fmt.Errorf(
			"expected exactly 1 product named %q from PCU, got %d",
			serverType,
			pcuProduct.TotalCount,
		)
	}

	return pcuProduct.Products[0], err
}

//
// Delete server
//

type withVolumes string

const (
	withVolumesNone  = withVolumes("none")
	withVolumesLocal = withVolumes("local")
	withVolumesBlock = withVolumes("block")
	withVolumesRoot  = withVolumes("root")
	withVolumesAll   = withVolumes("all")
)

// func deleteBlockVolume(ctx context.Context, volumeID, serverID string, zone scw.Zone) error {
//	client := core.ExtractClient(ctx)
//	instanceAPI := instance.NewAPI(client)
//
//	_, err := instanceAPI.DetachServerVolume(&instance.DetachServerVolumeRequest{
//		Zone:     zone,
//		ServerID: serverID,
//		VolumeID: volumeID,
//	}, scw.WithContext(ctx))
//	if err != nil {
//		return err
//	}
//
//	return block.NewAPI(core.ExtractClient(ctx)).DeleteVolume(&block.DeleteVolumeRequest{
//		Zone:     zone,
//		VolumeID: volumeID,
//	}, scw.WithContext(ctx))
//}
