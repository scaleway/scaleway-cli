package instance

import (
	"context"
	"fmt"
	"strconv"
	"strings"

	"github.com/dustin/go-humanize"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-sdk-go/api/block/v1"
	instance "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
	"github.com/scaleway/scaleway-sdk-go/namegenerator"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/scaleway/scaleway-sdk-go/validation"
)

// testServerBlockVolumesSizes(nil, 20*scw.GB),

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

		//if args.Image == "" {
		//	warnings = append(warnings, "no image definition was found for the root volume")
		//	if volumeReq.NewVolume != nil {
		//		volumeReq.NewVolume.Name = namegenerator.GetRandomName("cli-srv-vol")
		//	}
		//} else {
		//	volumeReq.NewVolume.ImageLabel = &args.Image
		//	volumeReq.NewVolume.Name = args.Image
		//}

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
