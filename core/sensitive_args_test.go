package core_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/stretchr/testify/require"
)

func Test_BootstrapRedactsSensitiveArguments(t *testing.T) {
	const secret = "dummy-secret-for-test"
	type commandArgs struct {
		Password string
		Name     string
		Users    []struct{ Password string }
		Secrets  map[string]string
	}

	core.Test(&core.TestConfig{
		Args: []string{
			"scw", "--debug", "test", "secret", "password=" + secret, "name=alice",
			"users.0.password=" + secret + "=nested", "secrets.key=" + secret,
		},
		Commands: core.NewCommands(&core.Command{
			Namespace:          "test",
			Resource:           "secret",
			ArgsType:           reflect.TypeFor[commandArgs](),
			DisableAfterChecks: true,
			ArgSpecs: core.ArgSpecs{
				{Name: "password", Sensitive: true},
				{Name: "name"},
				{Name: "users.{index}.password", Sensitive: true},
				{Name: "secrets.{key}", Sensitive: true},
			},
			Run: func(_ context.Context, args any) (any, error) {
				return args.(*commandArgs), nil
			},
		}),
		Check: func(t *testing.T, ctx *core.CheckFuncCtx) {
			t.Helper()
			require.NoError(t, ctx.Err)
			require.Zero(t, ctx.ExitCode)
			got := ctx.Result.(*commandArgs)
			require.Equal(t, secret, got.Password)
			require.Equal(t, secret+"=nested", got.Users[0].Password)
			require.Equal(t, secret, got.Secrets["key"])
			require.Contains(t, ctx.LogBuffer, "password=REDACTED")
			require.Contains(t, ctx.LogBuffer, "users.0.password=REDACTED")
			require.Contains(t, ctx.LogBuffer, "secrets.key=REDACTED")
			require.Contains(t, ctx.LogBuffer, "name=alice")
			require.NotContains(t, ctx.LogBuffer, secret)
		},
	})(t)
}

func Test_PositionalArgHintRedactsSensitiveArguments(t *testing.T) {
	const secret = "dummy-secret-for-test"
	type commandArgs struct {
		ResourceID string
		Password   string
	}

	core.Test(&core.TestConfig{
		// No positional argument is given, so the command fails with a hint that
		// reconstructs the command line. The sensitive value must not leak there.
		Args: []string{"scw", "test", "secret", "password=" + secret},
		Commands: core.NewCommands(&core.Command{
			Namespace:          "test",
			Resource:           "secret",
			ArgsType:           reflect.TypeFor[commandArgs](),
			DisableAfterChecks: true,
			ArgSpecs: core.ArgSpecs{
				{Name: "resource-id", Positional: true},
				{Name: "password", Sensitive: true},
			},
			Run: func(_ context.Context, args any) (any, error) {
				return args.(*commandArgs), nil
			},
		}),
		Check: func(t *testing.T, ctx *core.CheckFuncCtx) {
			t.Helper()
			require.Error(t, ctx.Err)
			out := string(ctx.Stderr)
			require.Contains(t, out, "password=REDACTED")
			require.NotContains(t, out, secret)
		},
	})(t)
}

func Test_UnmarshalErrorRedactsSensitiveArguments(t *testing.T) {
	const secret = "dummy-secret-for-test"
	type commandArgs struct {
		Secret int
	}

	core.Test(&core.TestConfig{
		// The value fails to parse as an int; the generic unmarshal error would
		// normally echo it back. A sensitive argument must stay hidden.
		Args: []string{"scw", "test", "secret", "secret=" + secret},
		Commands: core.NewCommands(&core.Command{
			Namespace:          "test",
			Resource:           "secret",
			ArgsType:           reflect.TypeFor[commandArgs](),
			DisableAfterChecks: true,
			ArgSpecs: core.ArgSpecs{
				{Name: "secret", Sensitive: true},
			},
			Run: func(_ context.Context, args any) (any, error) {
				return args.(*commandArgs), nil
			},
		}),
		Check: func(t *testing.T, ctx *core.CheckFuncCtx) {
			t.Helper()
			require.Error(t, ctx.Err)
			out := string(ctx.Stderr)
			require.Contains(t, out, "value for 'secret' argument")
			require.Contains(t, out, "hidden because the argument is marked sensitive")
			require.NotContains(t, out, secret)
		},
	})(t)
}
