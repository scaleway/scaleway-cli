package vcr

import (
	"bytes"
	"io"
	"net/http"
	"strings"
	"sync"
)

// Player is an http.RoundTripper installed under the VCR recorder as its
// real transport. It allows a resource created by the BeforeFunc of a test
// to be shared with the other tests of the same binary:
//
//   - The first consumer (the creator) runs the create command for real
//     during an open window. The response of the request matching the
//     create rule is captured, to be replayed for the other consumers.
//   - The other consumers run the exact same create command during their
//     own window, but the player serves the captured response instead of
//     hitting the real API. Their other requests (typically the --wait
//     polls) are not cached: they pass through to the real API, which
//     answers immediately since the shared resource is already ready.
//   - A window can outlive the create command, e.g. for the whole test
//     body: any request byte-identical to the captured create is then
//     served, so a create test running the create command as its test
//     command provisions nothing (see testshared.Resource.ServeDuringBody).
//
// Several windows can be open at the same time, e.g. to share an
// auxiliary resource (a private network) together with the resource
// under test. A request is served by the first open window holding a
// matching captured interaction.
//
// Every cassette stays self-contained: the recorder above the player
// records the served interactions as if they were real ones, and only the
// create responses are ever cached.
//
// The player never fires in replay mode: the recorder serves everything
// from the cassette without consulting its real transport.
type Player struct {
	mu      sync.Mutex
	real    http.RoundTripper
	windows []*playerWindow
}

// NewPlayer returns a player forwarding real requests to realTransport.
func NewPlayer(realTransport http.RoundTripper) *Player {
	return &Player{real: realTransport}
}

// playerWindow is an open sharing window of a player.
type playerWindow struct {
	rule     CreateRequestRule
	serve    *CachedInteraction // consumer mode: interaction served to the create request; nil: creator mode
	captured *CachedInteraction // creator mode: the captured create interaction
}

// CreateRequestRule identifies the request of a shared resource creation.
// It must match exactly one request of the create command execution, and
// must never match requests performed outside of a window (e.g. the
// resource GETs of a --wait, which have another HTTP method and a path
// ending with the resource ID).
type CreateRequestRule struct {
	Method      string // HTTP method of the create request
	URLContains string // substring the request path must contain (e.g. "/redis/")
	URLSuffix   string // suffix of the request path (e.g. "/clusters")
}

// match returns whether the request is the shared create request.
func (r CreateRequestRule) match(req *http.Request) bool {
	return req.Method == r.Method &&
		strings.Contains(req.URL.Path, r.URLContains) &&
		strings.HasSuffix(req.URL.Path, r.URLSuffix)
}

// CachedInteraction is a captured create request with its response, shared
// between the consumers of a resource.
type CachedInteraction struct {
	Method string
	URL    string
	Body   []byte

	ResponseStatus  string
	ResponseCode    int
	ResponseHeaders http.Header
	ResponseBody    []byte
}

// matches returns whether the request is the captured create request.
func (c *CachedInteraction) matches(req *http.Request, body []byte) bool {
	return req.Method == c.Method &&
		req.URL.String() == c.URL &&
		bytes.Equal(body, c.Body)
}

// response rebuilds the captured response.
func (c *CachedInteraction) response() *http.Response {
	return &http.Response{
		Status:        c.ResponseStatus,
		StatusCode:    c.ResponseCode,
		Proto:         "HTTP/1.1",
		ProtoMajor:    1,
		ProtoMinor:    1,
		Header:        c.ResponseHeaders.Clone(),
		Body:          io.NopCloser(bytes.NewReader(c.ResponseBody)),
		ContentLength: int64(len(c.ResponseBody)),
	}
}

// Window is a sharing window opened on a Player and closed with Close.
// Requests not matching the rule of the window are not affected.
type Window struct {
	p      *Player
	w      *playerWindow
	closed bool
}

// OpenWindow opens a sharing window until Close is called.
//
// If serve is nil the window is in creator mode: the create request
// matching the rule is performed for real and its interaction captured.
// Otherwise the window is in consumer mode: the create request matching
// the rule is answered with serve. In creator mode, once an interaction is
// captured, further requests byte-identical to it are served from the
// capture instead of hitting the real API again.
func (p *Player) OpenWindow(rule CreateRequestRule, serve *CachedInteraction) *Window {
	p.mu.Lock()
	defer p.mu.Unlock()

	w := &playerWindow{rule: rule, serve: serve}
	p.windows = append(p.windows, w)

	return &Window{p: p, w: w}
}

