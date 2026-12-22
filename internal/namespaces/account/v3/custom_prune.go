package account

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"reflect"
	"sync"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/fetch"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

const (
	// pruneMaxWaves is the maximum number of deletion passes. Dependencies
	// between resources (e.g. a volume attached to a server) are handled by
	// retrying failed deletions once the resources they depend on are gone.
	pruneMaxWaves = 5

	// pruneFirstWaveDelay is the delay before the second wave. It doubles after
	// each wave to let asynchronous deletions (e.g. terminating servers) settle.
	pruneFirstWaveDelay = 10 * time.Second

	// pruneConcurrency bounds parallel DELETE calls to be gentle on API rate limits.
	pruneConcurrency = 10
)

// Prune statuses.
const (
	PruneStatusToDelete = "to-delete"
	PruneStatusDeleted  = "deleted"
	PruneStatusFailed   = "failed"
)

type PruneRequest struct {
	ProjectID *string  `arg:"project-id" json:"project_id"`
	Zones     []string `arg:"zones"      json:"zones"`
	Products  []string `arg:"products"   json:"products"`
	Force     bool     `arg:"force"      json:"force"`
	Recursive bool     `arg:"recursive"  json:"recursive"`
}

// PruneItem represents a single resource in the prune output.
type PruneItem struct {
	Locality string `human:"locality" json:"locality"`
	Product  string `human:"product"  json:"product"`
	Resource string `human:"resource" json:"resource"`
	ID       string `human:"id"       json:"id"`
	Name     string `human:"name"     json:"name,omitempty"`
	Status   string `human:"status"   json:"status"`
	Error    string `human:"error"    json:"error,omitempty"`
}

// PruneDeleteFunc deletes the resource described by a prune item.
type PruneDeleteFunc func(ctx context.Context, item PruneItem) error

func prune() *core.Command {
	return &core.Command{
		Short: `Delete all resources in a Project`,
		Long: `Delete all resources in a Project, across all zones and products (same coverage as ` + "`scw account project list-resources`" + `). The Project itself is kept: use ` + "`scw account project delete-with-resources`" + ` to delete it as well.

This command is destructive and runs in dry-run mode by default: it only lists the
resources that would be deleted. Pass force=true to actually delete them.

Deletions are attempted in waves to handle dependencies between resources (e.g. a
volume attached to a server can only be deleted once the server is gone), waiting
longer between each wave. Resources that cannot be deleted are reported with a failed
status and the last error returned by the API. Use the products and zones filters
to restrict the scope of the prune.

Non-empty Object Storage buckets cannot be deleted by the S3 API: pass
recursive=true to also delete their content (all object versions and in-progress
multipart uploads) before deleting them.`,
		Namespace: "account",
		Resource:  "project",
		Verb:      "prune",
		Groups:    []string{"workflow"},
		ArgsType:  reflect.TypeFor[PruneRequest](),
		ArgSpecs: append(
			resourceFilterArgSpecs(
				`Project ID of the Project to prune. If none is passed the default project ID will be used`,
			),
			&core.ArgSpec{
				Name:    "force",
				Short:   "Actually delete the resources. Without this flag the command only lists what would be deleted (dry-run)",
				Default: core.DefaultValueSetter("false"),
			},
			&core.ArgSpec{
				Name:    "recursive",
				Short:   "Also delete the content of container-like resources (e.g. empty Object Storage buckets before deleting them)",
				Default: core.DefaultValueSetter("false"),
			},
		),
		Run: runPrune,
		View: &core.View{
			Fields: []*core.ViewField{
				{FieldName: "Locality"},
				{FieldName: "Product"},
				{FieldName: "Resource"},
				{FieldName: "ID"},
				{FieldName: "Name"},
				{FieldName: "Status"},
				{FieldName: "Error"},
			},
		},
	}
}

