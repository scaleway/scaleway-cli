package core_test

import (
	"context"
	"os"
	"path/filepath"
	"reflect"
	"testing"
	"time"

	"github.com/hashicorp/go-version"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/args"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func Test_IsRelease(t *testing.T) {
	tests := []struct {
		name    string
		version *version.Version
		want    bool
	}{
		{"nil version", nil, false},
		{"stable release", version.Must(version.NewSemver("v2.69.0")), true},
		{"dev build", version.Must(version.NewSemver("v2+dev")), false},
		{"dev prerelease", version.Must(version.NewSemver("v2.69.0-dev")), false},
		{"go install pseudo-version", version.Must(version.NewSemver("v2.69.1-0.20261229120000-abcdef123456")), false},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			buildInfo := &core.BuildInfo{Version: test.version}
			require.Equal(t, test.want, buildInfo.IsRelease())
		})
	}
}

var fakeCommand = &core.Command{
	Namespace:            "plop",
	ArgsType:             reflect.TypeFor[args.RawArgs](),
	AllowAnonymousClient: true,
	Run: func(_ context.Context, _ any) (i any, e error) {
		return &core.SuccessResult{}, nil
	},
}

// These tests needs to run in sequence since they are modifying a file on the filesystem
func Test_CheckVersion(t *testing.T) {
	t.Run("Outdated version", core.Test(&core.TestConfig{
		Commands: core.NewCommands(fakeCommand),
		BuildInfo: &core.BuildInfo{
			Version: version.Must(version.NewSemver("v1.20")),
		},
		Cmd:        "scw plop",
		Check:      core.TestCheckGolden(),
		TmpHomeDir: true,
	}))

	t.Run("Up to date version", core.Test(&core.TestConfig{
		Commands: core.NewCommands(fakeCommand),
		BuildInfo: &core.BuildInfo{
			Version: version.Must(version.NewSemver("v99.99")),
		},
		Cmd:        "scw plop -D",
		Check:      core.TestCheckGolden(),
		TmpHomeDir: true,
	}))

	t.Run("Already checked", core.Test(&core.TestConfig{
		Commands: core.NewCommands(fakeCommand),
		BuildInfo: &core.BuildInfo{
			Version: version.Must(version.NewSemver("v1.0")),
		},
		BeforeFunc: func(ctx *core.BeforeFuncCtx) error {
			return core.CreateAndCloseFile(
				core.GetLatestVersionUpdateFilePath(ctx.OverrideEnv[scw.ScwCacheDirEnv]),
			)
		},
		Cmd:        "scw plop -D",
		Check:      core.TestCheckGolden(),
		TmpHomeDir: true,
	}))

	t.Run("Check more than 24h ago", core.Test(&core.TestConfig{
		Commands: core.NewCommands(fakeCommand),
		BuildInfo: &core.BuildInfo{
			Version: version.Must(version.NewSemver("v1.0")),
		},
		BeforeFunc: func(ctx *core.BeforeFuncCtx) error {
			filePath := core.GetLatestVersionUpdateFilePath(ctx.OverrideEnv[scw.ScwCacheDirEnv])
			err := core.CreateAndCloseFile(filePath)
			require.NoError(t, err)
			twoDaysAgo := time.Now().Local().Add(-2 * time.Hour * 24)

			return os.Chtimes(filePath, twoDaysAgo, twoDaysAgo)
		},
		Cmd:        "scw plop",
		Check:      core.TestCheckGolden(),
		TmpHomeDir: true,
	}))

	t.Run("JSON output from config", core.Test(&core.TestConfig{
		Commands: core.NewCommands(fakeCommand),
		BuildInfo: &core.BuildInfo{
			Version: version.Must(version.NewSemver("v1.20")),
		},
		BeforeFunc: func(ctx *core.BeforeFuncCtx) error {
			configPath := filepath.Join(ctx.OverrideEnv["HOME"], ".config", "scw", "cli.yaml")
			if err := os.MkdirAll(filepath.Dir(configPath), 0o700); err != nil {
				return err
			}

			return os.WriteFile(configPath, []byte("output: json\n"), 0o600)
		},
		Cmd: "scw plop",
		Check: func(t *testing.T, ctx *core.CheckFuncCtx) {
			t.Helper()
			assert.NotContains(t, ctx.LogBuffer, "A new version of scw is available")
		},
		TmpHomeDir: true,
	}))
}
