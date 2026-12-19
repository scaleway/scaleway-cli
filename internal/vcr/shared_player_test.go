//nolint:testpackage // tests the internals of the shared player
package vcr

import (
	"bytes"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// fakeBackendTransport plays the role of the real transport under the
// recorder: it counts the requests that really hit the API and echoes
// the request body in the response body.
type fakeBackendTransport struct {
	mu     sync.Mutex
	hits   int
	status int
}

func (f *fakeBackendTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	f.mu.Lock()
	f.hits++
	f.mu.Unlock()

	var body []byte
	if req.Body != nil {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			return nil, err
		}
		body = b
	}

	status := f.status
	if status == 0 {
		status = http.StatusOK
	}

	return &http.Response{
		StatusCode: status,
		Header:     http.Header{"X-Backend": []string{"yes"}},
		Body:       io.NopCloser(bytes.NewReader(append([]byte("real:"), body...))),
	}, nil
}

func (f *fakeBackendTransport) hitCount() int {
	f.mu.Lock()
	defer f.mu.Unlock()

	return f.hits
}

func resetSharedPlayer(t *testing.T) {
	t.Helper()

	sharedPlayerMu.Lock()
	clear(sharedPlayerWindows)
	clear(sharedPlayerEntries)
	sharedPlayerMu.Unlock()
}

func parseURL(t *testing.T, raw string) *url.URL {
	t.Helper()

	u, err := url.Parse(raw)
	require.NoError(t, err)

	return u
}

// playerResponse is a consumed player response.
type playerResponse struct {
	body   string
	status int
	header http.Header
}

// playerPost sends a state-changing request through the player and
// consumes the response.
//
//nolint:unparam // the URL is a parameter of the player matching
func playerPost(t *testing.T, transport http.RoundTripper, u, body string) playerResponse {
	t.Helper()

	resp, err := transport.RoundTrip(&http.Request{
		Method: http.MethodPost,
		URL:    parseURL(t, u),
		Body:   io.NopCloser(strings.NewReader(body)),
		Header: http.Header{
			"Content-Type": []string{"application/json"},
		},
	})
	require.NoError(t, err)

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	return playerResponse{
		body:   string(respBody),
		status: resp.StatusCode,
		header: resp.Header,
	}
}

// playerGet sends a read through the player and consumes the response.
func playerGet(t *testing.T, transport http.RoundTripper, u string) string {
	t.Helper()

	resp, err := transport.RoundTrip(&http.Request{
		Method: http.MethodGet,
		URL:    parseURL(t, u),
		Header: http.Header{},
	})
	require.NoError(t, err)

	respBody, err := io.ReadAll(resp.Body)
	require.NoError(t, err)
	require.NoError(t, resp.Body.Close())

	return string(respBody)
}

// playerPostError sends a state-changing request through the player and
// asserts it fails with the expected error.
func playerPostError(t *testing.T, transport http.RoundTripper, u, body, errorContains string) {
	t.Helper()

	resp, err := transport.RoundTrip(&http.Request{
		Method: http.MethodPost,
		URL:    parseURL(t, u),
		Body:   io.NopCloser(strings.NewReader(body)),
		Header: http.Header{},
	})
	if resp != nil {
		require.NoError(t, resp.Body.Close())
	}
	require.Error(t, err)
	require.ErrorContains(t, err, errorContains)
}

const clustersURL = "https://api.example.com/clusters"

func Test_sharedPlayerPassthroughWithoutWindow(t *testing.T) {
	resetSharedPlayer(t)

	backend := &fakeBackendTransport{}
	transport := newSharedPlayerTransport(backend)

	assert.Equal(t, "real:", playerGet(t, transport, clustersURL+"/1"))
	assert.Contains(
		t,
		playerPost(t, transport, clustersURL, `{"name":"cli-tests"}`).body,
		"cli-tests",
	)

	assert.Equal(t, 2, backend.hitCount())
}

