package rdb

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/api/rdb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type FetchInstances struct{}

func (f *FetchInstances) Namespace() string {
	return rdbInstance().Namespace
}

func (f *FetchInstances) Resource() string {
	return rdbInstance().Resource
}

func (f *FetchInstances) LocalityType() fetch.LocalityType {
	return fetch.LocalityTypeRegion
}

// Fetch fetches all RDB instances in a given region.
func (f *FetchInstances) Fetch(
	ctx context.Context,
	region scw.Region,
	projectID string,
) ([]fetch.ResourceResult, error) {
	client := core.ExtractClient(ctx)
	api := rdb.NewAPI(client)

	req := &rdb.ListInstancesRequest{
		Region: region,
	}
	if projectID != "" {
		req.ProjectID = &projectID
	}

	resp, err := api.ListInstances(req, scw.WithAllPages(), scw.WithContext(ctx))
	if err != nil {
		if fetch.ShouldIgnoreError(err) {
			return nil, nil
		}

		return nil, err
	}

	results := make([]fetch.ResourceResult, 0, len(resp.Instances))
	for _, inst := range resp.Instances {
		results = append(results, fetch.ResourceResult{
			Locality: region.String(),
			ID:       inst.ID,
			Name:     inst.Name,
		})
	}

	return results, nil
}

type FetchBackups struct{}

func (f *FetchBackups) Namespace() string {
	return rdbBackup().Namespace
}

func (f *FetchBackups) Resource() string {
	return rdbBackup().Resource
}

func (f *FetchBackups) LocalityType() fetch.LocalityType {
	return fetch.LocalityTypeRegion
}

// Fetch fetches all RDB database backups in a given region.
func (f *FetchBackups) Fetch(
	ctx context.Context,
	region scw.Region,
	projectID string,
) ([]fetch.ResourceResult, error) {
	client := core.ExtractClient(ctx)
	api := rdb.NewAPI(client)

	req := &rdb.ListDatabaseBackupsRequest{
		Region: region,
	}
	if projectID != "" {
		req.ProjectID = &projectID
	}

	resp, err := api.ListDatabaseBackups(req, scw.WithAllPages(), scw.WithContext(ctx))
	if err != nil {
		if fetch.ShouldIgnoreError(err) {
			return nil, nil
		}

		return nil, err
	}

	results := make([]fetch.ResourceResult, 0, len(resp.DatabaseBackups))
	for _, backup := range resp.DatabaseBackups {
		results = append(results, fetch.ResourceResult{
			Locality: region.String(),
			ID:       backup.ID,
			Name:     backup.Name,
		})
	}

	return results, nil
}

type FetchSnapshots struct{}

func (f *FetchSnapshots) Namespace() string {
	return rdbSnapshot().Namespace
}

func (f *FetchSnapshots) Resource() string {
	return rdbSnapshot().Resource
}

func (f *FetchSnapshots) LocalityType() fetch.LocalityType {
	return fetch.LocalityTypeRegion
}

// Fetch fetches all RDB snapshots in a given region.
func (f *FetchSnapshots) Fetch(
	ctx context.Context,
	region scw.Region,
	projectID string,
) ([]fetch.ResourceResult, error) {
	client := core.ExtractClient(ctx)
	api := rdb.NewAPI(client)

	req := &rdb.ListSnapshotsRequest{
		Region: region,
	}
	if projectID != "" {
		req.ProjectID = &projectID
	}

	resp, err := api.ListSnapshots(req, scw.WithAllPages(), scw.WithContext(ctx))
	if err != nil {
		if fetch.ShouldIgnoreError(err) {
			return nil, nil
		}

		return nil, err
	}

	results := make([]fetch.ResourceResult, 0, len(resp.Snapshots))
	for _, snapshot := range resp.Snapshots {
		results = append(results, fetch.ResourceResult{
			Locality: region.String(),
			ID:       snapshot.ID,
			Name:     snapshot.Name,
		})
	}

	return results, nil
}
