package testshared_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/testshared"
	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
	"github.com/scaleway/scaleway-sdk-go/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	createURL = "https://api.example.test/fake/v1/things"

	createCmd  = "fake create"
	destroyCmd = "fake delete {{ .Thing.ID }}"
)

var createRule = vcr.CreateRequestRule{
	Method:      http.MethodPost,
	URLContains: "/fake/",
	URLSuffix:   "/things",
}

// roundTripFunc adapts a function to an http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

// countingTransport answers the fake create requests and counts them.
func countingTransport(hits *atomic.Int32) roundTripFunc {
	return func(_ *http.Request) (*http.Response, error) {
		hits.Add(1)

		return &http.Response{
			Status:     "201 Created",
			StatusCode: http.StatusCreated,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"id":"thing-1"}`)),
		}, nil
	}
}

// newCtx builds a BeforeFuncCtx simulating the core test harness: the fake
// "fake create" command performs the HTTP create through the player
// transport, like a real CLI command through the VCR recorder, and the
// "fake delete" command destroys the resource.
func newCtx(t *testing.T, player *vcr.Player, destroyHits *atomic.Int32) *core.BeforeFuncCtx {
	t.Helper()
	client := &http.Client{Transport: player}

	executeCmdTolerant := func(args []string) (any, error) {
		switch {
		case len(args) >= 2 && args[0] == "fake" && args[1] == "create":
			resp, err := client.Post(
				createURL,
				"application/json",
				strings.NewReader(`{"name":"a-shared-thing"}`),
			)
			if err != nil {
				return nil, err
			}
			defer resp.Body.Close()

			var result struct {
				ID string `json:"id"`
			}
			if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
				return nil, err
			}

			return map[string]any{"ID": result.ID}, nil
		case len(args) >= 2 && args[0] == "fake" && args[1] == "delete":
			destroyHits.Add(1)

			return nil, nil
		default:
			return nil, fmt.Errorf("unknown command: %v", args)
		}
	}

	return &core.BeforeFuncCtx{
		T: t,
		ExecuteCmd: func(args []string) any {
			result, err := executeCmdTolerant(args)
			require.NoError(t, err)

			return result
		},
		ExecuteCmdTolerant: executeCmdTolerant,
		Meta:               core.TestMetadata{"t": t},
		Logger:             core.NewLogger(io.Discard, logger.LogLevelWarning),
		Player:             player,
	}
}

func newResource(key string) *testshared.Resource {
	return testshared.NewResource(key, "Thing", createCmd, destroyCmd, createRule)
}

// updateCassettes sets the record mode for the duration of the test, like
// a run with -cassettes.
func updateCassettes(t *testing.T) {
	t.Helper()

	prev := *core.UpdateCassettes
	*core.UpdateCassettes = true
	t.Cleanup(func() { *core.UpdateCassettes = prev })
}

func TestResourceSharedBetweenTests(t *testing.T) {
	updateCassettes(t)

	var createHits, destroyHits atomic.Int32
	player := vcr.NewPlayer(countingTransport(&createHits))
	resource := newResource("test/shared")

	// Four consumers acquire the resource before any release happens, like
	// parallel tests do.
	t.Run("acquire", func(t *testing.T) {
		for range 4 {
			ctx := newCtx(t, player, &destroyHits)
			require.NoError(t, resource.Before()(ctx))
			require.Equal(t, map[string]any{"ID": "thing-1"}, ctx.Meta["Thing"])
		}

		// Only the first consumer hit the real API, the others were served
		// from the capture.
		assert.EqualValues(t, 1, createHits.Load())
		assert.EqualValues(t, 0, destroyHits.Load())
	})

	// All references were released once the subtest completed: the
	// resource was destroyed exactly once.
	assert.EqualValues(t, 1, createHits.Load())
	assert.EqualValues(t, 1, destroyHits.Load())

	// A later test re-creates the resource from scratch, and destroys it.
	t.Run("second lifecycle", func(t *testing.T) {
		ctx := newCtx(t, player, &destroyHits)
		require.NoError(t, resource.Before()(ctx))
	})
	assert.EqualValues(t, 2, createHits.Load())
	assert.EqualValues(t, 2, destroyHits.Load())
}

func TestResourceSequentialTestsRecreate(t *testing.T) {
	updateCassettes(t)

	var createHits, destroyHits atomic.Int32
	player := vcr.NewPlayer(countingTransport(&createHits))
	resource := newResource("test/sequential")

	// Tests acquired and released one after the other share nothing: each
	// creates and destroys, like a plain BeforeFunc/AfterFunc pair.
	for range 2 {
		t.Run("test", func(t *testing.T) {
			ctx := newCtx(t, player, &destroyHits)
			require.NoError(t, resource.Before()(ctx))
		})
	}

	assert.EqualValues(t, 2, createHits.Load())
	assert.EqualValues(t, 2, destroyHits.Load())
}

func TestResourceFallbackWithoutPlayer(t *testing.T) {
	updateCassettes(t)

	var createHits, destroyHits atomic.Int32
	player := vcr.NewPlayer(countingTransport(&createHits))
	resource := newResource("test/fallback")

	for range 2 {
		t.Run("test", func(t *testing.T) {
			ctx := newCtx(t, player, &destroyHits)
			ctx.Player = nil // legacy recorder, or a client provided in the config
			require.NoError(t, resource.Before()(ctx))
		})
	}

	// Without a player the resource cannot be shared: every test creates
	// and destroys, like today.
	assert.EqualValues(t, 2, createHits.Load())
	assert.EqualValues(t, 2, destroyHits.Load())
}

func TestResourceDestroyToleratesFailures(t *testing.T) {
	updateCassettes(t)

	var createHits, destroyHits atomic.Int32
	player := vcr.NewPlayer(countingTransport(&createHits))
	resource := newResource("test/destroy-failure")

	// The destroy fails, e.g. the resource is already gone: the release
	// must tolerate it and not fail the test.
	t.Run("acquire and destroy", func(t *testing.T) {
		ctx := newCtx(t, player, &destroyHits)
		ctx.ExecuteCmdTolerant = func(args []string) (any, error) {
			destroyHits.Add(1)

			return nil, errors.New("thing already gone")
		}
		require.NoError(t, resource.Before()(ctx))
	})

	assert.EqualValues(t, 1, createHits.Load())
	assert.EqualValues(t, 1, destroyHits.Load())
}

func TestResourceReplayModeNeverDestroys(t *testing.T) {
	// Replay mode: *core.UpdateCassettes is false, like a regular test run.

	var createHits, destroyHits atomic.Int32
	player := vcr.NewPlayer(countingTransport(&createHits))
	resource := newResource("test/replay")

	t.Run("acquire", func(t *testing.T) {
		ctx := newCtx(t, player, &destroyHits)
		require.NoError(t, resource.Before()(ctx))
	})

	assert.EqualValues(t, 0, destroyHits.Load(), "no destroy must be attempted in replay mode")
}

func TestResourceServeDuringBody(t *testing.T) {
	updateCassettes(t)

	var createHits, destroyHits atomic.Int32
	player := vcr.NewPlayer(countingTransport(&createHits))
	resource := newResource("test/serve-during-body").ServeDuringBody()

	client := &http.Client{Transport: player}

	// A create test: Before acquires the resource (real create) and the
	// test command re-runs the create command, served from the capture.
	t.Run("acquire and re-create", func(t *testing.T) {
		ctx := newCtx(t, player, &destroyHits)
		require.NoError(t, resource.Before()(ctx))
		assert.EqualValues(t, 1, createHits.Load())

		// The test body re-runs the create command: served from the
		// capture, no second real create.
		resp, err := client.Post(
			createURL,
			"application/json",
			strings.NewReader(`{"name":"a-shared-thing"}`),
		)
		require.NoError(t, err)
		defer resp.Body.Close()
		assert.EqualValues(t, 1, createHits.Load())
	})

	// The subtest completed: the window was closed before the last
	// release destroyed the resource.
	assert.EqualValues(t, 1, createHits.Load())
	assert.EqualValues(t, 1, destroyHits.Load())

	// The window is closed: a re-create hits the real transport again.
	resp, err := client.Post(
		createURL,
		"application/json",
		strings.NewReader(`{"name":"a-shared-thing"}`),
	)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.EqualValues(t, 2, createHits.Load())
}
