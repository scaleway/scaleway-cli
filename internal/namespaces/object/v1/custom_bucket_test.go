package object_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"fmt"
	"math"
	"math/big"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/object/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
)

const (
	testBucketNameActionCreate = "-create"
	testBucketNameActionDelete = "-delete"
	testBucketNameActionGet    = "-get"
	testBucketNameActionUpdate = "-update"
)

func Test_BucketCreate(t *testing.T) {
	bucketName1 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionCreate)
	t.Run("Simple", core.Test(&core.TestConfig{
		Commands: object.GetCommands(),
		Cmd:      "scw object bucket create " + bucketName1,
		Check: core.TestCheckCombine(
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName1, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
		),
		AfterFunc: deleteBucket(bucketName1),
	}))

	bucketName2 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionCreate)

	t.Run("With tags", core.Test(&core.TestConfig{
		Commands: object.GetCommands(),
		Cmd: fmt.Sprintf(
			"scw object bucket create %s tags.0=\"key1=value1\" tags.1=\"key2=value2\"",
			bucketName2,
		),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName2, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag{
					{
						Key:   new("key1"),
						Value: new("value1"),
					},
					{
						Key:   new("key2"),
						Value: new("value2"),
					},
				}, bucket.Tags)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName2),
	}))

	bucketName3 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionCreate)

	t.Run("With versioning", core.Test(&core.TestConfig{
		Commands: object.GetCommands(),
		Cmd:      fmt.Sprintf("scw object bucket create %s enable-versioning=true", bucketName3),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName3, bucket.ID)
				assert.True(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName3),
	}))

	bucketName4 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionCreate)

	t.Run("With ACL", core.Test(&core.TestConfig{
		Commands: object.GetCommands(),
		Cmd:      fmt.Sprintf("scw object bucket create %s acl=authenticated-read", bucketName4),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName4, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				checkACL(t, "authenticated-read", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName4),
	}))

	bucketName5 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionCreate)

	t.Run("With s3-endpoint", core.Test(&core.TestConfig{
		Commands: object.GetCommands(),
		Cmd: fmt.Sprintf(
			"scw object bucket create %s s3-endpoint=https://s3.fr-par.scw.cloud",
			bucketName5,
		),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName5, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				assert.Equal(t, "https://s3.fr-par.scw.cloud", bucket.APIEndpoint)
				assert.Equal(t,
					fmt.Sprintf("https://%s.s3.fr-par.scw.cloud", bucketName5),
					bucket.BucketEndpoint,
				)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName5),
	}))

	bucketName6 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionCreate)

	t.Run("With s3-endpoint and s3-use-path-style", core.Test(&core.TestConfig{
		Commands: object.GetCommands(),
		Cmd: fmt.Sprintf(
			"scw object bucket create %s s3-endpoint=https://s3.fr-par.scw.cloud s3-use-path-style=true",
			bucketName6,
		),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName6, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				assert.Equal(t, "https://s3.fr-par.scw.cloud", bucket.APIEndpoint)
				assert.Equal(t,
					"https://s3.fr-par.scw.cloud/"+bucketName6,
					bucket.BucketEndpoint,
				)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName6),
	}))
}

func Test_BucketDelete(t *testing.T) {
	bucketName := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionDelete)

	t.Run("Simple", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucket(bucketName),
		Cmd:        "scw object bucket delete " + bucketName,
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
		),
	}))
}

func Test_BucketGet(t *testing.T) {
	bucketName1 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionGet)

	t.Run("Simple", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucket(bucketName1),
		Cmd:        "scw object bucket get " + bucketName1,
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(object.BucketGetResult)
				assert.Equal(t, bucketName1, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName1),
	}))

	bucketName2 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionGet)

	t.Run("With size", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucket(bucketName2),
		Cmd:        fmt.Sprintf("scw object bucket get %s with-size=true", bucketName2),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(object.BucketGetResult)
				assert.Equal(t, bucketName2, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
				assert.Equal(t, int64(0), *bucket.NbObjects)
				assert.Equal(t, int64(0), *bucket.NbParts)
				assert.Equal(t, new(scw.Size(0)), bucket.Size)
			},
		),
		AfterFunc: deleteBucket(bucketName2),
	}))

	bucketName3 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionGet)

	t.Run("With s3-endpoint and s3-use-path-style", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucket(bucketName3),
		Cmd: fmt.Sprintf(
			"scw object bucket get %s s3-endpoint=https://s3.fr-par.scw.cloud s3-use-path-style=true",
			bucketName3,
		),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(object.BucketGetResult)
				assert.Equal(t, bucketName3, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				assert.Equal(t, "https://s3.fr-par.scw.cloud", bucket.APIEndpoint)
				assert.Equal(t,
					"https://s3.fr-par.scw.cloud/"+bucketName3,
					bucket.BucketEndpoint,
				)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName3),
	}))

	bucketName4 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionGet)

	t.Run("With size and many objects", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucketWithManyObjects(t.Context(), bucketName4, 3000),
		Cmd:        fmt.Sprintf("scw object bucket get %s with-size=true", bucketName4),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(object.BucketGetResult)
				assert.Equal(t, bucketName4, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag(nil), bucket.Tags)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
				assert.Equal(t, int64(3000), *bucket.NbObjects)
				assert.Equal(t, int64(0), *bucket.NbParts)
				assert.Equal(t, scw.Size(3000).String(), bucket.Size.String())
			},
		),
		AfterFunc: deleteBucketWithObjects(bucketName4),
	}))
}

