package datawarehouse_test

import (
	"context"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	warehouse "github.com/scaleway/scaleway-cli/v2/internal/namespaces/datawarehouse/v1beta1"
	datawarehouse "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/stretchr/testify/require"
)

func TestUserUpdatePassword(t *testing.T) {
	const cmd = "scw datawarehouse user update deployment-id=11111111-1111-1111-1111-111111111111 name=alice is-admin=true"

	for _, test := range []struct {
		name     string
		argument string
		want     *string
	}{
		{name: "omitted"},
		{name: "empty", argument: " password="},
		{name: "provided", argument: " password=Example123!", want: new("Example123!")},
	} {
		t.Run(test.name, func(t *testing.T) {
			commands := warehouse.GetCommands()
			// The cassette matches the PATCH by method and URL only.
			commands.MustFind("datawarehouse", "user", "update").AddInterceptors(
				func(ctx context.Context, args any, next core.CommandRunner) (any, error) {
					result, err := next(ctx, args)
					require.Equal(t, test.want, args.(*datawarehouse.UpdateUserRequest).Password)

					return result, err
				},
			)
			core.Test(&core.TestConfig{
				Commands: commands,
				Cmd:      cmd + test.argument,
				Check:    core.TestCheckExitCode(0),
			})(t)
		})
	}
}
