package vcr

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"sync"
)

// The shared player caches the interactions that create a shared test
// resource while the first consumer of the resource runs its create
// steps, and replays them to the other consumers. The windows are
// driven by the shared resource helper (see internal/testshared).
//
// The player wraps the real transport of the recorder, so it only ever
// sees requests while cassettes are recorded: in replay mode the
// recorder answers from the cassette and never calls the real
// transport. Outside of open windows the player is a transparent
// pass-through.

// sharedWindowMode tells what an open window does with the
// state-changing requests flowing through it.
type sharedWindowMode int

const (
	// sharedWindowCache caches the successful state-changing requests
	// flowing through it under the window key.
	sharedWindowCache sharedWindowMode = iota

	// sharedWindowServe answers state-changing requests matching the
	// interactions cached under the window key.
	sharedWindowServe
)

// SharedWindow is an open cache or serve window on the shared player.
// The shared resource helper opens one around the create steps of a
// resource only.
type SharedWindow struct {
	key    string
	mode   sharedWindowMode
	cursor int
}

// sharedInteraction is a cached state-changing request with its
// successful response.
type sharedInteraction struct {
	method string
	url    string
	body   []byte

	respStatus int
	respHeader http.Header
	respBody   []byte
}

var (
	sharedPlayerMu      sync.Mutex
	sharedPlayerEntries = make(map[string][]*sharedInteraction)
	sharedPlayerWindows = make(map[*SharedWindow]struct{})
)

// OpenSharedCacheWindow opens a cache window for the given resource
// key: every successful state-changing request flowing through it is
// cached under the key. The first consumer of a shared resource opens
// the window while it creates the resource for real.
func OpenSharedCacheWindow(key string) *SharedWindow {
	return openSharedWindow(key, sharedWindowCache)
}

// OpenSharedServeWindow opens a serve window for the given resource
// key: state-changing requests matching a cached interaction are
// answered from the cache, so the consumer does not create the
// resource again. Reads and waits always pass through to the real API.
func OpenSharedServeWindow(key string) *SharedWindow {
	return openSharedWindow(key, sharedWindowServe)
}

func openSharedWindow(key string, mode sharedWindowMode) *SharedWindow {
	window := &SharedWindow{key: key, mode: mode}

	sharedPlayerMu.Lock()
	sharedPlayerWindows[window] = struct{}{}
	sharedPlayerMu.Unlock()

	return window
}

// Close closes the window. It is safe to call more than once.
func (w *SharedWindow) Close() {
	sharedPlayerMu.Lock()
	delete(sharedPlayerWindows, w)
	sharedPlayerMu.Unlock()
}

// InvalidateSharedResource discards the interactions cached for the
// given resource key. It is used when the creation of a shared
// resource failed halfway, so that the next consumer retries a real
// creation.
func InvalidateSharedResource(key string) {
	sharedPlayerMu.Lock()
	delete(sharedPlayerEntries, key)
	sharedPlayerMu.Unlock()
}

// newSharedPlayerTransport wraps backend so that requests flowing
// through open windows can be intercepted.
func newSharedPlayerTransport(backend http.RoundTripper) http.RoundTripper {
	return &sharedPlayerTransport{backend: backend}
}

type sharedPlayerTransport struct {
	backend http.RoundTripper
}

func (t *sharedPlayerTransport) RoundTrip(req *http.Request) (*http.Response, error) {
	// Reads and waits always hit the real API: a consumer must observe
	// the real state of the resource it shares.
	if req.Method == http.MethodGet || req.Method == http.MethodHead {
		return t.backend.RoundTrip(req)
	}

	sharedPlayerMu.Lock()
	if len(sharedPlayerWindows) == 0 {
		sharedPlayerMu.Unlock()

		return t.backend.RoundTrip(req)
	}

	// State-changing requests are matched against the cache with their
	// full body: read it once and restore it for the real transport.
	var body []byte
	if req.Body != nil && req.Body != http.NoBody {
		b, err := io.ReadAll(req.Body)
		if err != nil {
			sharedPlayerMu.Unlock()

			return nil, fmt.Errorf("shared player: read request body: %w", err)
		}
		body = b
		req.Body = io.NopCloser(bytes.NewReader(body))
	}

	// An open serve window replays the cached creation to its consumer.
	for window := range sharedPlayerWindows {
		if window.mode != sharedWindowServe {
			continue
		}
		for i := window.cursor; i < len(sharedPlayerEntries[window.key]); i++ {
			if sharedPlayerEntries[window.key][i].matches(req.Method, req.URL.String(), body) {
				window.cursor = i + 1
				resp := sharedPlayerEntries[window.key][i].response(req)
				sharedPlayerMu.Unlock()

				return resp, nil
			}
		}
	}

	// Collect the keys of the open cache windows: successful requests
	// flowing through them are cached.
	cacheKeys := make([]string, 0, len(sharedPlayerWindows))
	for window := range sharedPlayerWindows {
		if window.mode == sharedWindowCache {
			cacheKeys = append(cacheKeys, window.key)
		}
	}
	sharedPlayerMu.Unlock()

	if len(cacheKeys) == 0 {
		// A state-changing request inside a serve window matching no
		// cached interaction: forwarding it would create the resource
		// again, so fail loudly instead.
		return nil, fmt.Errorf(
			"shared player: %s %s matches no cached interaction, the create command probably changed since the shared resource was created",
			req.Method,
			req.URL,
		)
	}

	resp, err := t.backend.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	// Only successful responses are cached: failed attempts are usually
	// retried above the recorder, and consumers replay the successful
	// attempts only.
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return resp, nil
	}

	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("shared player: read response body: %w", err)
	}
	resp.Body = io.NopCloser(bytes.NewReader(respBody))

	interaction := &sharedInteraction{
		method:     req.Method,
		url:        req.URL.String(),
		body:       bytes.Clone(body),
		respStatus: resp.StatusCode,
		respHeader: resp.Header.Clone(),
		respBody:   respBody,
	}

	// The interaction is cached for every open cache window. Several
	// windows are only open simultaneously when several distinct
	// resources are created at the same time, and identical create
	// requests then imply the same resource configuration anyway.
	sharedPlayerMu.Lock()
	for _, key := range cacheKeys {
		sharedPlayerEntries[key] = append(sharedPlayerEntries[key], interaction)
	}
	sharedPlayerMu.Unlock()

	return resp, nil
}

func (i *sharedInteraction) matches(method, url string, body []byte) bool {
	return i.method == method &&
		i.url == url &&
		bytes.Equal(i.body, body)
}

// response builds a fresh response for a consumer from the cached
// interaction.
func (i *sharedInteraction) response(req *http.Request) *http.Response {
	header := i.respHeader.Clone()
	header.Del("Content-Length")

	body := bytes.Clone(i.respBody)

	return &http.Response{
		Status:        fmt.Sprintf("%d %s", i.respStatus, http.StatusText(i.respStatus)),
		StatusCode:    i.respStatus,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        header,
		Body:          io.NopCloser(bytes.NewReader(body)),
		ContentLength: int64(len(body)),
		Request:       req,
	}
}