func Test_BucketList(t *testing.T) {
	bucketName1 := randomNameWithPrefix("cli-test-bucket-list")
	bucketName2 := randomNameWithPrefix("cli-test-bucket-list")

	t.Run("Simple", core.Test(&core.TestConfig{
		Commands: object.GetCommands(),
		BeforeFunc: core.BeforeFuncCombine(
			createBucket(bucketName1),
			createBucket(bucketName2),
		),
		Cmd: "scw object bucket list",
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
		),
		AfterFunc: core.AfterFuncCombine(
			deleteBucket(bucketName1),
			deleteBucket(bucketName2),
		),
	}))
}

func Test_BucketUpdate(t *testing.T) {
	bucketName1 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionUpdate)

	t.Run("Tags", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucket(bucketName1),
		Cmd:        fmt.Sprintf("scw object bucket update %s tags.0=\"key1=value1\"", bucketName1),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName1, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag{
					{
						Key:   new("key1"),
						Value: new("value1"),
					},
				}, bucket.Tags)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName1),
	}))

	bucketName2 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionUpdate)

	t.Run("All options", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucket(bucketName2),
		Cmd: fmt.Sprintf(
			"scw object bucket update %s enable-versioning=true acl=public-read-write tags.0=\"key1=value1\" tags.1=\"key2=value2\"",
			bucketName2,
		),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName2, bucket.ID)
				assert.True(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag{
					{
						Key:   new("key1"),
						Value: new("value1"),
					},
					{
						Key:   new("key2"),
						Value: new("value2"),
					},
				}, bucket.Tags)
				checkACL(t, "public-read-write", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName2),
	}))

	bucketName3 := randomNameWithPrefix(core.TestBucketNamePrefix + testBucketNameActionUpdate)

	t.Run("With s3-endpoint and s3-use-path-style", core.Test(&core.TestConfig{
		Commands:   object.GetCommands(),
		BeforeFunc: createBucket(bucketName3),
		Cmd: fmt.Sprintf(
			"scw object bucket update %s s3-endpoint=https://s3.fr-par.scw.cloud s3-use-path-style=true tags.0=\"key1=value1\"",
			bucketName3,
		),
		Check: core.TestCheckCombine(
			core.TestCheckS3Golden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				bucket := ctx.Result.(*object.BucketResponse).BucketInfo
				assert.Equal(t, bucketName3, bucket.ID)
				assert.False(t, bucket.EnableVersioning)
				assert.Equal(t, []types.Tag{
					{
						Key:   new("key1"),
						Value: new("value1"),
					},
				}, bucket.Tags)
				assert.Equal(t, "https://s3.fr-par.scw.cloud", bucket.APIEndpoint)
				assert.Equal(t,
					"https://s3.fr-par.scw.cloud/"+bucketName3,
					bucket.BucketEndpoint,
				)
				checkACL(t, "private", bucket.ACL, bucket.Owner)
			},
		),
		AfterFunc: deleteBucket(bucketName3),
	}))
}

func randomNameWithPrefix(prefix string) string {
	randomInt, err := rand.Int(rand.Reader, big.NewInt(math.MaxInt))
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%s-%d", prefix, randomInt)
}

func createBucket(name string) core.BeforeFunc {
	return core.ExecStoreBeforeCmd("Bucket", "scw object bucket create "+name)
}

func createBucketWithManyObjects(ctx context.Context, name string, count int) core.BeforeFunc {
	return core.BeforeFuncCombine(
		createBucket(name),
		core.BeforeFuncWhenUpdatingCassette(uploadManyObjects(name, count)),
	)
}

