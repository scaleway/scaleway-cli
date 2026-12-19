// Package testshared provides refcounted test resources shared between the
// tests of a single test binary.
//
// Sharing a resource cuts both the recording time (the resource creation
// and its --wait run once instead of once per test) and the number of
// provisioned product instances, which is the primary goal.
//
// The resource lifecycle is tied to the VCR recorder of the binary:
//
//   - In record mode, the first consumer creates the resource by running
//     the create command while capturing the create HTTP interaction. The
//     other consumers run the same create command but the create request
//     is served from the capture (see internal/vcr.Player); the remaining
//     requests of the command (typically the --wait polls) are performed
//     for real against the already-ready resource. Every cassette stays
//     self-contained and running a single test with -run works.
//   - In replay mode nothing is created or destroyed: each cassette
//     replays in isolation and the player never fires.
//
// The resource is destroyed when its last consumer completes, through a
// t.Cleanup registered by the acquire, which unlike an AfterFunc runs even
// when the test fails.
package testshared

import (
	"sync"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
)

// Resource is a test fixture shared by refcount between the tests of one
// test binary, keyed by key.
type Resource struct {
	key             string
	metaKey         string
	createCmd       string
	destroyCmd      string
	createRule      vcr.CreateRequestRule
	serveDuringBody bool
}

// NewResource returns a resource identified by key.
//
// createCmd must be a full CLI command creating the resource and waiting
// for it to be ready (e.g. ending with --wait). Its result is stored in the
// test meta at metaKey, like a plain core.ExecStoreBeforeCmd. destroyCmd is
// a CLI command destroying the resource, run when the last consumer
// completes. createRule identifies the create HTTP request of createCmd
// (see vcr.CreateRequestRule).
//
// key must be unique per resource kind and configuration: two resources
// with the same key share the same instance. Embed the relevant creation
// arguments in the key when a test binary needs several variants.
func NewResource(
	key, metaKey, createCmd, destroyCmd string,
	createRule vcr.CreateRequestRule,
) *Resource {
	return &Resource{
		key:        key,
		metaKey:    metaKey,
		createCmd:  createCmd,
		destroyCmd: destroyCmd,
		createRule: createRule,
	}
}

// ServeDuringBody keeps the sharing window open after the create command
// ran, until the test completes: a request byte-identical to the create
// one — typically the create command run again as the test command of a
// create test — is served from the capture instead of provisioning a
// second resource. It is used by CreateVariant, and can be set on any
// resource whose create command is re-run by the test body.
//
// It requires the player (a VCRv4 recorder): on a legacy recorder the
// re-run creates a second, unreferenced resource.
func (r *Resource) ServeDuringBody() *Resource {
	r.serveDuringBody = true

	return r
}

// CreateCmd returns the create command of the resource, e.g. to run it as
// the test command of a create test.
func (r *Resource) CreateCmd() string {
	return r.createCmd
}

// entry is the shared state of a resource within a test binary.
type entry struct {
	mu     sync.Mutex // held during acquire and release, serializes the consumers
	refs   int
	cached *vcr.CachedInteraction // nil: no capture available, every consumer creates for real
}

// resources holds the state of all resources of the test binary.
var (
	resourcesMu sync.Mutex
	resources   = map[string]*entry{}
)

// Before returns a core.BeforeFunc acquiring the resource: it runs the
// create command (or replays the captured create) and stores the resulting
// object in the test meta. The acquired reference is released when the
// test ends, destroying the resource when it is the last one.
func (r *Resource) Before() core.BeforeFunc {
	return func(ctx *core.BeforeFuncCtx) error {
		if ctx.Player == nil {
			// Sharing requires the player, only installed on VCRv4
			// recorders. Degrade to a per-test create/destroy, equivalent
			// to a plain BeforeFunc/AfterFunc pair.
			core.ExecStoreBeforeCmd(r.metaKey, r.createCmd)(ctx)
			ctx.T.Cleanup(func() {
				if !*core.UpdateCassettes {
					return
				}
				r.destroy(ctx)
			})

			return nil
		}

		e := r.entry()

		// Serialize the consumers: the first one creates the resource and
		// captures the interaction while the others wait, so at most one
		// real resource exists at any time.
		e.mu.Lock()
		defer e.mu.Unlock()

		cached := e.cached
		window := ctx.Player.OpenWindow(r.createRule, cached)
		err := core.ExecStoreBeforeCmd(r.metaKey, r.createCmd)(ctx)
		if err != nil {
			window.Close()

			return err
		}
		if cached == nil {
			// Creator: publish the captured interaction for the next
			// consumers. captured stays nil when nothing matched the rule
			// (misconfigured rule, or replay mode where the player never
			// fires): the resource is then not shared and every consumer
			// creates for real, like today.
			e.cached = window.Captured()
			if e.cached == nil && *core.UpdateCassettes {
				ctx.Logger.Warningf(
					"testshared: no interaction matched the create rule (method %s, path *%s*%s) of resource %q",
					r.createRule.Method,
					r.createRule.URLContains,
					r.createRule.URLSuffix,
					r.key,
				)
			}
		}

		e.refs++
		ctx.T.Cleanup(func() { r.release(ctx) })

		if r.serveDuringBody {
			// Registered after the release cleanup, the LIFO order of
			// t.Cleanup closes the window before the resource is released
			// and eventually destroyed.
			ctx.T.Cleanup(window.Close)
		} else {
			window.Close()
		}

		return nil
	}
}

// release releases a reference acquired by Before. When it is the last
// one, the resource is forgotten so a later test can re-create it, and
// destroyed.
func (r *Resource) release(ctx *core.BeforeFuncCtx) {
	e := r.entry()

	e.mu.Lock()
	defer e.mu.Unlock()

	e.refs--
	if e.refs > 0 {
		return
	}

	// Last consumer: forget the resource so a later test re-creates it.
	e.cached = nil

	if !*core.UpdateCassettes {
		// Replay mode: the resource does not exist, never destroy it.
		return
	}

	r.destroy(ctx)
}

// destroy runs the destroy command of the resource, tolerating failures:
// the nightly sweeper is the backstop for leaked resources.
func (r *Resource) destroy(ctx *core.BeforeFuncCtx) {
	if _, err := ctx.ExecuteCmdTolerant(core.CmdToArgs(ctx.Meta, r.destroyCmd)); err != nil {
		ctx.Logger.Warningf("testshared: destroying resource %q failed: %s", r.key, err)
	}
}

func (r *Resource) entry() *entry {
	resourcesMu.Lock()
	defer resourcesMu.Unlock()

	e, ok := resources[r.key]
	if !ok {
		e = &entry{}
		resources[r.key] = e
	}

	return e
}
