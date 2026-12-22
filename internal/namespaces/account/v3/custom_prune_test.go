package account_test

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"math"
	"math/big"
	"net/http"
	"sync"
	"testing"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	"github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/commands"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	account "github.com/scaleway/scaleway-cli/v2/internal/namespaces/account/v3"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/instance/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/lb/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/object/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/rdb/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/vpc/v2"
	accountSDK "github.com/scaleway/scaleway-sdk-go/api/account/v3"
	rdbSDK "github.com/scaleway/scaleway-sdk-go/api/rdb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_Prune(t *testing.T) {
	t.Run("Force", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			account.GetCommands(),
			instance.GetCommands(),
			lb.GetCommands(),
			rdb.GetCommands(),
			vpc.GetCommands(),
		),
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd("Project", "scw account project create name=cli-test-prune"),
			// A new Project takes a few seconds to be known by the other APIs.
			core.BeforeFuncWhenUpdatingCassette(func(_ *core.BeforeFuncCtx) error {
				time.Sleep(30 * time.Second)

				return nil
			}),
			core.ExecStoreBeforeCmd(
				"VPC",
				"scw vpc vpc create name=cli-test-prune project-id={{ .Project.ID }}",
			),
			core.ExecStoreBeforeCmd(
				"PN",
				"scw vpc private-network create name=cli-test-prune vpc-id={{ .VPC.ID }} project-id={{ .Project.ID }}",
			),
			core.ExecStoreBeforeCmd(
				"Server",
				"scw instance server create type=DEV1-S image=ubuntu_noble name=cli-test-prune project-id={{ .Project.ID }} --wait",
			),
			core.ExecBeforeCmd(
				"scw instance private-nic create server-id={{ .Server.ID }} private-network-id={{ .PN.ID }}",
			),
			core.ExecStoreBeforeCmd(
				"LB",
				"scw lb lb create name=cli-test-prune project-id={{ .Project.ID }} --wait",
			),
			core.ExecBeforeCmd(
				"scw lb private-network attach {{ .LB.ID }} private-network-id={{ .PN.ID }}",
			),
			core.ExecStoreBeforeCmd(
				"RDB",
				"scw rdb instance create node-type=DB-DEV-S volume-type=sbs_5k volume-size=5GB name=cli-test-prune engine=PostgreSQL-15 user-name=foobar password=S3cr3tPassw0rd! project-id={{ .Project.ID }} --wait",
			),
			// The Database Instance is reported ready before it accepts backups.
			core.BeforeFuncWhenUpdatingCassette(func(_ *core.BeforeFuncCtx) error {
				time.Sleep(time.Minute)

				return nil
			}),
			core.ExecBeforeCmd(
				"scw rdb backup create name=cli-test-prune instance-id={{ .RDB.ID }} database-name=rdb --wait",
			),
			core.ExecStoreBeforeCmd(
				"Snapshot",
				"scw rdb snapshot create name=cli-test-prune instance-id={{ .RDB.ID }}",
			),
			waitForRDBSnapshot,
		),
		Cmd: "scw account project prune {{ .Project.ID }} zones.0=fr-par-1 force=true",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				items, ok := ctx.Result.([]account.PruneItem)
				if !assert.True(t, ok, "unexpected result type %T", ctx.Result) {
					return
				}
				assert.NotEmpty(t, items)
				for _, item := range items {
					assert.Equal(t, account.PruneStatusDeleted, item.Status,
						"%s-%s %s: %s", item.Product, item.Resource, item.ID, item.Error)
				}
			},
		),
		AfterFunc: core.AfterFuncWhenUpdatingCassette(deleteProjectWhenEmpty),
	}))

	// Test_PruneRecursive creates a Project holding an Object Storage bucket
	// with several object versions and prunes it with recursive=true, which
	// must delete the content of the bucket before the bucket itself.
	t.Run("Recursive", core.Test(&core.TestConfig{
		Commands: core.NewCommandsMerge(
			account.GetCommands(),
			object.GetCommands(),
		),
		BeforeFunc: core.BeforeFuncCombine(
			core.ExecStoreBeforeCmd(
				"Project",
				"scw account project create name=cli-test-prune-recursive",
			),
			// A new Project takes a few seconds to be known by the other APIs.
			core.BeforeFuncWhenUpdatingCassette(func(_ *core.BeforeFuncCtx) error {
				time.Sleep(30 * time.Second)

				return nil
			}),
			// The bucket and its objects are created through a live S3 client,
			// outside the recorded command flow: only create them when
			// recording. The prune replays the recorded S3 interactions.
			core.BeforeFuncWhenUpdatingCassette(createBucketWithObjectVersions),
		),
		Cmd: "scw account project prune {{ .Project.ID }} zones.0=fr-par-1 products.0=object-bucket force=true recursive=true",
		Check: core.TestCheckCombine(
			core.TestCheckGolden(),
			core.TestCheckExitCode(0),
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				items, ok := ctx.Result.([]account.PruneItem)
				if !assert.True(t, ok, "unexpected result type %T", ctx.Result) {
					return
				}
				assert.NotEmpty(t, items)
				for _, item := range items {
					assert.Equal(t, account.PruneStatusDeleted, item.Status,
						"%s-%s %s: %s", item.Product, item.Resource, item.ID, item.Error)
				}
			},
		),
		AfterFunc: core.AfterFuncWhenUpdatingCassette(deleteProjectWhenEmpty),
	}))
}