func uploadManyObjects(bucketName string, count int) core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		scwClient := ctx.Client

		accessKey, _ := scwClient.GetAccessKey()
		secretKey, _ := scwClient.GetSecretKey()
		projectID, _ := scwClient.GetDefaultProjectID()

		if accessKey == "" || secretKey == "" {
			return fmt.Errorf("missing S3 credentials to record cassette")
		}

		client := s3.New(s3.Options{
			Credentials: aws.CredentialsProviderFunc(func(_ context.Context) (aws.Credentials, error) {
				return aws.Credentials{
					AccessKeyID:     object.FormatAccessKey(accessKey, "", projectID),
					SecretAccessKey: secretKey,
				}, nil
			}),
			BaseEndpoint: aws.String("https://s3.fr-par.scw.cloud"),
			Region:       "fr-par",
		})

		for i := 0; i < count; i++ {
			key := fmt.Sprintf("object-%05d", i)
			_, err := client.PutObject(ctx.T.Context(), &s3.PutObjectInput{
				Bucket: aws.String(bucketName),
				Key:    aws.String(key),
				Body:   bytes.NewReader([]byte("x")),
			})
			if err != nil {
				return fmt.Errorf("could not upload %s: %w", key, err)
			}
		}

		return nil
	}
}

func deleteBucket(name string) core.AfterFunc {
	return core.ExecAfterCmd("scw object bucket delete " + name)
}

func deleteBucketWithObjects(name string) core.AfterFunc {
	return core.AfterFuncCombine(
		core.AfterFuncWhenUpdatingCassette(deleteBucketObjects(name)),
		deleteBucket(name),
	)
}

func deleteBucketObjects(name string) core.AfterFunc {
	return func(ctx *core.AfterFuncCtx) error {
		scwClient := ctx.Client

		accessKey, _ := scwClient.GetAccessKey()
		secretKey, _ := scwClient.GetSecretKey()
		projectID, _ := scwClient.GetDefaultProjectID()

		if accessKey == "" || secretKey == "" {
			return fmt.Errorf("missing S3 credentials to record cassette")
		}

		client := s3.New(s3.Options{
			Credentials: aws.CredentialsProviderFunc(func(_ context.Context) (aws.Credentials, error) {
				return aws.Credentials{
					AccessKeyID:     object.FormatAccessKey(accessKey, "", projectID),
					SecretAccessKey: secretKey,
				}, nil
			}),
			BaseEndpoint: aws.String("https://s3.fr-par.scw.cloud"),
			Region:       "fr-par",
		})

		paginator := s3.NewListObjectsV2Paginator(client, &s3.ListObjectsV2Input{
			Bucket: aws.String(name),
		})

		for paginator.HasMorePages() {
			page, err := paginator.NextPage(ctx.T.Context())
			if err != nil {
				return fmt.Errorf("list objects: %w", err)
			}
			if len(page.Contents) == 0 {
				continue
			}

			objects := make([]types.ObjectIdentifier, len(page.Contents))
			for i, obj := range page.Contents {
				objects[i] = types.ObjectIdentifier{Key: obj.Key}
			}

			out, err := client.DeleteObjects(ctx.T.Context(), &s3.DeleteObjectsInput{
				Bucket: aws.String(name),
				Delete: &types.Delete{
					Objects: objects,
					Quiet:   aws.Bool(true),
				},
			})
			if err != nil {
				return fmt.Errorf("delete objects batch: %w", err)
			}
			if len(out.Errors) > 0 {
				return fmt.Errorf("failed to delete %d objects (e.g. %s: %s)",
					len(out.Errors), *out.Errors[0].Key, *out.Errors[0].Message)
			}
		}

		return nil
	}
}

func checkACL(t *testing.T, expected string, actual []object.CustomS3ACLGrant, owner string) {
	t.Helper()
	grantsMap := make(map[types.Permission]string)
	for _, actualACL := range actual {
		if actualACL.Grantee == nil {
			t.Fatalf("ACL Grantee should not be nil")
		}
		grantsMap[actualACL.Permission] = *actualACL.Grantee
	}

	switch expected {
	case "private":
		assert.Len(t, grantsMap, 1)
		assert.Equal(t, owner, grantsMap["FULL_CONTROL"])
	case "public-read":
		assert.Len(t, grantsMap, 2)
		assert.Equal(t, owner, grantsMap["FULL_CONTROL"])
		assert.Equal(t, "AllUsers", grantsMap["READ"])
	case "public-read-write":
		assert.Len(t, grantsMap, 3)
		assert.Equal(t, owner, grantsMap["FULL_CONTROL"])
		assert.Equal(t, "AllUsers", grantsMap["READ"])
		assert.Equal(t, "AllUsers", grantsMap["WRITE"])
	case "authenticated-read":
		assert.Len(t, grantsMap, 2)
		assert.Equal(t, owner, grantsMap["FULL_CONTROL"])
		assert.Equal(t, "AuthenticatedUsers", grantsMap["READ"])
	}
}
