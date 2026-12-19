//nolint:testpackage // tests the internals of the shared resource manager
package testshared

import (
	"sync"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// newStubSteps replaces runSteps so tests of this package run without
// the CLI framework, and counts the consumers that ran the steps.
func newStubSteps(t *testing.T) *stubSteps {
	t.Helper()

	stub := &stubSteps{}

	previous := runSteps
	runSteps = func(ctx *core.BeforeFuncCtx, steps []Step) {
		stub.mu.Lock()
		stub.calls++
		stub.mu.Unlock()
	}
	t.Cleanup(func() {
		runSteps = previous
	})

	return stub
}

type stubSteps struct {
	mu    sync.Mutex
	calls int
}

func (s *stubSteps) callCount() int {
	s.mu.Lock()
	defer s.mu.Unlock()

	return s.calls
}

func newTestBeforeFuncCtx(t *testing.T) *core.BeforeFuncCtx {
	t.Helper()

	return &core.BeforeFuncCtx{
		T:    t,
		Meta: core.TestMetadata{"t": t},
	}
}

// setUpdateCassettes flips the update-cassettes flag for the duration of
// the test.
func setUpdateCassettes(t *testing.T, value bool) {
	t.Helper()

	previous := *core.UpdateCassettes
	*core.UpdateCassettes = value
	t.Cleanup(func() {
		*core.UpdateCassettes = previous
	})
}

func TestResourceSharedCreationAndDestruction(t *testing.T) {
	steps := newStubSteps(t)

	var (
		destroyMu     sync.Mutex
		destroyCalls  int
		destroyMetaOK bool
	)
	res := NewResource(
		"redis/v1/test",
		func(ctx *DestroyCtx) error {
			destroyMu.Lock()
			defer destroyMu.Unlock()
			destroyCalls++
			_, destroyMetaOK = ctx.Meta["t"].(*testing.T)

			return nil
		},
		Step{MetaKey: "Cluster", Cmd: "scw redis cluster create --wait"},
	)

	setUpdateCassettes(t, true)

	// The cleanups registered by Before run last (LIFO), so this cleanup
	// registered first runs after both resources were released.
	t.Cleanup(func() {
		assert.Equal(t, 1, destroyCalls)
		assert.True(t, destroyMetaOK)

		statesMu.Lock()
		defer statesMu.Unlock()
		assert.NotContains(t, states, "redis/v1/test")
	})

	// Two consumers acquire the resource on the same test: both run the
	// create steps, the first one for real, the second one replaying
	// the cached creation.
	ctxA := newTestBeforeFuncCtx(t)
	require.NoError(t, res.Before()(ctxA))

	statesMu.Lock()
	stateA := states["redis/v1/test"]
	statesMu.Unlock()
	require.NotNil(t, stateA)
	stateA.mu.Lock()
	created := stateA.created
	refcount := stateA.refcount
	stateA.mu.Unlock()
	assert.True(t, created, "the resource must be created after the first consumer")
	assert.Equal(t, 1, refcount)

	ctxB := newTestBeforeFuncCtx(t)
	require.NoError(t, res.Before()(ctxB))

	assert.Equal(t, 2, steps.callCount())
	assert.Zero(t, destroyCalls)
}

func TestResourceCreatorFailureRetried(t *testing.T) {
	steps := newStubSteps(t)

	var (
		destroyMu    sync.Mutex
		destroyCalls int
	)
	res := NewResource(
		"redis/v1/test",
		func(*DestroyCtx) error {
			destroyMu.Lock()
			defer destroyMu.Unlock()
			destroyCalls++

			return nil
		},
		Step{MetaKey: "Cluster", Cmd: "scw redis cluster create --wait"},
	)

	setUpdateCassettes(t, true)

	// Simulate a creator that acquired the state, opened the cache
	// window, and failed before completing the creation: its release
	// runs like a test cleanup would. The creator holds the state lock
	// while it creates, so the simulated creator locks it too.
	state := &resourceState{refcount: 1}
	state.mu.Lock()
	statesMu.Lock()
	states["redis/v1/test"] = state
	statesMu.Unlock()

	rel := &resourceRelease{
		resource:    res,
		state:       state,
		holdingLock: true,
		window:      vcr.OpenSharedCacheWindow("redis/v1/test"),
		destroyCtx:  DestroyCtx{T: t, Meta: core.TestMetadata{}},
	}
	rel.run()

	// The release closes the window, unlocks the state, decrements the
	// refcount, and cleans the partial resource up best-effort.
	state.mu.Lock()
	created := state.created
	refcount := state.refcount
	state.mu.Unlock()
	assert.False(t, created, "a failed creation must not mark the resource created")
	assert.Zero(t, refcount)
	destroyMu.Lock()
	assert.Equal(t, 1, destroyCalls, "the partial creation must be cleaned up best-effort")
	destroyMu.Unlock()

	// The state is kept so the next consumer retries the creation.
	statesMu.Lock()
	assert.Contains(t, states, "redis/v1/test")
	statesMu.Unlock()

	// The next consumer becomes the creator again.
	ctx := newTestBeforeFuncCtx(t)
	require.NoError(t, res.Before()(ctx))

	assert.Equal(t, 1, steps.callCount(), "the creation must be retried")

	state.mu.Lock()
	created = state.created
	state.mu.Unlock()
	assert.True(t, created, "the retried creation must mark the resource created")
}

func TestResourceDestroySkippedInReplayMode(t *testing.T) {
	_ = newStubSteps(t)

	var destroyCalls int
	var destroyMu sync.Mutex
	res := NewResource(
		"redis/v1/test",
		func(*DestroyCtx) error {
			destroyMu.Lock()
			defer destroyMu.Unlock()
			destroyCalls++

			return nil
		},
		Step{MetaKey: "Cluster", Cmd: "scw redis cluster create --wait"},
	)

	// Without --cassettes, destroying is skipped: cassettes contain no
	// destroy interactions and the client is backed by a recorder.
	setUpdateCassettes(t, false)

	ctx := newTestBeforeFuncCtx(t)
	require.NoError(t, res.Before()(ctx))

	t.Cleanup(func() {
		assert.Zero(t, destroyCalls)
	})
}
