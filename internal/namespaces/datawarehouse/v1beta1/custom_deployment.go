package datawarehouse

import (
	"context"
	"errors"
	"net/http"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	datawarehouse "github.com/scaleway/scaleway-sdk-go/api/datawarehouse/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

func deploymentUpdateBuilder(c *core.Command) *core.Command {
	c.WaitFunc = func(ctx context.Context, _, respI any) (any, error) {
		api := datawarehouse.NewAPI(core.ExtractClient(ctx))
		deployment := respI.(*datawarehouse.Deployment)

		return api.WaitForDeployment(&datawarehouse.WaitForDeploymentRequest{
			DeploymentID:  deployment.ID,
			Region:        deployment.Region,
			Timeout:       new(deploymentActionTimeout),
			RetryInterval: core.DefaultRetryInterval,
		})
	}

	return c
}

func deploymentDeleteBuilder(c *core.Command) *core.Command {
	c.WaitFunc = func(ctx context.Context, _, respI any) (any, error) {
		api := datawarehouse.NewAPI(core.ExtractClient(ctx))

		deployment, err := api.WaitForDeployment(&datawarehouse.WaitForDeploymentRequest{
			DeploymentID:  respI.(*datawarehouse.Deployment).ID,
			Region:        respI.(*datawarehouse.Deployment).Region,
			Timeout:       new(deploymentActionTimeout),
			RetryInterval: core.DefaultRetryInterval,
		})
		if err != nil {
			// if we get a 404 here, it means the resource was successfully deleted
			notFoundError := &scw.ResourceNotFoundError{}
			if responseError, ok := errors.AsType[*scw.ResponseError](
				err,
			); ok && responseError.StatusCode == http.StatusNotFound ||
				errors.As(err, &notFoundError) {
				return deployment, nil
			}

			return nil, err
		}

		return deployment, nil
	}

	return c
}

func deploymentWaitCommand() *core.Command {
	return &core.Command{
		Short:     "Wait for a deployment to reach a stable state",
		Long:      "Wait for a deployment to reach a stable state. This is similar to using the --wait flag.",
		Namespace: "datawarehouse",
		Resource:  "deployment",
		Verb:      "wait",
		ArgsType:  reflect.TypeFor[datawarehouse.WaitForDeploymentRequest](),
		Run: func(ctx context.Context, argsI any) (any, error) {
			api := datawarehouse.NewAPI(core.ExtractClient(ctx))

			return api.WaitForDeployment(&datawarehouse.WaitForDeploymentRequest{
				Region:        argsI.(*datawarehouse.WaitForDeploymentRequest).Region,
				DeploymentID:  argsI.(*datawarehouse.WaitForDeploymentRequest).DeploymentID,
				Timeout:       argsI.(*datawarehouse.WaitForDeploymentRequest).Timeout,
				RetryInterval: core.DefaultRetryInterval,
			})
		},
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "deployment-id",
				Short:      "ID of the deployment you want to wait for",
				Required:   true,
				Positional: true,
			},
			core.RegionArgSpec(scw.RegionFrPar),
			core.WaitTimeoutArgSpec(deploymentActionTimeout),
		},
		Examples: []*core.Example{
			{
				Short:    "Wait for a deployment to reach a stable state",
				ArgsJSON: `{"deployment_id": "11111111-1111-1111-1111-111111111111"}`,
			},
		},
	}
}
