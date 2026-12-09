package datawarehouse_test

import (
	"io"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	warehouse "github.com/scaleway/scaleway-cli/v2/internal/namespaces/datawarehouse/v1beta1"
	datawarehouse "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestUserUpdatePassword(t *testing.T) {
	command := warehouse.GetCommands().MustFind("datawarehouse", "user", "update")

	for _, test := range []struct {
		name     string
		password *string
		want     string
	}{
		{name: "omitted", want: `{}`},
		{name: "empty", password: new(""), want: `{}`},
		{name: "provided", password: new("example"), want: `{"password":"example"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			server := httptest.NewServer(
				http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
					if r.Method != http.MethodPatch {
						http.NotFound(w, r)

						return
					}
					body, err := io.ReadAll(r.Body)
					assert.NoError(t, err)
					assert.JSONEq(t, test.want, string(body))
					w.Header().Set("Content-Type", "application/json")
					_, _ = io.WriteString(w, `{"name":"updated-user"}`)
				}),
			)
			t.Cleanup(server.Close)

			client, err := scw.NewClient(scw.WithoutAuth(), scw.WithAPIURL(server.URL))
			require.NoError(t, err)
			ctx := core.InjectMeta(t.Context(), &core.Meta{Client: client})
			result, err := command.Run(ctx, &datawarehouse.UpdateUserRequest{
				Region:       scw.RegionFrPar,
				DeploymentID: "deployment",
				Name:         "user",
				Password:     test.password,
			})
			require.NoError(t, err)
			require.Equal(t, "updated-user", result.(*datawarehouse.User).Name)
		})
	}
}
