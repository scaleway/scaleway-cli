package searchdb

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/passwordgenerator"
	searchdb "github.com/scaleway/scaleway-sdk-go/api/searchdb/v1alpha1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type CreateDeploymentResult struct {
	*searchdb.Deployment
	Password string `json:"password,omitempty"`
}

type UserResult struct {
	*searchdb.User
	Password string `json:"password,omitempty"`
}

func deploymentCreateBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("password").Short += ". Leave empty to generate a password when user-name is set."

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := searchdb.NewAPI(core.ExtractClient(ctx))
		req := argsI.(*searchdb.CreateDeploymentRequest)

		generated := req.UserName != nil && *req.UserName != "" &&
			(req.Password == nil || *req.Password == "")
		if generated {
			password, err := passwordgenerator.ResolvePtr(req.Password)
			if err != nil {
				return nil, err
			}
			req.Password = password
		}

		deployment, err := api.CreateDeployment(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := CreateDeploymentResult{Deployment: deployment}
		if generated {
			result.Password = *req.Password
		}

		return result, nil
	}

	return c
}

func userCreateBuilder(c *core.Command) *core.Command {
	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := searchdb.NewAPI(core.ExtractClient(ctx))
		req := argsI.(*searchdb.CreateUserRequest)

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
