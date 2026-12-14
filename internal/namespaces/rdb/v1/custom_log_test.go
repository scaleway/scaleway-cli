package rdb_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/core"
	cockpit "github.com/scaleway/scaleway-cli/v2/internal/namespaces/cockpit/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/rdb/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/platform/terminal"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// Test_Stream runs rdb instance logs against local RDB, Cockpit and Loki endpoints. The first query returns the newest
// lines, the next one must start right after the last line seen and read forward.
func Test_Stream(t *testing.T) {
	for _, output := range []string{"human", "no-headers", "json", "wide=Message"} {
		t.Run(output, func(t *testing.T) {
			testStreamOutput(t, output)
		})
	}
}

func testStreamOutput(t *testing.T, output string) {
	t.Helper()
	const (
		secretKey   = "11111111-1111-1111-1111-111111111111"
		instanceID  = "22222222-2222-2222-2222-222222222222"
		projectID   = "33333333-3333-3333-3333-333333333333"
		firstOutput = "TIMESTAMP             RESOURCE INSTANCE  MESSAGE\n" +
			"1970-01-01T00:00:00Z  node-1             first\n"
	)
	var lokiCalls atomic.Int32
	var firstPrinted atomic.Bool

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/metadata":
			_, _ = w.Write([]byte(`{"domain":"scw.cloud"}`))
		case r.URL.Path == "/rdb/v1/regions/fr-par/instances/"+instanceID:
			body := `{"id":"` + instanceID + `","engine":"PostgreSQL-16","project_id":"` + projectID + `"}`
			_, _ = w.Write([]byte(body))
		case r.URL.Path == "/cockpit/v1/regions/fr-par/data-sources":
			assert.Equal(t, projectID, r.URL.Query().Get("project_id"))
			_, _ = w.Write([]byte(`{"data_sources":[{"url":"` + srv.URL + `"}],"total_count":1}`))
		case r.URL.Path == "/loki/api/v1/query_range":
			call := lokiCalls.Add(1)
			assert.Equal(t, secretKey, r.Header.Get("X-Auth-Token"))
			assert.Equal(
				t,
				`{resource_type="rdb_instance_postgresql", resource_id="`+instanceID+`"}`,
				r.URL.Query().Get("query"),
			)

			if call == 1 {
				assert.Empty(t, r.URL.Query().Get("direction"))
				_, _ = w.Write([]byte(lokiBody("node-1", `["2000","second"],["1000","first"]`)))

				return
			}

			if call != 2 {
				t.Errorf("unexpected Loki query %d", call)
				w.WriteHeader(http.StatusBadRequest)

				return
			}
			if output == "human" {
				assert.True(
					t,
					firstPrinted.Load(),
					"the first record must be printed before the next poll",
				)
			}
			start, err := time.Parse(time.RFC3339Nano, r.URL.Query().Get("start"))
			assert.NoError(t, err)
			assert.True(t, start.Equal(time.Unix(0, 2001)), "start %s", start)
			assert.Equal(t, "forward", r.URL.Query().Get("direction"))
			_, _ = w.Write([]byte(lokiBody("node-123456789012345", `["3000","third\ncontinued"]`)))
		default:
			t.Errorf("unexpected request %s %s", r.Method, r.URL)
		}
	}))
	defer srv.Close()

	client, err := scw.NewClient(
		scw.WithAPIURL(srv.URL),
		scw.WithHTTPClient(srv.Client()),
		scw.WithAuth("SCWXXXXXXXXXXXXXXXXX", secretKey),
		scw.WithDefaultProjectID("44444444-4444-4444-4444-444444444444"),
		scw.WithDefaultRegion(scw.RegionFrPar),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithTimeout(t.Context(), 5*time.Second)
	defer cancel()

	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	out := streamOutputWriter(func(data []byte) (int, error) {
		n, err := stdout.Write(data)
		if output == "human" && stdout.String() == firstOutput {
			firstPrinted.Store(true)
		}
		if strings.Contains(stdout.String(), "continued") {
			cancel()
		}

		return n, err
	})

	buildInfo := &core.BuildInfo{Version: version.Must(version.NewSemver("v0.0.0+test"))}
	args := []string{
		"scw",
		"rdb",
		"instance",
		"logs",
		instanceID,
		"stream=true",
		"poll-interval=10ms",
	}
	if output == "no-headers" {
		args = append(args, "--no-headers")
	} else {
		args = append(args, "-o", output)
	}
	exitCode, _, err := core.Bootstrap(ctx, &core.BootstrapConfig{
		Args:             args,
		Commands:         rdb.GetCommands(),
		BuildInfo:        buildInfo,
		Stdout:           out,
		Stderr:           stderr,
		Client:           client,
		HTTPClient:       srv.Client(),
		DisableTelemetry: true,
		DisableAliases:   true,
		OverrideEnv:      map[string]string{"HOME": t.TempDir()},
		Platform:         terminal.NewPlatform(buildInfo.GetUserAgent()),
	})
	require.NoError(t, err, stderr.String())
	assert.Equal(t, 0, exitCode)
	assert.EqualValues(t, 2, lokiCalls.Load())

	messages := []string{"first", "second", "third\ncontinued"}
	instances := []string{"node-1", "node-1", "node-123456789012345"}
	switch output {
	case "json":
		lines := strings.Split(strings.TrimSuffix(stdout.String(), "\n"), "\n")
		require.Len(t, lines, len(messages))
		for i, line := range lines {
			var entry cockpit.Entry
			require.NoError(t, json.Unmarshal([]byte(line), &entry))
			assert.Equal(t, messages[i], entry.Message)
			assert.Equal(t, instances[i], entry.ResourceInstance)
			assert.True(t, entry.Timestamp.Equal(time.Unix(0, int64(i+1)*1000)))
		}
	case "wide=Message":
		assert.Equal(t, "MESSAGE\nfirst\nsecond\nthird\ncontinued\n", stdout.String())
	default:
		var expected strings.Builder
		if output == "human" {
			expected.WriteString("TIMESTAMP             RESOURCE INSTANCE  MESSAGE\n")
		}
		for _, msg := range messages[:2] {
			expected.WriteString("1970-01-01T00:00:00Z  node-1             " + msg + "\n")
		}
		expected.WriteString("1970-01-01T00:00:00Z  node-123456789012  third\n")
		expected.WriteString("                      345                continued\n")
		assert.Equal(t, expected.String(), stdout.String())
	}

	// The IAM secret key is sent to Loki as a header but must never surface in the CLI output.
	assert.NotContains(t, stdout.String(), secretKey)
	assert.NotContains(t, stderr.String(), secretKey)
}

func lokiBody(instance, values string) string {
	return `{"data":{"result":[{"stream":{"instance":"` + instance + `"},"values":[` + values + `]}]}}`
}

type streamOutputWriter func([]byte) (int, error)

func (w streamOutputWriter) Write(data []byte) (int, error) {
	return w(data)
}
