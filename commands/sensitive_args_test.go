package commands_test

import (
	"context"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/commands"
	"github.com/stretchr/testify/require"
)

// TestMarkSensitiveArgs_RealCatalogue asserts that markSensitiveArgs, as wired
// into GetCommands, flips Sensitive on the real assembled command catalogue.
// The unit test in core/ only covers hand-built ArgSpecs; this one exercises
// the actual registry against generated and custom commands.
func TestMarkSensitiveArgs_RealCatalogue(t *testing.T) {
	cmds := commands.GetCommands(context.Background())

	assertSensitive := func(t *testing.T, want bool, argName string, path ...string) {
		t.Helper()
		cmd := cmds.Find(path...)
		require.NotNil(t, cmd, "command %v not found in catalogue", path)
		spec := cmd.ArgSpecs.GetByName(argName)
		require.NotNil(t, spec, "arg %q not found on command %v", argName, path)
		require.Equal(t, want, spec.Sensitive,
			"arg %q on command %v: Sensitive = %v, want %v", argName, path, spec.Sensitive, want)
	}

	// Named entry from the shared list, applied on a generated command.
	assertSensitive(t, true, "password", "rdb", "instance", "create")

	// Context-guarded "data": sensitive only for secret version create.
	assertSensitive(t, true, "data", "secret", "version", "create")

	// Gaps closed in this PR.
	assertSensitive(t, true, "source.secret", "inference", "model", "import")
	// Uses the post-override name set by lb custom code (custom_certificate.go),
	// so this also guards against the arg being renamed without updating the registry.
	assertSensitive(t, true, "custom-certificate-chain", "lb", "certificate", "create")

	// An ordinary argument must stay readable.
	assertSensitive(t, false, "name", "rdb", "instance", "create")
}
