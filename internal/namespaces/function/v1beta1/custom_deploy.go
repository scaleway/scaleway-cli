//go:build !wasm

package function

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	function "github.com/scaleway/scaleway-sdk-go/api/function/v1beta1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type functionDeployRequest struct {
	NamespaceID string                   `json:"namespace_id"`
	ZipFile     string                   `json:"zip_file"`
	Runtime     function.FunctionRuntime `json:"runtime"`
	Name        string                   `json:"name"`
	Region      scw.Region               `json:"region"`
}

func functionDeploy() *core.Command {
	functionCreate := functionFunctionCreate()

	return &core.Command{
		Short:     `Deploy a function`,
		Long:      `Create or fetch, upload and deploy your function`,
		Namespace: "function",
		Resource:  "deploy",
		Groups:    []string{"workflow"},
		ArgsType:  reflect.TypeFor[functionDeployRequest](),
		ArgSpecs: []*core.ArgSpec{
			{
				Name:  "namespace-id",
				Short: "Function Namespace ID to deploy to",
			},
			{
				Name:     "name",
				Short:    "Name of the function to deploy, will be used in namespace's name if no ID is provided",
				Required: true,
			},
			{
				Name:       "runtime",
				EnumValues: functionCreate.ArgSpecs.GetByName("runtime").EnumValues,
				Required:   true,
			},
			{
				Name:     "zip-file",
				Short:    "Path of the zip file that contains your code",
				Required: true,
			},
			core.RegionArgSpec((&function.API{}).Regions()...),
		},
		Run: func(ctx context.Context, argsI any) (any, error) {
			args := argsI.(*functionDeployRequest)
			logger := core.ExtractLogger(ctx)
			client := core.ExtractClient(ctx)
			httpClient := core.ExtractHTTPClient(ctx)
			functionAPI := function.NewAPI(client)

			if err := validateRuntime(functionAPI, args.Region, args.Runtime); err != nil {
				return nil, err
			}

			zipFileStat, err := os.Stat(args.ZipFile)
			if err != nil {
				return nil, fmt.Errorf("failed to stat zip-file: %w", err)
			}

			if zipFileStat.Size() < 0 {
				return nil, errors.New("invalid zip-file, invalid size")
			}

			// Fetch the namespace from its ID, or list/create the namespace matching args.Name.
			var namespace *function.Namespace
			if args.NamespaceID != "" {
				logger.Info("Fetching namespace")

				namespace, err = functionAPI.WaitForNamespace(&function.WaitForNamespaceRequest{
					NamespaceID:   args.NamespaceID,
					Region:        args.Region,
					RetryInterval: core.DefaultRetryInterval,
				})
				if err != nil {
					return nil, fmt.Errorf("could not fetch namespace: %w", err)
				}
			} else {
				logger.Info("Creating or fetching namespace")

				namespaceName := args.Name

				namespaces, err := functionAPI.ListNamespaces(&function.ListNamespacesRequest{
					Region: args.Region,
					Name:   &namespaceName,
				})
				if err != nil {
					return nil, fmt.Errorf("failed to list namespaces: %w", err)
				}
				for _, ns := range namespaces.Namespaces {
					if ns.Name == namespaceName {
						namespace = ns

						break
					}
				}
				if namespace == nil {
					namespace, err = functionAPI.CreateNamespace(&function.CreateNamespaceRequest{
						Name:   namespaceName,
						Region: args.Region,
					}, scw.WithContext(ctx))
					if err != nil {
						return nil, fmt.Errorf("could not create namespace: %w", err)
					}

					namespace, err = functionAPI.WaitForNamespace(&function.WaitForNamespaceRequest{
						NamespaceID:   namespace.ID,
						Region:        namespace.Region,
						RetryInterval: core.DefaultRetryInterval,
					})
					if err != nil {
						return nil, fmt.Errorf("could not fetch created namespace: %w", err)
					}
				}
			}

			// List the namespace for a matching function and create one when absent.
			logger.Info("Checking function")

			functionName := args.Name
			functions, err := functionAPI.ListFunctions(&function.ListFunctionsRequest{
				Name:        &functionName,
				NamespaceID: namespace.ID,
				Region:      namespace.Region,
			})
			if err != nil {
				return nil, fmt.Errorf("failed to list functions: %w", err)
			}
			var fc *function.Function
			for _, f := range functions.Functions {
				if f.Name == functionName {
					fc = f

					break
				}
			}
			if fc == nil {
				logger.Info("Creating function")
				fc, err = functionAPI.CreateFunction(&function.CreateFunctionRequest{
					Name:        functionName,
					NamespaceID: namespace.ID,
					Runtime:     args.Runtime,
					Region:      namespace.Region,
				}, scw.WithContext(ctx))
				if err != nil {
					return nil, fmt.Errorf("could not create function: %w", err)
				}
			}

			// Upload the zip to the pre-signed URL.
			logger.Info("Uploading function")

			uploadURL, err := functionAPI.GetFunctionUploadURL(&function.GetFunctionUploadURLRequest{
				Region:        fc.Region,
				FunctionID:    fc.ID,
				ContentLength: uint64(zipFileStat.Size()),
			})
			if err != nil {
				return nil, err
			}

			zip, err := os.Open(args.ZipFile)
			if err != nil {
				return nil, fmt.Errorf("failed to read zip file: %w", err)
			}
			defer zip.Close()

			req, err := http.NewRequest(http.MethodPut, uploadURL.URL, zip)
			if err != nil {
				return nil, fmt.Errorf("failed to init request: %w", err)
			}
			req = req.WithContext(ctx)
			req.ContentLength = zipFileStat.Size()

			for headerName, headerList := range uploadURL.Headers {
				for _, header := range *headerList {
					req.Header.Add(headerName, header)
				}
			}

			secretKey, _ := client.GetSecretKey()
			req.Header.Add("X-Auth-Token", secretKey)

			resp, err := httpClient.Do(req)
			if err != nil {
				return nil, fmt.Errorf("failed to send upload request: %w", err)
			}
			defer resp.Body.Close()

			if resp.StatusCode != http.StatusOK {
				return nil, fmt.Errorf("failed to upload function (Status: %d)", resp.StatusCode)
			}

			// Trigger the deploy and wait for the function to be ready.
			logger.Info("Deploying function")

			updated, err := functionAPI.UpdateFunction(&function.UpdateFunctionRequest{
				Region:     fc.Region,
				FunctionID: fc.ID,
				Runtime:    args.Runtime,
				Redeploy:   new(true),
			})
			if err != nil {
				return nil, err
			}

			logger.Info("Waiting for function to be available")

			f, err := functionAPI.WaitForFunction(&function.WaitForFunctionRequest{
				FunctionID:    updated.ID,
				Region:        updated.Region,
				RetryInterval: core.DefaultRetryInterval,
			})
			if err != nil {
				return nil, err
			}

			logger.Info("Done")
			return f, nil
		},
	}
}

func validateRuntime(api *function.API, region scw.Region, runtime function.FunctionRuntime) error {
	runtimeName := string(runtime)

	resp, err := api.ListFunctionRuntimes(&function.ListFunctionRuntimesRequest{
		Region: region,
	})
	if err != nil {
		return fmt.Errorf("failed to list available runtimes: %w", err)
	}
	for _, r := range resp.Runtimes {
		if r.Name == runtimeName {
			return nil
		}
	}

	return fmt.Errorf("invalid runtime %q", runtimeName)
}
