package datawarehouse

import (
	"context"
	"encoding/json"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	datawarehouse "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
	"github.com/stretchr/testify/require"
)

func TestUserUpdatePassword(t *testing.T) {
	command := userUpdateBuilder(&core.Command{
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
		{name: "empty", password: scw.StringPtr(""), want: `{}`},
		{name: "provided", password: scw.StringPtr("example"), want: `{"password":"example"}`},
	} {
		t.Run(test.name, func(t *testing.T) {
			output, err := command.Run(t.Context(), &datawarehouse.UpdateUserRequest{Password: test.password})
			require.NoError(t, err)
			require.JSONEq(t, test.want, string(output.([]byte)))
		})
	}
}
