package object

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type FetchBuckets struct{}

func (f *FetchBuckets) Namespace() string {
	if cmd := objectBucket(); cmd != nil {
		return cmd.Namespace
	}

	return "object"
}

func (f *FetchBuckets) Resource() string {
	if cmd := objectBucket(); cmd != nil {
		return cmd.Resource
	}

	return "bucket"
}

func (f *FetchBuckets) LocalityType() fetch.LocalityType {
	return fetch.LocalityTypeRegion
}

// Fetch fetches all object storage buckets in a given region.
func (f *FetchBuckets) Fetch(
	ctx context.Context,
	region scw.Region,
	projectID string,
) ([]fetch.ResourceResult, error) {
	s3Client, err := S3Args{Region: region, ProjectID: projectID}.NewS3Client(ctx)
	if err != nil {
		return nil, err
	}

	resp, err := s3Client.ListBuckets(ctx, &s3.ListBucketsInput{})
	if err != nil {
		if fetch.ShouldIgnoreError(err) {
			return nil, nil
		}

		return nil, fmt.Errorf("could not list buckets: %w", err)
	}

	results := make([]fetch.ResourceResult, 0, len(resp.Buckets))
	for _, bucket := range resp.Buckets {
		bucketName := aws.ToString(bucket.Name)
		results = append(results, fetch.ResourceResult{
			Locality: region.String(),
			ID:       bucketName,
			Name:     bucketName,
		})
	}

	return results, nil
}
