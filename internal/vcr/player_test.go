package vcr_test

import (
	"io"
	"net/http"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// roundTripFunc adapts a function to an http.RoundTripper.
type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) {
	return f(r)
}

func fakeCreateTransport(t *testing.T) roundTripFunc {
	t.Helper()

	return func(_ *http.Request) (*http.Response, error) {
		return &http.Response{
			Status:     "201 Created",
			StatusCode: http.StatusCreated,
			Header:     http.Header{"Content-Type": []string{"application/json"}},
			Body:       io.NopCloser(strings.NewReader(`{"id":"fake-1"}`)),
		}, nil
	}
}

func TestPlayerWindow(t *testing.T) {
	t.Parallel()

	const (
		createURL  = "https://api.example.test/fake/v1/things"
		createBody = `{"name":"a-shared-thing"}`
	)

	rule := vcr.CreateRequestRule{
		Method:      http.MethodPost,
		URLContains: "/fake/",
		URLSuffix:   "/things",
	}

	hits := 0
	realTransport := roundTripFunc(func(req *http.Request) (*http.Response, error) {
		hits++

		return fakeCreateTransport(t)(req)
	})
	player := vcr.NewPlayer(realTransport)
	client := &http.Client{Transport: player}

	post := func(body string) (*http.Response, error) {
		return client.Post(createURL, "application/json", strings.NewReader(body))
	}

	// Outside a window the player is transparent.
	resp, err := post(createBody)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, 1, hits)

	// Creator mode: the create is performed for real and captured.
	var captured *vcr.CachedInteraction
	captured, err = player.Window(rule, nil, func() error {
		resp, err := post(createBody)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.JSONEq(t, `{"id":"fake-1"}`, string(body))

		return nil
	})
	require.NoError(t, err)
	require.NotNil(t, captured)
	assert.Equal(t, http.MethodPost, captured.Method)
	assert.Equal(t, createURL, captured.URL)
	assert.JSONEq(t, createBody, string(captured.Body))
	assert.Equal(t, http.StatusCreated, captured.ResponseCode)
	assert.JSONEq(t, `{"id":"fake-1"}`, string(captured.ResponseBody))
	assert.Equal(t, 2, hits)

	// Consumer mode: the create is served from the capture, without
	// hitting the real transport.
	_, err = player.Window(rule, captured, func() error {
		resp, err := post(createBody)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, resp.StatusCode)
		assert.JSONEq(t, `{"id":"fake-1"}`, string(body))

		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 2, hits) // unchanged: served, not performed

	// Requests not matching the rule pass through even within a window.
	_, err = player.Window(rule, captured, func() error {
		resp, err := client.Get("https://api.example.test/fake/v1/things/fake-1")
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 3, hits)

	// A matching request with a different body is not served.
	_, err = player.Window(rule, captured, func() error {
		resp, err := post(`{"name":"another-thing"}`)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		assert.Equal(t, http.StatusCreated, resp.StatusCode)

		return nil
	})
	require.NoError(t, err)
	assert.Equal(t, 4, hits) // performed for real, not served

	// The window is closed after fn: the create passes through.
	resp, err = post(createBody)
	require.NoError(t, err)
	defer resp.Body.Close()
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, 5, hits)
}

func TestPlayerWindowNoMatch(t *testing.T) {
	t.Parallel()

	const createURL = "https://api.example.test/fake/v1/things"

	rule := vcr.CreateRequestRule{
		Method:      http.MethodPost,
		URLContains: "/other/",
		URLSuffix:   "/things",
	}

	hits := 0
	player := vcr.NewPlayer(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		hits++

		return fakeCreateTransport(t)(req)
	}))
	client := &http.Client{Transport: player}

	captured, err := player.Window(rule, nil, func() error {
		resp, err := client.Post(createURL, "application/json", strings.NewReader(`{"name":"a"}`))
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		return nil
	})
	require.NoError(t, err)
	assert.Nil(t, captured) // nothing matched the rule: nothing captured
	assert.Equal(t, 1, hits)
}

