package rdb_test

import (
	"os"
	"reflect"
	"strings"
	"testing"

	rdb "github.com/scaleway/scaleway-cli/v2/internal/namespaces/rdb/v1"
	rdbSDK "github.com/scaleway/scaleway-sdk-go/api/rdb/v1"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestNeedsUpgrade_HighAvailabilityMode(t *testing.T) {
	singleZone := rdbSDK.HighAvailabilityModeSingleZone
	multipleZone := rdbSDK.HighAvailabilityModeMultipleZone
	unknown := rdbSDK.HighAvailabilityModeUnknownHighAvailabilityMode

	instance := &rdbSDK.Instance{
		HighAvailabilityMode: rdbSDK.HighAvailabilityModeSingleZone,
	}

	tests := []struct {
		name string
		mode *rdbSDK.HighAvailabilityMode
		want bool
	}{
		{name: "switch to a different mode", mode: &multipleZone, want: true},
		{name: "same mode is a no-op", mode: &singleZone, want: false},
		{name: "unknown mode is ignored", mode: &unknown, want: false},
		{name: "mode not provided", mode: nil, want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &rdbSDK.UpgradeInstanceRequest{HighAvailabilityMode: tt.mode}
			assert.Equal(t, tt.want, rdb.NeedsUpgrade(req, instance))
		})
	}
}

func TestNeedsUpgrade_EnableEncryption(t *testing.T) {
	enable := true

	tests := []struct {
		name     string
		instance *rdbSDK.Instance
		want     bool
	}{
		{
			name:     "enable on a non-encrypted instance",
			instance: &rdbSDK.Instance{Encryption: &rdbSDK.EncryptionAtRest{Enabled: false}},
			want:     true,
		},
		{
			name:     "enable with nil encryption",
			instance: &rdbSDK.Instance{},
			want:     true,
		},
		{
			name:     "already encrypted is a no-op",
			instance: &rdbSDK.Instance{Encryption: &rdbSDK.EncryptionAtRest{Enabled: true}},
			want:     false,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req := &rdbSDK.UpgradeInstanceRequest{EnableEncryption: &enable}
			assert.Equal(t, tt.want, rdb.NeedsUpgrade(req, tt.instance))
		})
	}
}

// TestNeedsUpgrade_coversAllUpgradeFields fails whenever a field is added to
// UpgradeInstanceRequest without being handled in needsUpgrade. An unhandled
// field is silently dropped by the upgrade interceptor ("Nothing to do!"), so
// this guard turns that silent miss into a loud CI failure.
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
