package core

import (
	"context"
	"crypto/tls"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/scaleway/scaleway-sdk-go/logger"
)

const (
	defaultRetryInterval = 1 * time.Second
	maxRetryAttempts     = 3
)

var socketTransport = &http.Transport{}

func init() {
	socketTransport.DisableCompression = true
	socketTransport.DialContext = func(_ context.Context, _, _ string) (net.Conn, error) {
		return net.DialTimeout("unix", "/var/run/docker.sock", 32000000000)
	}
}

type SocketPassthroughTransport struct{}

func (r *SocketPassthroughTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	if request.URL.Host == "/var/run/docker.sock" {
		return socketTransport.RoundTrip(request)
	}

	return http.DefaultTransport.RoundTrip(request)
}

type retryableHTTPTransport struct {
	transport     http.RoundTripper
	retryInterval time.Duration
}

func (r *retryableHTTPTransport) RoundTrip(request *http.Request) (*http.Response, error) {
	interval := r.retryInterval
	if interval <= 0 {
		interval = defaultRetryInterval
	}

	for attempt := 0; ; attempt++ {
		res, err := r.transport.RoundTrip(request)
		if err != nil || res.StatusCode != http.StatusTooManyRequests || attempt >= maxRetryAttempts {
			return res, err
		}

		// Discard the response before retrying so its connection can be reused.
		_, _ = io.Copy(io.Discard, res.Body)
		_ = res.Body.Close()

		select {
		case <-request.Context().Done():
			return nil, request.Context().Err()
		case <-time.After(interval):
		}
	}
}

func (r *retryableHTTPTransport) SetInsecureTransport() {
	transportClient, ok := http.DefaultTransport.(*http.Transport)
	if !ok {
		logger.Warningf(
			"cli: cannot use insecure mode with DefaultTransport of type %T",
			http.DefaultTransport,
		)

		return
	}
	if transportClient.TLSClientConfig == nil {
		transportClient.TLSClientConfig = &tls.Config{}
	}
	transportClient.TLSClientConfig.InsecureSkipVerify = true
}
