package datawarehouse_test

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	warehouse "github.com/scaleway/scaleway-cli/v2/internal/namespaces/datawarehouse/v1beta1"
	datawarehouse "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/stretchr/testify/require"
)

func TestUserUpdatePassword(t *testing.T) {
	command := warehouse.UserUpdateBuilder(&core.Command{
		ArgSpecs: core.ArgSpecs{{Name: "password"}},
		Run: func(_ context.Context, args any) (any, error) {
			return json.Marshal(args)
		},
	})

	for _, test := range []struct {
		name     string
		password *string
		want     string
	}{
		{name: "omitted", want: `{}`},
		{name: "empty", password: new(""), want: `{}`},
		{name: "provided", password: new("example"), want: `{"password":"example"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			request := &datawarehouse.UpdateUserRequest{Password: test.password}
			output, err := command.Run(t.Context(), request)
			require.NoError(t, err)
			require.JSONEq(t, test.want, string(output.([]byte)))
		})
	}
}
