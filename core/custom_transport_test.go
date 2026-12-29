//nolint:testpackage // exercises unexported retryableHTTPTransport
package core

import (
	"io"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

type roundTripFunc func(*http.Request) (*http.Response, error)

func (f roundTripFunc) RoundTrip(r *http.Request) (*http.Response, error) { return f(r) }

func Test_RetryableHTTPTransport_CapsRetries(t *testing.T) {
	calls := 0
	transport := &retryableHTTPTransport{
		retryInterval: time.Millisecond,
		transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			calls++

			return &http.Response{
				StatusCode: http.StatusTooManyRequests,
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		}),
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com", nil)
	require.NoError(t, err)

	res, err := transport.RoundTrip(req)
	require.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusTooManyRequests, res.StatusCode)
	assert.Equal(t, maxRetryAttempts+1, calls)
}

func Test_RetryableHTTPTransport_RetriesUntilSuccess(t *testing.T) {
	calls := 0
	transport := &retryableHTTPTransport{
		retryInterval: time.Millisecond,
		transport: roundTripFunc(func(_ *http.Request) (*http.Response, error) {
			calls++
			status := http.StatusTooManyRequests
			if calls > 1 {
				status = http.StatusOK
			}

			return &http.Response{
				StatusCode: status,
				Body:       io.NopCloser(strings.NewReader("")),
			}, nil
		}),
	}

	req, err := http.NewRequestWithContext(t.Context(), http.MethodGet, "http://example.com", nil)
	require.NoError(t, err)

	res, err := transport.RoundTrip(req)
	require.NoError(t, err)
	defer res.Body.Close()

	assert.Equal(t, http.StatusOK, res.StatusCode)
	assert.Equal(t, 2, calls)
}