func Test_sharedPlayerCacheWindow(t *testing.T) {
	resetSharedPlayer(t)

	backend := &fakeBackendTransport{}
	transport := newSharedPlayerTransport(backend)

	window := OpenSharedCacheWindow("redis/clusters")
	defer window.Close()

	// Successful state-changing requests are cached.
	resp := playerPost(t, transport, clustersURL, `{"name":"cli-tests"}`)
	assert.Equal(t, http.StatusOK, resp.status)
	assert.Equal(t, `real:{"name":"cli-tests"}`, resp.body)

	// Reads are never cached, even inside a window.
	assert.Equal(t, "real:", playerGet(t, transport, clustersURL+"/1"))

	// Failed state-changing requests are not cached: the successful
	// attempt above the recorder will be.
	backend.status = http.StatusInternalServerError
	playerPost(t, transport, clustersURL, `{"name":"cli-tests-failed"}`)
	backend.status = 0

	sharedPlayerMu.Lock()
	entries := sharedPlayerEntries["redis/clusters"]
	sharedPlayerMu.Unlock()

	require.Len(t, entries, 1)
	assert.Equal(t, http.MethodPost, entries[0].method)
	assert.Equal(t, clustersURL, entries[0].url)
	assert.JSONEq(t, `{"name":"cli-tests"}`, string(entries[0].body))
	assert.Equal(t, http.StatusOK, entries[0].respStatus)
	assert.Equal(t, `real:{"name":"cli-tests"}`, string(entries[0].respBody))
}

func Test_sharedPlayerServeWindow(t *testing.T) {
	resetSharedPlayer(t)

	backend := &fakeBackendTransport{}
	transport := newSharedPlayerTransport(backend)

	// The creator caches two state-changing interactions of the shared
	// resource.
	cacheWindow := OpenSharedCacheWindow("redis/clusters")
	playerPost(t, transport, clustersURL, `{"i":1}`)
	playerPost(t, transport, clustersURL, `{"i":2}`)
	cacheWindow.Close()

	// A consumer replays the cached interactions in order, without
	// hitting the real API.
	windowA := OpenSharedServeWindow("redis/clusters")
	defer windowA.Close()

	resp := playerPost(t, transport, clustersURL, `{"i":1}`)
	assert.Equal(t, `real:{"i":1}`, resp.body)
	assert.Equal(t, http.StatusOK, resp.status)
	assert.Equal(t, "yes", resp.header.Get("X-Backend"))

	resp = playerPost(t, transport, clustersURL, `{"i":2}`)
	assert.Equal(t, `real:{"i":2}`, resp.body)

	// The cursor advanced past both cached interactions: replaying the
	// first one again fails loudly instead of re-serving it, and the
	// request is never forwarded to the real API (which would create
	// the shared resource again).
	playerPostError(t, transport, clustersURL, `{"i":1}`, "matches no cached interaction")

	// Another consumer, with its own window and cursor, replays the
	// same cached interactions from the start.
	windowB := OpenSharedServeWindow("redis/clusters")
	defer windowB.Close()

	resp = playerPost(t, transport, clustersURL, `{"i":1}`)
	assert.Equal(t, `real:{"i":1}`, resp.body)

	// Reads and waits inside a window still hit the real API.
	assert.Equal(t, "real:", playerGet(t, transport, clustersURL+"/1"))

	assert.Equal(t, 3, backend.hitCount()) // 2 cached creates + 1 read
}

func Test_sharedPlayerInvalidate(t *testing.T) {
	resetSharedPlayer(t)

	backend := &fakeBackendTransport{}
	transport := newSharedPlayerTransport(backend)

	cacheWindow := OpenSharedCacheWindow("redis/clusters")
	playerPost(t, transport, clustersURL, `{"name":"cli-tests"}`)
	cacheWindow.Close()

	InvalidateSharedResource("redis/clusters")

	serveWindow := OpenSharedServeWindow("redis/clusters")
	defer serveWindow.Close()

	playerPostError(
		t,
		transport,
		clustersURL,
		`{"name":"cli-tests"}`,
		"matches no cached interaction",
	)

	sharedPlayerMu.Lock()
	assert.Empty(t, sharedPlayerEntries["redis/clusters"])
	sharedPlayerMu.Unlock()

	assert.Equal(t, 1, backend.hitCount())
}
