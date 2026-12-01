package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestIsTelemetryEnabled(t *testing.T) {
	t.Run("disabled when config does not exist", func(t *testing.T) {
		t.Setenv("SCW_CONFIG_PATH", filepath.Join(t.TempDir(), "nonexistent.yaml"))
		assert.False(t, isTelemetryEnabled())
	})

	t.Run("disabled when send_telemetry is false", func(t *testing.T) {
		cfgPath := filepath.Join(t.TempDir(), "config.yaml")
		require.NoError(t, os.WriteFile(cfgPath, []byte("send_telemetry: false\n"), 0o600))
		t.Setenv("SCW_CONFIG_PATH", cfgPath)
		assert.False(t, isTelemetryEnabled())
	})

	t.Run("enabled when send_telemetry is true", func(t *testing.T) {
		cfgPath := filepath.Join(t.TempDir(), "config.yaml")
		require.NoError(t, os.WriteFile(cfgPath, []byte("send_telemetry: true\n"), 0o600))
		t.Setenv("SCW_CONFIG_PATH", cfgPath)
		assert.True(t, isTelemetryEnabled())
	})
}
