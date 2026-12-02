package datawarehouse

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/passwordgenerator"
	datawarehouse "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type CreateDeploymentResult struct {
	*datawarehouse.Deployment
	Password string `json:"password,omitempty"`
}

type UserResult struct {
	*datawarehouse.User
	Password string `json:"password,omitempty"`
}

func deploymentCreateBuilder(c *core.Command) *core.Command {
	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := datawarehouse.NewAPI(core.ExtractClient(ctx))
		req := argsI.(*datawarehouse.CreateDeploymentRequest)

		generated := req.Password == ""
		var err error
		req.Password, err = passwordgenerator.Resolve(req.Password)
		if err != nil {
			return nil, err
		}

		deployment, err := api.CreateDeployment(req, scw.WithContext(ctx))
		if err != nil {
			return nil, err
		}

		result := CreateDeploymentResult{Deployment: deployment}
		if generated {
			result.Password = req.Password
		}

		return result, nil
	}

	return c
}

func userCreateBuilder(c *core.Command) *core.Command {
	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := datawarehouse.NewAPI(core.ExtractClient(ctx))
		req := argsI.(*datawarehouse.CreateUserRequest)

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

func userUpdateBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("password").Short += ". Leave empty to keep the current password."

	run := c.Run
	c.Run = func(ctx context.Context, args any) (any, error) {
		req := args.(*datawarehouse.UpdateUserRequest)
		if req.Password != nil && *req.Password == "" {
			req.Password = nil
		}

		return run(ctx, req)
	}

	return c
}