func runPrune(ctx context.Context, argsI any) (any, error) {
	request := argsI.(*PruneRequest)

	// Fetchers do not filter by Project when the project ID is empty: pruning
	// would then delete resources of every Project the API key has access to.
	if request.ProjectID == nil || *request.ProjectID == "" {
		return nil, &core.CliError{
			Err:  errors.New("a project ID is required to prune a Project"),
			Hint: "Pass a non-empty project-id or configure a default project ID with `scw init`.",
		}
	}

	zones := ResolveZones(request.Zones)
	products := ResolveProducts(request.Products)
	if len(zones) == 0 || len(products) == 0 {
		return []PruneItem{}, nil
	}

	resources := FetchAllResources(ctx, zones, products, *request.ProjectID)

	items := make([]PruneItem, len(resources))
	for i, r := range resources {
		items[i] = PruneItem{
			Locality: r.Locality,
			Product:  r.Product,
			Resource: r.Resource,
			ID:       r.ID,
			Name:     r.Name,
			Status:   PruneStatusToDelete,
		}
	}

	if request.Force {
		firstDelay := pruneFirstWaveDelay
		if core.DefaultRetryInterval != nil {
			firstDelay = *core.DefaultRetryInterval
		}

		Pruner{
			Delete: deleteRegistered(*request.ProjectID, fetch.DeleteOptions{
				Recursive: request.Recursive,
			}),
			FirstDelay: firstDelay,
			Logf:       core.ExtractLogger(ctx).Infof,
		}.Prune(ctx, items)
	}

	return items, nil
}

// deleteRegistered returns a PruneDeleteFunc using the deleters registered in
// the fetch package for the given Project.
func deleteRegistered(projectID string, opts fetch.DeleteOptions) PruneDeleteFunc {
	return func(ctx context.Context, item PruneItem) error {
		key := item.Product + "-" + item.Resource

		deleteFn, ok := fetch.GetDeleter(key)
		if !ok {
			return fmt.Errorf("no deleter registered for product %s", key)
		}

		return deleteFn(ctx, item.Locality, projectID, item.ID, opts)
	}
}

// Pruner deletes prune items in waves. Failed deletions are retried after
// FirstDelay, then twice as long after each wave. It stops after pruneMaxWaves,
// or once two consecutive waves deleted nothing (a single empty wave may only
// mean asynchronous deletions are still running).
type Pruner struct {
	Delete     PruneDeleteFunc
	FirstDelay time.Duration
	Logf       func(format string, args ...any) // optional
}

// Prune deletes all items and updates their Status and Error.
func (p Pruner) Prune(ctx context.Context, items []PruneItem) {
	pending := make([]int, len(items))
	for i := range pending {
		pending[i] = i
	}

	delay := p.FirstDelay
	progressed := false

	for wave := 1; len(pending) > 0; wave++ {
		var deleted int
		deleted, pending = deleteWave(ctx, items, pending, p.Delete)

		if len(pending) == 0 || wave == pruneMaxWaves || (deleted == 0 && !progressed) {
			break
		}
		progressed = deleted > 0

		if p.Logf != nil {
			p.Logf(
				"%d resource(s) could not be deleted yet (probably dependencies), retrying in %s\n",
				len(pending), delay,
			)
		}

		if err := sleep(ctx, delay); err != nil {
			for _, i := range pending {
				items[i].Error = err.Error()
			}

			break
		}
		delay *= 2
	}

	for _, i := range pending {
		items[i].Status = PruneStatusFailed
	}
}

// deleteWave concurrently deletes the items at the pending indexes. It returns
// the number of deleted items and the indexes of the ones that failed, whose
// Error is set to the returned error.
func deleteWave(
	ctx context.Context,
	items []PruneItem,
	pending []int,
	deleteFn PruneDeleteFunc,
) (deleted int, failed []int) {
	var (
		mu  sync.Mutex
		wg  sync.WaitGroup
		sem = make(chan struct{}, pruneConcurrency)
	)

	for _, i := range pending {
		wg.Go(func() {
			sem <- struct{}{}
			defer func() { <-sem }()

			// Each goroutine only writes its own item: no lock needed for items.
			err := deleteFn(ctx, items[i])
			gone := err == nil || IsNotFoundError(err)
			switch {
			case err == nil:
				items[i].Status, items[i].Error = PruneStatusDeleted, ""
			case gone:
				items[i].Status, items[i].Error = PruneStatusDeleted, "already deleted"
			default:
				items[i].Error = err.Error()
			}

			mu.Lock()
			defer mu.Unlock()
			if gone {
				deleted++
			} else {
				failed = append(failed, i)
			}
		})
	}

	wg.Wait()

	return deleted, failed
}

func sleep(ctx context.Context, d time.Duration) error {
	timer := time.NewTimer(d)
	defer timer.Stop()

	select {
	case <-timer.C:
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

// IsNotFoundError reports whether the error means the resource is already gone.
func IsNotFoundError(err error) bool {
	if _, ok := errors.AsType[*scw.ResourceNotFoundError](err); ok {
		return true
	}

	responseErr, ok := errors.AsType[*scw.ResponseError](err)

	return ok && responseErr.StatusCode == http.StatusNotFound
}
