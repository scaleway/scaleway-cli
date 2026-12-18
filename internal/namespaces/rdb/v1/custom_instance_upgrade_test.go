package rdb_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	rdbSDK "github.com/scaleway/scaleway-sdk-go/api/rdb/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

// TestNeedsUpgrade_coversAllUpgradeFields fails whenever a field is added to
// UpgradeInstanceRequest without being handled in needsUpgrade. An unhandled
// field is silently dropped by the upgrade interceptor ("Nothing to do!"), so
// this guard turns that silent miss into a loud CI failure. It is a static
// reflection check, not an API test, hence a unit test rather than e2e.
func TestNeedsUpgrade_coversAllUpgradeFields(t *testing.T) {
	src, err := os.ReadFile("custom_instance.go")
	require.NoError(t, err)

	start := strings.Index(string(src), "func needsUpgrade(")
	require.GreaterOrEqual(t, start, 0, "needsUpgrade not found in custom_instance.go")

	body := string(src)[start:]
	if end := strings.Index(body, "\n}\n"); end >= 0 {
		body = body[:end]
	}

	// Routing fields, not upgrade parameters: always set, never a reason to upgrade.
	skip := map[string]bool{"Region": true, "InstanceID": true}

	rt := reflect.TypeOf(rdbSDK.UpgradeInstanceRequest{})
	for _, field := range reflect.VisibleFields(rt) {
		if skip[field.Name] {
			continue
		}
		assert.Contains(
			t,
			body,
			"req."+field.Name,
			"req.%s is not handled in needsUpgrade (silently dropped on upgrade); add a check or skip it",
			field.Name,
		)
	}
}
