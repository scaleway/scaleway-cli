package vcr_test

import (
	"net/http"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/vcr"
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

	require.NoError(t, vcr.CassetteRequestFilter(interaction))

	assert.Equal(t, http.Header{"Content-Type": {"application/json"}}, interaction.Request.Headers)
}

func TestFiltersMaskAllOccurrences(t *testing.T) {
	keyA, keyB := "SCW"+strings.Repeat("A", 17), "SCW"+strings.Repeat("B", 17)
	orgA, orgB := "aaaaaaaa-aaaa-aaaa-aaaa-aaaaaaaaaaaa", "bbbbbbbb-bbbb-bbbb-bbbb-bbbbbbbbbbbb"

	interaction := &cassette.Interaction{
		Request: cassette.Request{
			URL: "https://api.scaleway.com/?organization_id=" + orgA +
				"&x=" + keyA + "&y=" + keyB + "&organization_id=" + orgB,
			Form: map[string][]string{"k": {
				keyA + " " + keyB,
				"organization_id=" + orgA + " organization_id=" + orgB,
			}},
		},
		Response: cassette.Response{
			Body: `{"a":"` + keyA + `","b":"` + keyB + `"}`,
		},
	}

	require.NoError(t, vcr.CassetteRequestFilter(interaction))
	require.NoError(t, vcr.CassetteResponseFilter(interaction))

	assert.Equal(
		t,
		"https://api.scaleway.com/?organization_id=11111111-1111-1111-1111-111111111111"+
			"&x=SCWXXXXXXXXXXXXXXXXX&y=SCWXXXXXXXXXXXXXXXXX&organization_id=11111111-1111-1111-1111-111111111111",
		interaction.Request.URL,
	)
	assert.Equal(t, []string{
		"SCWXXXXXXXXXXXXXXXXX SCWXXXXXXXXXXXXXXXXX",
		"organization_id=11111111-1111-1111-1111-111111111111 " +
			"organization_id=11111111-1111-1111-1111-111111111111",
	}, interaction.Request.Form["k"])
	assert.JSONEq(
		t,
		`{"a":"SCWXXXXXXXXXXXXXXXXX","b":"SCWXXXXXXXXXXXXXXXXX"}`,
		interaction.Response.Body,
	)

	for name, value := range map[string]string{
		"URL":      interaction.Request.URL,
		"Form key": interaction.Request.Form["k"][0],
		"Form org": interaction.Request.Form["k"][1],
		"Body":     interaction.Response.Body,
	} {
		for _, raw := range []string{keyA, keyB, orgA, orgB} {
			if strings.Contains(value, raw) {
				t.Errorf("%s still contains raw value %s: %s", name, raw, value)
			}
		}
	}
}
