package mongodb

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/passwordgenerator"
	mongodb "github.com/scaleway/scaleway-sdk-go/api/mongodb/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type UserResult struct {
	*mongodb.User
	Password string `json:"password,omitempty"`
}

func userCreateBuilder(c *core.Command) *core.Command {
	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := mongodb.NewAPI(core.ExtractClient(ctx))
		req := argsI.(*mongodb.CreateUserRequest)

		generated := req.Password == ""
		var err error
		req.Password, err = passwordgenerator.Resolve(req.Password)
		if err != nil {
			return nil, err
		}

		user, err := api.CreateUser(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := UserResult{User: user}
		if generated {
			result.Password = req.Password
		}

		return result, nil
	}

	return c
}
