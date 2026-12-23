package vcr //nolint:testpackage // tests unexported cassetteRequestFilter

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"gopkg.in/dnaeon/go-vcr.v4/pkg/cassette"
)

func Test_cassetteRequestFilterRemovesCredentialHeaders(t *testing.T) {
	interaction := &cassette.Interaction{
		Request: cassette.Request{
			Headers: map[string][]string{
				"X-Token":         {"cockpit-secret"},
				"x-token":         {"cockpit-secret-lower"},
				"X-Auth-Token":    {"auth-secret"},
				"Authorization":   {"Bearer secret"},
				"X-Registry-Auth": {"registry-secret"},
				"Content-Type":    {"application/json"},
			},
		},
	}

	require.NoError(t, cassetteRequestFilter(interaction))

	assert.Equal(t, http.Header{"Content-Type": {"application/json"}}, interaction.Request.Headers)
}
