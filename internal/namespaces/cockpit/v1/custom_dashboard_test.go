package cockpit_test

import (
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	cockpit "github.com/scaleway/scaleway-cli/v2/internal/namespaces/cockpit/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_OpenDashboardInvalidDashboardURL(t *testing.T) {
	api := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_, _ = fmt.Fprint(w, `{"name":"scw-test-overview","url":"http://[::1"}`)
	}))
	defer api.Close()

	client, err := scw.NewClient(scw.WithoutAuth(), scw.WithAPIURL(api.URL))
	require.NoError(t, err)
	ctx := core.InjectMeta(t.Context(), &core.Meta{Client: client})

	_, err = cockpit.OpenDashboard(ctx, "scw-test-overview", nil)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "dashboard URL")
}
