package instance

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/instance/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type DeleteServers struct{ FetchServers }

// Delete deletes an instance in a given zone.
// Running servers are terminated so attached volumes and reserved IPs are deleted as well.
func (d *DeleteServers) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := instance.NewAPI(client)

	server, err := api.GetServer(&instance.GetServerRequest{
		Zone:     zone,
		ServerID: id,
	}, scw.WithContext(ctx))
	if err != nil {
		return err
	}

	if server.Server.State == instance.ServerStateRunning {
		_, err := api.ServerAction(&instance.ServerActionRequest{
			Zone:     zone,
			ServerID: id,
			Action:   instance.ServerActionTerminate,
		}, scw.WithContext(ctx))
		if err != nil {
			return err
		}

		return nil
	}

	return api.DeleteServer(&instance.DeleteServerRequest{
		Zone:     zone,
		ServerID: id,
	}, scw.WithContext(ctx))
}

type DeleteIPs struct{ FetchIPs }

// Delete deletes an instance IP in a given zone.
func (d *DeleteIPs) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := instance.NewAPI(client)

	return api.DeleteIP(&instance.DeleteIPRequest{
		Zone: zone,
		IP:   id,
	}, scw.WithContext(ctx))
}

type DeleteVolumes struct{ FetchVolumes }

// Delete deletes an instance volume in a given zone.
func (d *DeleteVolumes) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := instance.NewAPI(client)

	return api.DeleteVolume(&instance.DeleteVolumeRequest{
		Zone:     zone,
		VolumeID: id,
	}, scw.WithContext(ctx))
}

type DeleteSnapshots struct{ FetchSnapshots }

// Delete deletes an instance snapshot in a given zone.
func (d *DeleteSnapshots) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := instance.NewAPI(client)

	return api.DeleteSnapshot(&instance.DeleteSnapshotRequest{
		Zone:       zone,
		SnapshotID: id,
	}, scw.WithContext(ctx))
}

type DeleteSecurityGroups struct{ FetchSecurityGroups }

// Delete deletes an instance security group in a given zone.
func (d *DeleteSecurityGroups) Delete(
	ctx context.Context,
	zone scw.Zone,
	_ string,
	id string,
	_ fetch.DeleteOptions,
) error {
	client := core.ExtractClient(ctx)
	api := instance.NewAPI(client)

	return api.DeleteSecurityGroup(&instance.DeleteSecurityGroupRequest{
		Zone:            zone,
		SecurityGroupID: id,
	}, scw.WithContext(ctx))
}
