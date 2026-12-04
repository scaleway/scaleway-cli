package rdb_test

import (
	"bytes"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"sync/atomic"
	"testing"
	"testing/iotest"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/rdb/v1"
	"github.com/scaleway/scaleway-cli/v2/internal/platform/terminal"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/require"
)

// Verify exact request bodies against a local API without recording secrets.
func TestRDBPasswordSources(t *testing.T) {
	const id = "11111111-1111-1111-1111-111111111111"
	const secret = "@LocalTest9! \n"
	const inline = "@LiteralTest9!"
	path := filepath.Join(t.TempDir(), "password file")
	require.NoError(t, os.WriteFile(path, []byte(secret), 0o600))
	emptyPath := filepath.Join(t.TempDir(), "empty")
	require.NoError(t, os.WriteFile(emptyPath, nil, 0o600))

	for _, command := range []struct {
		name string
		args []string
	}{
		{"user create", []string{"user", "create", "instance-id=" + id, "name=test-user"}},
		{"user update", []string{"user", "update", "instance-id=" + id, "name=test-user", "is-admin=true"}},
		{"instance create", []string{"instance", "create", "name=test-db", "engine=PostgreSQL-15", "user-name=test-user", "node-type=DB-DEV-S"}},
	} {
		t.Run(command.name, func(t *testing.T) {
			for _, tc := range []struct {
				name    string
				args    []string
				stdin   io.Reader
				want    string
				errText string
				human   bool
				omitted bool
				inline  bool
				wait    bool
			}{
				{name: "inline", args: []string{"password=" + inline}, want: inline, inline: true},
				{name: "inline human", args: []string{"password=" + inline}, want: inline, inline: true, human: true},
				{name: "file", args: []string{"password-file=@" + path}, want: secret},
				{name: "file human", args: []string{"password-file=@" + path}, want: secret, human: true},
				{name: "stdin", args: []string{"password-file=-"}, stdin: strings.NewReader(secret), want: secret},
				{name: "stdin human", args: []string{"password-file=-"}, stdin: strings.NewReader(secret), want: secret, human: true},
				{name: "file wait", args: []string{"password-file=@" + path}, want: secret, wait: true},
				{name: "file wait human", args: []string{"password-file=@" + path}, want: secret, wait: true, human: true},
				{name: "stdin wait", args: []string{"password-file=-"}, stdin: strings.NewReader(secret), want: secret, wait: true},
				{name: "stdin wait human", args: []string{"password-file=-"}, stdin: strings.NewReader(secret), want: secret, wait: true, human: true},
				{name: "empty file", args: []string{"password-file=@" + emptyPath}, errText: "password-file is empty"},
				{name: "empty stdin", args: []string{"password-file=-"}, stdin: strings.NewReader(""), errText: "password-file is empty"},
				{name: "missing file", args: []string{"password-file=@" + path + ".missing"}, errText: "could not open requested file"},
				{name: "bare path", args: []string{"password-file=" + path}, errText: "password-file requires"},
				{name: "stdin error", args: []string{"password-file=-"}, stdin: iotest.ErrReader(errors.New("read failed")), errText: "could not read standard input"},
				{name: "conflict", args: []string{"password=" + inline, "password-file=-"}, stdin: iotest.ErrReader(errors.New("must not read")), errText: "only one of those two arguments"},
				{name: "omitted", omitted: true},
				{name: "omitted wait", omitted: true, wait: true},
				{name: "omitted wait human", omitted: true, wait: true, human: true},
			} {
				if tc.wait && command.name != "instance create" {
					continue
				}
				t.Run(tc.name, func(t *testing.T) {
					var waited atomic.Bool
					requests := make(chan map[string]json.RawMessage, 4)
					api := httptest.NewServer(
						passwordTestHandler(
							t,
							command.name == "instance create",
							id,
							requests,
							&waited,
						),
					)
					defer api.Close()
					client, err := scw.NewClient(
						scw.WithAuth("SCWXXXXXXXXXXXXXXXXX", id),
						scw.WithAPIURL(api.URL),
						scw.WithDefaultRegion(scw.RegionFrPar),
						scw.WithDefaultProjectID(id),
						scw.WithDefaultOrganizationID(id),
					)
					require.NoError(t, err)

					argv := append([]string{"scw", "rdb"}, command.args...)
					argv = append(argv, tc.args...)
					if tc.wait {
						argv = append(argv, "--wait")
					}
					if !tc.human {
						argv = append(argv, "-o", "json")
					}
					stdin := tc.stdin
					if stdin == nil {
						stdin = strings.NewReader("")
					}
					var stdout, stderr bytes.Buffer
					code, _, runErr := core.Bootstrap(t.Context(), &core.BootstrapConfig{
						Args:             argv,
						Commands:         rdb.GetCommands(),
						Client:           client,
						Stdin:            stdin,
						Stdout:           &stdout,
						Stderr:           &stderr,
						Platform:         terminal.NewPlatform("test"),
						BuildInfo:        &core.BuildInfo{},
						DisableTelemetry: true,
						OverrideEnv: map[string]string{
							"HOME":                      t.TempDir(),
							"SCW_DISABLE_CHECK_VERSION": "true",
						},
					})
					if tc.errText != "" {
						require.Error(t, runErr)
						require.NotZero(t, code)
						require.Contains(t, strings.ToLower(runErr.Error()), tc.errText)
						require.Empty(t, requests)

						return
					}
					require.NoError(t, runErr, stderr.String())
					require.Zero(t, code, stderr.String())
					if tc.wait {
						require.True(t, waited.Load(), "expected an instance status request")
					}
					require.Len(t, requests, 1)
					request := <-requests
					require.NotContains(t, request, "password_file")
					generated := tc.omitted && command.name != "user update"
					var sent string
					if tc.omitted && !generated {
						require.True(
							t,
							len(request["password"]) == 0 || string(request["password"]) == "null",
						)
					} else {
						require.NoError(t, json.Unmarshal(request["password"], &sent))
						if generated {
							require.Len(t, sent, 21)
						} else {
							require.Equal(t, tc.want, sent)
							require.NotContains(t, stderr.String(), strings.TrimSpace(tc.want))
						}
					}
					// RDB instance create intentionally echoes inline passwords upstream.
					showPassword := generated || (command.name == "instance create" && tc.inline)
					if tc.human {
						if showPassword {
							require.Contains(t, stdout.String(), sent)
						} else if !tc.omitted {
							require.NotContains(t, stdout.String(), strings.TrimSpace(tc.want))
						}

						return
					}
					var result map[string]json.RawMessage
					require.NoError(t, json.Unmarshal(stdout.Bytes(), &result))
					if showPassword {
						var outputPassword string
						require.NoError(t, json.Unmarshal(result["password"], &outputPassword))
						require.Equal(t, sent, outputPassword)
					} else {
						require.NotContains(t, result, "password")
						if !tc.omitted {
							require.NotContains(t, stdout.String(), strings.TrimSpace(tc.want))
						}
					}
				})
			}
		})
	}
}

func passwordTestHandler(
	t *testing.T,
	instanceCreate bool,
	id string,
	requests chan<- map[string]json.RawMessage,
	waited *atomic.Bool,
) http.HandlerFunc {
	t.Helper()

	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/users") {
			_, _ = io.WriteString(w, `{"total_count":0,"users":[]}`)

			return
		}
		if r.Method == http.MethodPost || r.Method == http.MethodPatch {
			var request map[string]json.RawMessage
			if err := json.NewDecoder(r.Body).Decode(&request); err != nil {
				t.Error(err)
				w.WriteHeader(http.StatusBadRequest)

				return
			}
			select {
			case requests <- request:
			default:
				t.Error("unexpected extra request")
			}
		}
		if instanceCreate {
			if r.Method == http.MethodGet && strings.HasSuffix(r.URL.Path, "/"+id) {
				waited.Store(true)
			}
			_, _ = fmt.Fprintf(
				w,
				`{"id":%q,"name":"test-db","region":"fr-par","status":"ready"}`,
				id,
			)
		} else {
			_, _ = io.WriteString(w, `{"name":"test-user","is_admin":true}`)
		}
	}
}
