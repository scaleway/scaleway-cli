package cockpit_test

import (
	"testing"
	"time"

	cockpit "github.com/scaleway/scaleway-cli/v2/internal/namespaces/cockpit/v1"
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