func TestPlayerOpenWindowServesRecreates(t *testing.T) {
	t.Parallel()

	const (
		createURL  = "https://api.example.test/fake/v1/things"
		createBody = `{"name":"a-shared-thing"}`
	)

	rule := vcr.CreateRequestRule{
		Method:      http.MethodPost,
		URLContains: "/fake/",
		URLSuffix:   "/things",
	}

	hits := 0
	player := vcr.NewPlayer(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		hits++

		return fakeCreateTransport(t)(req)
	}))
	client := &http.Client{Transport: player}

	post := func(body string) *http.Response {
		t.Helper()
		resp, err := client.Post(createURL, "application/json", strings.NewReader(body))
		require.NoError(t, err)

		return resp
	}

	// Creator mode: the create runs for real and is captured. The window
	// outlives the create command, e.g. for the whole test body (see
	// testshared.Resource.ServeDuringBody).
	window := player.OpenWindow(rule, nil)

	resp := post(createBody)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, 1, hits)
	require.NotNil(t, window.Captured())

	// A byte-identical re-create, e.g. the create command run again as the
	// test command, is served from the capture.
	resp = post(createBody)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, http.StatusCreated, resp.StatusCode)
	assert.Equal(t, 1, hits) // unchanged: served, not performed

	// A request with a different body, or another method, falls through to
	// the real transport.
	resp = post(`{"name":"another-thing"}`)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, 2, hits)

	get, err := client.Get("https://api.example.test/fake/v1/things/fake-1")
	require.NoError(t, err)
	require.NoError(t, get.Body.Close())
	assert.Equal(t, 3, hits)

	// Once closed the window serves nothing, and Close is idempotent.
	window.Close()
	window.Close()

	resp = post(createBody)
	require.NoError(t, resp.Body.Close())
	assert.Equal(t, 4, hits)
}

func TestPlayerMultipleWindows(t *testing.T) {
	t.Parallel()

	// Two shared resources created by the same command, like the two shared
	// private networks of a test binary: same rule, distinct bodies.
	const (
		thingsURL = "https://api.example.test/fake/v1/things"
		bodyA     = `{"name":"pn-a"}`
		bodyB     = `{"name":"pn-b"}`
	)

	rule := vcr.CreateRequestRule{
		Method:      http.MethodPost,
		URLContains: "/fake/",
		URLSuffix:   "/things",
	}

	hits := 0
	player := vcr.NewPlayer(roundTripFunc(func(req *http.Request) (*http.Response, error) {
		hits++

		return fakeCreateTransport(t)(req)
	}))
	client := &http.Client{Transport: player}

	post := func(body string) *http.Response {
		t.Helper()
		resp, err := client.Post(thingsURL, "application/json", strings.NewReader(body))
		require.NoError(t, err)

		return resp
	}

	// The two resources are created one after the other, like two
	// sequential acquires: each window captures its own interaction.
	windowA := player.OpenWindow(rule, nil)
	require.NoError(t, post(bodyA).Body.Close())
	assert.Equal(t, 1, hits)
	windowA.Close()
	require.NotNil(t, windowA.Captured())

	windowB := player.OpenWindow(rule, nil)
	require.NoError(t, post(bodyB).Body.Close())
	assert.Equal(t, 2, hits)
	windowB.Close()
	require.NotNil(t, windowB.Captured())

	// Two consumer windows are open at the same time: each serves its own
	// capture, the first window does not shadow the second one.
	consumerA := player.OpenWindow(rule, windowA.Captured())
	consumerB := player.OpenWindow(rule, windowB.Captured())

	require.NoError(t, post(bodyA).Body.Close())
	require.NoError(t, post(bodyB).Body.Close())
	assert.Equal(t, 2, hits) // unchanged: both served

	consumerA.Close()
	consumerB.Close()
}
