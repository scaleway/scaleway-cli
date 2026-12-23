package datawarehouse

import (
	"context"
	"errors"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/passwordgenerator"
	datawarehouse "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

const deploymentActionTimeout = 20 * time.Minute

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

		var generated bool
		var err error
		req.Password, generated, err = passwordgenerator.Resolve(req.Password)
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

	c.WaitFunc = func(ctx context.Context, _, respI any) (any, error) {
		prev := respI.(CreateDeploymentResult)
		api := datawarehouse.NewAPI(core.ExtractClient(ctx))

		deployment, err := api.WaitForDeployment(&datawarehouse.WaitForDeploymentRequest{
			DeploymentID:  prev.ID,
			Region:        prev.Region,
			Timeout:       new(deploymentActionTimeout),
			RetryInterval: core.DefaultRetryInterval,
		})
		if err != nil {
			return nil, err
		}

		return CreateDeploymentResult{Deployment: deployment, Password: prev.Password}, nil
	}

	return c
}

func userCreateBuilder(c *core.Command) *core.Command {
	passwordgenerator.ConfigureArg(c.ArgSpecs.GetByName("password"))

	c.Run = func(ctx context.Context, argsI any) (any, error) {
		api := datawarehouse.NewAPI(core.ExtractClient(ctx))
		req := argsI.(*datawarehouse.CreateUserRequest)

		var generated bool
		var err error
		req.Password, generated, err = passwordgenerator.Resolve(req.Password)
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
	password := c.ArgSpecs.GetByName("password")
	password.Short += ". Leave unset to keep the current password."
	password.ValidateFunc = func(argSpec *core.ArgSpec, value any) error {
		if ptr, ok := value.(*string); ok && ptr != nil && *ptr == "" {
			return &core.CliError{
				Err:  errors.New("password cannot be empty"),
				Hint: "Unset the password argument to keep the current password.",
			}
		}

		return core.DefaultArgSpecValidateFunc()(argSpec, value)
	}

	return c
}