// createBucketWithObjectVersions creates a bucket holding two versions of an
// object and another object, using the S3 API of the Project.
func createBucketWithObjectVersions(ctx *core.BeforeFuncCtx) error {
	project := ctx.Meta["Project"].(*accountSDK.Project)

	s3Client, err := newPruneTestS3Client(ctx.T.Context(), ctx.Client, project.ID)
	if err != nil {
		return err
	}

	bucketName := randomPruneBucketName()

	_, err = s3Client.CreateBucket(ctx.T.Context(), &s3.CreateBucketInput{
		Bucket: aws.String(bucketName),
	})
	if err != nil {
		return err
	}

	// Versioned bucket, so the prune must delete object versions.
	_, err = s3Client.PutBucketVersioning(ctx.T.Context(), &s3.PutBucketVersioningInput{
		Bucket: aws.String(bucketName),
		VersioningConfiguration: &types.VersioningConfiguration{
			Status: types.BucketVersioningStatusEnabled,
		},
	})
	if err != nil {
		return err
	}

	for _, object := range []struct{ key, content string }{
		{"object.txt", "some content"},
		// A second version of the same key: the prune must delete both versions.
		{"object.txt", "some updated content"},
		{"another.txt", "another object"},
	} {
		_, err = s3Client.PutObject(ctx.T.Context(), &s3.PutObjectInput{
			Bucket: aws.String(bucketName),
			Key:    aws.String(object.key),
			Body:   bytes.NewReader([]byte(object.content)),
		})
		if err != nil {
			return err
		}
	}

	return nil
}

// newPruneTestS3Client returns an S3 client scoped to the given Project.
func newPruneTestS3Client(
	ctx context.Context,
	scwClient *scw.Client,
	projectID string,
) (*s3.Client, error) {
	ctx = core.InjectMeta(ctx, &core.Meta{
		Client:    scwClient,
		BuildInfo: &core.BuildInfo{Version: version.Must(version.NewSemver("0.0.0"))},
	})

	return object.S3Args{Region: scw.RegionFrPar, ProjectID: projectID}.NewS3Client(ctx)
}

// randomPruneBucketName returns a bucket name normalized in goldens by
// uniformBucketNames (cli-test-bucket-prune-01234567890123456789).
func randomPruneBucketName() string {
	randomInt, err := rand.Int(rand.Reader, big.NewInt(math.MaxInt))
	if err != nil {
		return ""
	}

	return fmt.Sprintf("%s-%s-%020d", core.TestBucketNamePrefix, "prune", randomInt)
}

