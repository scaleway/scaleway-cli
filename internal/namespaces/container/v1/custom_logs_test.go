package container_test

import (
	"bytes"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/container/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/platform/terminal"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_ContainerLogs(t *testing.T) {
	const (
		containerID      = "11111111-1111-1111-1111-111111111111"
		namespaceID      = "22222222-2222-2222-2222-222222222222"
		projectID        = "33333333-3333-3333-3333-333333333333"
		secretKey        = "44444444-4444-4444-4444-444444444444"
		defaultProjectID = "55555555-5555-5555-5555-555555555555"
	)
	for _, tc := range []struct {
		name string
		args []string
	}{
		{name: "Simple"},
		{name: "MaxEntries", args: []string{"entry-count=5"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					w.Header().Set("Content-Type", "application/json")

					var body string
					switch r.URL.Path {
					case "/metadata":
						body = `{"domain":"scw.cloud"}`
					case "/containers/v1/regions/fr-par/containers/" + containerID:
						body = `{"namespace_id":"` + namespaceID + `"}`
					case "/containers/v1/regions/fr-par/namespaces/" + namespaceID:
						body = `{"project_id":"` + projectID + `"}`
					case "/cockpit/v1/regions/fr-par/data-sources":
						assert.Equal(t, projectID, r.URL.Query().Get("project_id"))
						body = `{"data_sources":[{"url":"http://` + r.Host + `"}],"total_count":1}`
					case "/loki/api/v1/query_range":
						assert.Equal(t, secretKey, r.Header.Get("X-Auth-Token"))
						assert.Equal(t,
							`{resource_type="serverless_container", resource_id="`+containerID+`"}`,
							r.URL.Query().Get("query"),
						)
						body = `{"data":{"result":[{"stream":{"instance":"node-1"},"values":[
						["6000000000","sixth"],["5000000000","fifth"],["4000000000","fourth"],
						["3000000000","third"],["2000000000","second"],["1000000000","first"]
					]}]}}`
					default:
						t.Errorf("unexpected request %s %s", r.Method, r.URL)
						http.NotFound(w, r)

						return
					}
					_, _ = io.WriteString(w, body)
				}),
			)
			t.Cleanup(server.Close)

			client, err := scw.NewClient(
				scw.WithAPIURL(server.URL),
				scw.WithHTTPClient(server.Client()),
				scw.WithAuth("SCWXXXXXXXXXXXXXXXXX", secretKey),
				scw.WithDefaultProjectID(defaultProjectID),
				scw.WithDefaultRegion(scw.RegionFrPar),
			)
			require.NoError(t, err)

			stdout, stderr := &bytes.Buffer{}, &bytes.Buffer{}
			buildInfo := &core.BuildInfo{Version: version.Must(version.NewSemver("v0.0.0+test"))}
			exitCode, result, err := core.Bootstrap(t.Context(), &core.BootstrapConfig{
				Args: append(
					[]string{"scw", "container", "container", "logs", containerID},
					tc.args...),
				Commands:         container.GetCommands(),
				BuildInfo:        buildInfo,
				Stdout:           stdout,
				Stderr:           stderr,
				Client:           client,
				HTTPClient:       server.Client(),
				DisableTelemetry: true,
				DisableAliases:   true,
				OverrideEnv:      map[string]string{"HOME": t.TempDir()},
				Platform:         terminal.NewPlatform(buildInfo.GetUserAgent()),
			})
			require.NoError(t, err, stderr.String())
			require.Zero(t, exitCode, stderr.String())
			core.TestCheckGolden()(t, &core.CheckFuncCtx{
				ExitCode: exitCode,
				Stdout:   stdout.Bytes(),
				Stderr:   stderr.Bytes(),
				Result:   result,
			})
		})
	}
}