// Close closes the window. It is safe to call it several times.
func (h *Window) Close() {
	h.p.mu.Lock()
	defer h.p.mu.Unlock()

	if h.closed {
		return
	}
	h.closed = true

	for i, w := range h.p.windows {
		if w == h.w {
			h.p.windows = append(h.p.windows[:i], h.p.windows[i+1:]...)

			break
		}
	}
}

// Captured returns the interaction captured during a creator window. It is
// nil in consumer mode, or when nothing matched the rule.
func (h *Window) Captured() *CachedInteraction {
	h.p.mu.Lock()
	defer h.p.mu.Unlock()

	return h.w.captured
}

// Window opens a sharing window for the duration of fn, a convenience over
// OpenWindow for the common case of a window living only for the create
// command execution.
//
// If serve is nil the player is in creator mode: the create request
// matching rule is performed for real and its interaction captured.
// Otherwise the player is in consumer mode: the create request matching
// rule is answered with serve.
//
// It returns the interaction captured during the window, which is nil in
// consumer mode (or when nothing matched the rule).
func (p *Player) Window(
	rule CreateRequestRule,
	serve *CachedInteraction,
	fn func() error,
) (*CachedInteraction, error) {
	window := p.OpenWindow(rule, serve)

	// The window is always closed, even when fn does not return (t.Fatal,
	// panic): leaving it open would serve the cached create to requests
	// made later by the test body.
	defer window.Close()

	err := fn()

	return window.Captured(), err
}

// RoundTrip implements http.RoundTripper. It either serves the create
// interaction of an open window (consumer mode, or creator mode after the
// capture), or forwards the request to the real transport, capturing it
// in creator windows.
func (p *Player) RoundTrip(req *http.Request) (*http.Response, error) {
	served, err := p.serve(req)
	if err != nil {
		return nil, err
	}
	if served != nil {
		return served.response(), nil
	}

	resp, err := p.real.RoundTrip(req)
	if err != nil {
		return nil, err
	}

	p.capture(req, resp)

	return resp, nil
}

// serve returns the cached interaction to answer the request with, nil
// when no open window can serve it.
func (p *Player) serve(req *http.Request) (*CachedInteraction, error) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, w := range p.windows {
		if !w.rule.match(req) {
			continue
		}

		// The request body is always read: the VCR recorder above tees it
		// into the cassette interaction, served or not.
		body, err := readRequestBody(req)
		if err != nil {
			return nil, err
		}
		candidate := w.serve
		if candidate == nil {
			// Creator mode: after the capture, a byte-identical re-create
			// (e.g. the create command run as the test command) is served
			// from the capture instead of provisioning a second resource.
			candidate = w.captured
		}
		if candidate != nil && candidate.matches(req, body) {
			return candidate, nil
		}
	}

	return nil, nil
}

// capture captures the response of the request in the first open creator
// window matching it, once.
func (p *Player) capture(req *http.Request, resp *http.Response) {
	p.mu.Lock()
	defer p.mu.Unlock()

	for _, w := range p.windows {
		if w.serve != nil || w.captured != nil || !w.rule.match(req) {
			continue
		}
		if body, err := readRequestBody(req); err == nil {
			w.captured = captureInteraction(req, body, resp)
		}

		break
	}
}

// readRequestBody returns the request body bytes and restores the body for
// later readers.
func readRequestBody(req *http.Request) ([]byte, error) {
	if req.Body == nil || req.Body == http.NoBody {
		return nil, nil
	}
	body, err := io.ReadAll(req.Body)
	if err != nil {
		return nil, err
	}
	req.Body = io.NopCloser(bytes.NewReader(body))

	return body, nil
}

// captureInteraction captures a request and its response as an
// interaction, restoring the response body for later readers.
func captureInteraction(req *http.Request, reqBody []byte, resp *http.Response) *CachedInteraction {
	respBody, err := io.ReadAll(resp.Body)
	if err != nil {
		return nil
	}
	resp.Body = io.NopCloser(bytes.NewReader(respBody))

	return &CachedInteraction{
		Method:          req.Method,
		URL:             req.URL.String(),
		Body:            reqBody,
		ResponseStatus:  resp.Status,
		ResponseCode:    resp.StatusCode,
		ResponseHeaders: resp.Header.Clone(),
		ResponseBody:    respBody,
	}
}