// waitForRDBSnapshot waits for the RDB snapshot to be ready, as the CLI has no
// wait command for snapshots.
func waitForRDBSnapshot(ctx *core.BeforeFuncCtx) error {
	snapshot := ctx.Meta["Snapshot"].(*rdbSDK.Snapshot)

	_, err := rdbSDK.NewAPI(ctx.Client).WaitForSnapshot(&rdbSDK.WaitForSnapshotRequest{
		Region:        snapshot.Region,
		SnapshotID:    snapshot.ID,
		RetryInterval: core.DefaultRetryInterval,
	})

	return err
}

// deleteProjectWhenEmpty deletes the test Project, retrying while the
// asynchronous deletions triggered by the prune are still running.
func deleteProjectWhenEmpty(ctx *core.AfterFuncCtx) error {
	projectID := ctx.Meta["Project"].(*accountSDK.Project).ID
	api := accountSDK.NewProjectAPI(ctx.Client)

	var err error
	for range 30 {
		err = api.DeleteProject(&accountSDK.ProjectAPIDeleteProjectRequest{ProjectID: projectID})
		if err == nil {
			return nil
		}
		time.Sleep(30 * time.Second)
	}

	return fmt.Errorf("project %s still not empty, clean it up manually: %w", projectID, err)
}

type noRequestTransport struct{ t *testing.T }

func (tr noRequestTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	tr.t.Errorf("unexpected request: %s %s", req.Method, req.URL)

	return nil, errors.New("no request expected")
}

// Test_PruneWithoutProject checks that prune refuses to run without a project
// ID, as it would otherwise delete the resources of every Project.
func Test_PruneWithoutProject(t *testing.T) {
	check := core.TestCheckCombine(
		core.TestCheckGolden(),
		core.TestCheckExitCode(1),
	)

	t.Run("EmptyArgument", core.Test(&core.TestConfig{
		Commands: account.GetCommands(),
		Cmd:      "scw account project prune project-id= force=true",
		Check:    check,
	}))

	t.Run("NoDefaultProject", func(t *testing.T) {
		client, err := scw.NewClient(
			scw.WithAuth("SCWXXXXXXXXXXXXXXXXX", "11111111-1111-1111-1111-111111111111"),
			scw.WithDefaultOrganizationID("11111111-1111-1111-1111-111111111111"),
			scw.WithHTTPClient(&http.Client{Transport: noRequestTransport{t: t}}),
		)
		require.NoError(t, err)

		core.Test(&core.TestConfig{
			Commands: account.GetCommands(),
			Client:   client,
			Cmd:      "scw account project prune force=true",
			Check:    check,
		})(t)
	})
}

// TestPruneCoversAllProducts ensures every product listed by list-resources can be pruned.
func TestPruneCoversAllProducts(t *testing.T) {
	commands.GetCommands(t.Context())

	productKeys := fetch.AllProductKeys()
	assert.NotEmpty(t, productKeys)

	for _, key := range productKeys {
		_, ok := fetch.GetDeleter(key)
		assert.True(t, ok, "product %q can be listed but not deleted", key)
	}
}

// fakeAPI simulates deletions: each ID maps to the errors returned by its
// successive delete calls; once exhausted, deletion succeeds.
type fakeAPI struct {
	mu     sync.Mutex
	errs   map[string][]error
	calls  map[string]int
	cancel context.CancelFunc
}

func (f *fakeAPI) delete(_ context.Context, item account.PruneItem) error {
	f.mu.Lock()
	defer f.mu.Unlock()

	if f.calls == nil {
		f.calls = map[string]int{}
	}
	f.calls[item.ID]++

	if f.cancel != nil {
		f.cancel()
	}

	errs := f.errs[item.ID]
	if len(errs) == 0 {
		return nil
	}
	f.errs[item.ID] = errs[1:]

	return errs[0]
}

func pruneItems(ids ...string) []account.PruneItem {
	items := make([]account.PruneItem, len(ids))
	for i, id := range ids {
		items[i] = account.PruneItem{ID: id, Status: account.PruneStatusToDelete}
	}

	return items
}

