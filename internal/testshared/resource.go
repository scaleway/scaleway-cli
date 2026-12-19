// Package testshared provides helpers to share a cloud resource
// between tests of the same binary: the resource is created once by its
// first consumer, the creation is replayed to the other consumers (see
// internal/vcr), and the resource is destroyed when its last consumer
// finished. In cassette replay mode nothing special happens: every
// test replays the recorded creation from its own cassette.
package testshared

import (
	"sync"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

// Step is a command creating the shared resource. The steps run, in
// order, for every consumer of the resource and their results are
// stored in the meta of the consumer at MetaKey, exactly like
// core.ExecStoreBeforeCmd does. Only the underlying cloud resource is
// shared, never the meta of the tests.
type Step struct {
	MetaKey string
	Cmd     string
}

// DestroyCtx is given to DestroyFunc. Client and Meta are the ones of
// the test releasing the resource.
type DestroyCtx struct {
	T      *testing.T
	Client *scw.Client
	Meta   core.TestMetadata
	Logger *core.Logger
}

// DestroyFunc destroys a shared resource. It runs when the last
// consumer of the resource finished, in cassette update mode only: at
// replay time cassettes contain no destroy interactions and the
// client is backed by a recorder. Destroy is best-effort: errors are
// logged only, leaked resources are caught by the sweeper.
type DestroyFunc func(ctx *DestroyCtx) error

// Resource is a cloud resource shared between tests of the same
// binary, described by its creation steps and its destruction.
type Resource struct {
	key     string
	steps   []Step
	destroy DestroyFunc
}

// NewResource declares a shared resource. Key is an opaque string
// identifying one configuration of the resource: consumers sharing a
// key run the same steps and share the underlying cloud resource, so
// the key should encode the configuration of the resource, not only
// its kind (e.g. the version and node type of a cluster). Two
// resources with different steps must use different keys: the serve
// window replays cached interactions matching the exact step
// requests, and rejects unknown ones loudly. Steps create the
// resource, destroy tears it down.
func NewResource(key string, destroy DestroyFunc, steps ...Step) *Resource {
	return &Resource{
		key:     key,
		steps:   steps,
		destroy: destroy,
	}
}

// Before returns the BeforeFunc acquiring the resource, to use in
// place of the create BeforeFunc of each consumer test.
//
// The first consumer runs the steps for real while the creation
// interactions are cached (vcr.OpenSharedCacheWindow): its cassette
// contains the full creation, including the waits. Other consumers run
// the same steps, with the creation answered from the cache and the
// waits hitting the real API (vcr.OpenSharedServeWindow): their
// cassettes contain the cached creation and one ready-state request
// per wait.
//
// The resource is released when the test completes; the release of the
// last consumer runs destroy in cassette update mode. Concurrent
// consumers block until the resource is created, and a failed creation
// is retried by the next consumer.
func (r *Resource) Before() core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		state := getState(r.key)

		state.mu.Lock()
		state.refcount++
		creator := !state.created

		release := &resourceRelease{
			resource:    r,
			state:       state,
			holdingLock: creator,
			destroyCtx: DestroyCtx{
				T:      ctx.T,
				Client: ctx.Client,
				Meta:   ctx.Meta,
				Logger: ctx.Logger,
			},
		}
		// The release is registered before running any step: a failing
		// step fails the test (FailNow), and the cleanup then closes
		// the window, unlocks the state, and decrements the refcount.
		ctx.T.Cleanup(release.run)

		if creator {
			// The state stays locked while the resource is created, so
			// concurrent consumers block in Before until it is ready.
			release.window = vcr.OpenSharedCacheWindow(r.key)
			runSteps(ctx, r.steps)
			release.closeWindow()

			state.created = true
			state.mu.Unlock()
			release.holdingLock = false
		} else {
			state.mu.Unlock()
			release.window = vcr.OpenSharedServeWindow(r.key)
			runSteps(ctx, r.steps)
			release.closeWindow()
		}

		return nil
	}
}

// runSteps runs the creation steps for one consumer. It is a variable
// so tests of this package can stub it.
var runSteps = func(ctx *core.BeforeFuncCtx, steps []Step) {
	for _, step := range steps {
		_ = core.ExecStoreBeforeCmd(step.MetaKey, step.Cmd)(ctx)
	}
}

// resourceRelease releases a shared resource acquired by Before. It
// runs as a test cleanup.
type resourceRelease struct {
	resource    *Resource
	state       *resourceState
	destroyCtx  DestroyCtx
	window      *vcr.SharedWindow
	holdingLock bool
	once        sync.Once
}

func (rel *resourceRelease) closeWindow() {
	if rel.window != nil {
		rel.window.Close()
		rel.window = nil
	}
}

// run releases the resource. It is idempotent.
func (rel *resourceRelease) run() {
	rel.once.Do(func() {
		key := rel.resource.key

		if rel.window != nil {
			rel.closeWindow()
			if rel.holdingLock {
				// The creation did not complete: discard the partial
				// interactions so the next consumer retries a real
				// creation.
				vcr.InvalidateSharedResource(key)
			}
		}

		if !rel.releaseRefcount() {
			return
		}

		if rel.state.created {
			// The resource is destroyed below. Mark the state uncreated
			// before forgetting it: a consumer blocked on the state
			// lock since this release re-creates the resource instead
			// of replaying the cache of a destroyed one.
			rel.state.created = false
			forgetState(key, rel.state)
		}
		// When the creation never completed the state is kept so
		// consumers blocked since the failure retry the creation.

		if !*core.UpdateCassettes || rel.resource.destroy == nil {
			return
		}
		if err := rel.resource.destroy(&rel.destroyCtx); err != nil {
			rel.destroyCtx.T.Logf(
				"testshared: best-effort destroy of shared resource %q failed, the sweeper will clean up: %v",
				key,
				err,
			)
		}
	})
}

// releaseRefcount decrements the refcount of the resource state and
// reports whether this release is the last one.
func (rel *resourceRelease) releaseRefcount() bool {
	if rel.holdingLock {
		// The creator failed mid-creation: the state lock is still
		// held and must be released for blocked consumers to proceed.
		rel.state.refcount--
		last := rel.state.refcount == 0
		rel.state.mu.Unlock()

		return last
	}

	rel.state.mu.Lock()
	rel.state.refcount--
	last := rel.state.refcount == 0
	rel.state.mu.Unlock()

	return last
}

// resourceState is the shared state of a resource key within a test
// binary.
type resourceState struct {
	mu       sync.Mutex
	refcount int
	created  bool
}

var (
	statesMu sync.Mutex
	states   = make(map[string]*resourceState)
)

func getState(key string) *resourceState {
	statesMu.Lock()
	defer statesMu.Unlock()

	state, ok := states[key]
	if !ok {
		state = &resourceState{}
		states[key] = state
	}

	return state
}

func forgetState(key string, state *resourceState) {
	statesMu.Lock()
	defer statesMu.Unlock()

	if states[key] == state {
		delete(states, key)
	}
}
