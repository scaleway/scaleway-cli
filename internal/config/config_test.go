package config_test

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoadConfig_NullAlias(t *testing.T) {
	for name, content := range map[string]string{
		"empty alias": "output: human\nalias:\n",
		"null alias":  "alias: null\n",
		"empty file":  "",
		"null file":   "null\n",
	} {
		t.Run(name, func(t *testing.T) {
			path := filepath.Join(t.TempDir(), "cli.yaml")
			require.NoError(t, os.WriteFile(path, []byte(content), 0o600))

			cfg, err := config.LoadConfig(path)
			require.NoError(t, err)
			require.NotNil(t, cfg)
			require.NotNil(t, cfg.Alias)
			assert.Empty(t, cfg.Alias.Aliases)
		})
	}
}
