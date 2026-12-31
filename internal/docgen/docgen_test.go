package docgen_test

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/docgen"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestEscapeTableCell(t *testing.T) {
	assert.Equal(
		t,
		`(new \| ipv4 \| ipv6 \| both)`,
		docgen.EscapeTableCell("(new | ipv4 | ipv6 | both)"),
	)
}

func TestGenerateDocsResourceDescriptionNotDuplicated(t *testing.T) {
	commands := core.NewCommands(
		&core.Command{Namespace: "foo", Short: "Foo", Long: "Foo namespace"},
		&core.Command{Namespace: "foo", Resource: "bar", Short: "Bar", Long: "Bar description"},
	)
	outDir := t.TempDir()
	require.NoError(t, docgen.GenerateDocs(commands, outDir))

	doc, err := os.ReadFile(filepath.Join(outDir, "foo.md"))
	require.NoError(t, err)
	assert.Equal(t, 1, strings.Count(string(doc), "Bar description"))
}
