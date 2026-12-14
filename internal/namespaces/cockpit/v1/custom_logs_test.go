package cockpit_test

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"net/http"
	"net/http/httptest"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/core"
	cockpit "github.com/scaleway/scaleway-cli/v2/internal/namespaces/cockpit/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/platform/terminal"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ParseValue(t *testing.T) {
	entry, err := cockpit.ParseValue(
		[]string{"1000", `{"resource_instance":"node-1","message":"hello"}`},
	)
	require.NoError(t, err)
	assert.Equal(t, cockpit.Entry{
		Timestamp:        time.Unix(0, 1000),
		ResourceInstance: "node-1",
		Message:          "hello",
	}, entry)

	entry, err = cockpit.ParseValue([]string{"1000", "LOG:  checkpoint starting"})
	require.NoError(t, err)
	assert.Equal(t, "LOG:  checkpoint starting", entry.Message)

	_, err = cockpit.ParseValue([]string{"1000"})
	require.Error(t, err)
}

type streamLogsArgs struct {
	Stream bool
}

// Test_Stream runs stream=true against a fake Cockpit API + Loki: the first query returns the newest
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
	lokiCalls := 0
	const secretKey = "11111111-1111-1111-1111-111111111111"

	var srv *httptest.Server
	srv = httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")

		switch {
		case r.URL.Path == "/metadata":
			_, _ = w.Write([]byte(`{"domain":"scw.cloud"}`))
		case r.URL.Path == "/cockpit/v1/regions/fr-par/data-sources":
			_, _ = w.Write([]byte(`{"data_sources":[{"url":"` + srv.URL + `"}],"total_count":1}`))
		case r.URL.Path == "/loki/api/v1/query_range":
			lokiCalls++
			assert.Equal(t, secretKey, r.Header.Get("X-Auth-Token"))
			assert.Equal(
				t,
				`{resource_type="rdb_instance_postgresql", resource_id="instance-id"}`,
				r.URL.Query().Get("query"),
			)

			if lokiCalls == 1 {
				assert.Empty(t, r.URL.Query().Get("direction"))
				_, _ = w.Write([]byte(lokiBody("node-1", `["2000","second"],["1000","first"]`)))

				return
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
		scw.WithDefaultProjectID("11111111-1111-1111-1111-111111111111"),
		scw.WithDefaultRegion(scw.RegionFrPar),
	)
	require.NoError(t, err)

	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()

	stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
	printed := 0
	resource := cockpit.Resource{
		Type:   "rdb_instance_postgresql",
		ID:     "instance-id",
		Region: scw.RegionFrPar,
	}
	commands := core.NewCommands(&core.Command{
		Namespace:            "test",
		Resource:             "logs",
		AllowAnonymousClient: true,
		DisableAfterChecks:   true,
		ArgsType:             reflect.TypeFor[streamLogsArgs](),
		ArgSpecs:             core.ArgSpecs{core.StreamArgSpec()},
		Run:                  func(context.Context, any) (any, error) { return nil, nil },
		StreamFunc: func(ctx context.Context, _ any, emit func(any) error) error {
			return cockpit.Stream(ctx, resource, time.Hour, 0, func(data any) error {
				printed++
				if printed == 3 {
					cancel()
				}

				if err := emit(data); err != nil {
					return err
				}
				if printed == 1 && output == "human" {
					assert.Equal(t, "TIMESTAMP             RESOURCE INSTANCE  MESSAGE\n"+
						"1970-01-01T00:00:00Z  node-1             first\n", stdout.String())
				}

				return nil
			})
		},
	})

	buildInfo := &core.BuildInfo{Version: version.Must(version.NewSemver("v0.0.0+test"))}
	args := []string{"scw", "test", "logs", "stream=true"}
	if output == "no-headers" {
		args = append(args, "--no-headers")
	} else {
		args = append(args, "-o", output)
	}
	exitCode, _, err := core.Bootstrap(ctx, &core.BootstrapConfig{
		Args:             args,
		Commands:         commands,
		BuildInfo:        buildInfo,
		Stdout:           stdout,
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
	assert.Equal(t, 2, lokiCalls)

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