func TestPruner(t *testing.T) {
	errInUse := errors.New("resource is in use")
	errDenied := errors.New("permission denied")

	tests := []struct {
		name          string
		errs          map[string][]error
		wantStatus    map[string]string
		wantError     map[string]string
		wantCallsByID map[string]int
	}{
		{
			name: "all deleted in one wave",
			wantStatus: map[string]string{
				"a": account.PruneStatusDeleted,
				"b": account.PruneStatusDeleted,
			},
			wantCallsByID: map[string]int{"a": 1, "b": 1},
		},
		{
			name: "already deleted resource",
			errs: map[string][]error{"a": {&scw.ResourceNotFoundError{}}},
			wantStatus: map[string]string{
				"a": account.PruneStatusDeleted,
				"b": account.PruneStatusDeleted,
			},
			wantError: map[string]string{"a": "already deleted"},
		},
		{
			name: "dependency deleted in a later wave",
			errs: map[string][]error{"b": {errInUse}},
			wantStatus: map[string]string{
				"a": account.PruneStatusDeleted,
				"b": account.PruneStatusDeleted,
			},
			wantCallsByID: map[string]int{"a": 1, "b": 2},
		},
		{
			name: "one empty wave is retried while async deletions settle",
			errs: map[string][]error{"b": {errInUse, errInUse}},
			wantStatus: map[string]string{
				"a": account.PruneStatusDeleted,
				"b": account.PruneStatusDeleted,
			},
			wantCallsByID: map[string]int{"b": 3},
		},
		{
			name: "two empty waves stop the prune and keep the API error",
			errs: map[string][]error{"b": {errInUse, errInUse, errDenied, errDenied}},
			wantStatus: map[string]string{
				"a": account.PruneStatusDeleted,
				"b": account.PruneStatusFailed,
			},
			wantError:     map[string]string{"b": "permission denied"},
			wantCallsByID: map[string]int{"b": 3},
		},
		{
			name: "nothing deletable stops after the first wave",
			errs: map[string][]error{
				"a": {errDenied, errDenied},
				"b": {errDenied, errDenied},
			},
			wantStatus: map[string]string{
				"a": account.PruneStatusFailed,
				"b": account.PruneStatusFailed,
			},
			wantError:     map[string]string{"a": "permission denied", "b": "permission denied"},
			wantCallsByID: map[string]int{"a": 1, "b": 1},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			api := &fakeAPI{errs: tt.errs}
			items := pruneItems("a", "b")

			account.Pruner{Delete: api.delete}.Prune(t.Context(), items)

			for _, item := range items {
				assert.Equal(t, tt.wantStatus[item.ID], item.Status, "status of %s", item.ID)
				assert.Equal(t, tt.wantError[item.ID], item.Error, "error of %s", item.ID)
			}
			for id, calls := range tt.wantCallsByID {
				assert.Equal(t, calls, api.calls[id], "delete calls for %s", id)
			}
		})
	}
}

func TestPrunerCanceled(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	api := &fakeAPI{
		errs:   map[string][]error{"b": {errors.New("resource is in use")}},
		cancel: cancel,
	}
	items := pruneItems("a", "b")

	account.Pruner{Delete: api.delete, FirstDelay: time.Hour}.Prune(ctx, items)

	assert.Equal(t, account.PruneStatusDeleted, items[0].Status)
	assert.Equal(t, account.PruneStatusFailed, items[1].Status)
	assert.Equal(t, context.Canceled.Error(), items[1].Error)
}

func TestIsNotFoundError(t *testing.T) {
	assert.False(t, account.IsNotFoundError(nil))
	assert.False(t, account.IsNotFoundError(errors.New("resource not found")))
	assert.True(t, account.IsNotFoundError(&scw.ResourceNotFoundError{}))
	assert.True(t, account.IsNotFoundError(&scw.ResponseError{StatusCode: 404}))
	assert.False(t, account.IsNotFoundError(&scw.ResponseError{StatusCode: 409}))
}
