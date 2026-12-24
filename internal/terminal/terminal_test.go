//go:build !wasm

package terminal_test

import (
	"os"
	"testing"

	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/internal/terminal"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStyleHonorsNoColor(t *testing.T) {
	oldNoColor := color.NoColor
	t.Cleanup(func() { color.NoColor = oldNoColor })
	t.Setenv("NO_COLOR", "")

	color.NoColor = true
	assert.Equal(t, "foo", terminal.Style("foo", color.FgRed))

	color.NoColor = false
	assert.Equal(t, "\x1b[31mfoo\x1b[0m", terminal.Style("foo", color.FgRed))
}

func TestGetWidthNoTTY(t *testing.T) {
	old := os.Stderr
	t.Cleanup(func() { os.Stderr = old })

	// Point stderr at a regular file so term.GetSize fails as it does in CI.
	f, err := os.CreateTemp(t.TempDir(), "stderr")
	require.NoError(t, err)
	os.Stderr = f

	// GetWidth must never be negative: -1 fed to strings.Repeat panics.
	assert.GreaterOrEqual(t, terminal.GetWidth(), 0)
}
