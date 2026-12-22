package object

import (
	"context"
	"fmt"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// maxBatchDeleteObjects is the maximum number of keys accepted by the S3
// multi-object delete API.
const maxBatchDeleteObjects = 1000

type DeleteBuckets struct{ FetchBuckets }

// Delete deletes an object storage bucket in a given region.
// The bucket must be empty, otherwise the S3 API returns an error: use
// DeleteOptions.Recursive to also delete the content of the bucket.
func (d *DeleteBuckets) Delete(
	ctx context.Context,
	region scw.Region,
	projectID string,
	id string,
	opts fetch.DeleteOptions,
) error {
	s3Client, err := S3Args{Region: region, ProjectID: projectID}.NewS3Client(ctx)
	if err != nil {
		return err
	}

	// The ID of a bucket is its name.
	if opts.Recursive {
		if err := emptyBucket(ctx, s3Client, id); err != nil {
			return err
		}
	}

	_, err = s3Client.DeleteBucket(ctx, &s3.DeleteBucketInput{
		Bucket: aws.String(id),
	})

	return err
}

// emptyBucket deletes all the content of a bucket: every version and delete
// marker of every object, and every in-progress multipart upload, so that the
// bucket can be deleted.
func emptyBucket(ctx context.Context, client *s3.Client, name string) error {
	if err := deleteAllObjectVersions(ctx, client, name); err != nil {
		return err
	}

	return abortAllMultipartUploads(ctx, client, name)
}

// deleteAllObjectVersions deletes every object version and delete marker,
// including the ones of unversioned buckets. Versions are deleted in batches of
// maxBatchDeleteObjects, retrying until the listing is empty.
func deleteAllObjectVersions(ctx context.Context, client *s3.Client, name string) error {
	for {
		identifiers := make([]types.ObjectIdentifier, 0, maxBatchDeleteObjects)
		paginator := s3.NewListObjectVersionsPaginator(client, &s3.ListObjectVersionsInput{
			Bucket: aws.String(name),
		})

		for paginator.HasMorePages() && len(identifiers) < maxBatchDeleteObjects {
			page, err := paginator.NextPage(ctx)
			if err != nil {
				return fmt.Errorf("could not list objects of bucket %s: %w", name, err)
			}

			for _, version := range page.Versions {
				identifiers = append(identifiers, types.ObjectIdentifier{
					Key:       version.Key,
					VersionId: version.VersionId,
				})
			}

			for _, marker := range page.DeleteMarkers {
				identifiers = append(identifiers, types.ObjectIdentifier{
					Key:       marker.Key,
					VersionId: marker.VersionId,
				})
			}
		}

		if len(identifiers) == 0 {
			return nil
		}

		_, err := client.DeleteObjects(ctx, &s3.DeleteObjectsInput{
			Bucket: aws.String(name),
			Delete: &types.Delete{
				Objects: identifiers,
				Quiet:   aws.Bool(true),
			},
		})
		if err != nil {
			return fmt.Errorf("could not delete objects of bucket %s: %w", name, err)
		}
	}
}

// abortAllMultipartUploads aborts every in-progress multipart upload, as they
// prevent bucket deletion.
func abortAllMultipartUploads(ctx context.Context, client *s3.Client, name string) error {
	paginator := s3.NewListMultipartUploadsPaginator(client, &s3.ListMultipartUploadsInput{
		Bucket: aws.String(name),
	})

	for paginator.HasMorePages() {
		page, err := paginator.NextPage(ctx)
		if err != nil {
			return fmt.Errorf("could not list multipart uploads of bucket %s: %w", name, err)
		}

		for _, upload := range page.Uploads {
			_, err := client.AbortMultipartUpload(ctx, &s3.AbortMultipartUploadInput{
				Bucket:   aws.String(name),
				Key:      upload.Key,
				UploadId: upload.UploadId,
			})
			if err != nil {
				return fmt.Errorf("could not abort multipart upload of bucket %s: %w", name, err)
			}
		}
	}

	return nil
}
