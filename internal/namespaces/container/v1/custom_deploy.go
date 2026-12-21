//go:build darwin || linux || windows

package container

import (
	"context"
	"encoding/base64"
	"encoding/json/v2"
	"errors"
	"fmt"
	"io"
	"path/filepath"
	"reflect"
	"time"

	"github.com/containerd/platforms"
	"github.com/moby/go-archive"
	"github.com/moby/moby/api/types/jsonstream"
	dockerregistry "github.com/moby/moby/api/types/registry"
	docker "github.com/moby/moby/client"
	"github.com/moby/moby/client/pkg/jsonmessage"
	ocispec "github.com/opencontainers/image-spec/specs-go/v1"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/namespaces/container/v1/getorcreate"
	"github.com/scaleway/scaleway-sdk-go/api/container/v1"
	"github.com/scaleway/scaleway-sdk-go/api/registry/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type containerDeployRequest struct {
	Region scw.Region

	Name string

	Dockerfile  string
	BuildSource string
	Cache       bool
	BuildArgs   map[string]*string
	Platform    string

	NamespaceID *string
	Port        uint32
}

func containerDeployCommand() *core.Command {
	return &core.Command{
		Short:     `Deploy a container`,
		Long:      `Automatically build and deploy a container.`,
		Namespace: "container",
		Resource:  "deploy",
		Groups:    []string{"workflow"},
		ArgsType:  reflect.TypeFor[containerDeployRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:  "name",
				Short: "Name of the application (defaults to build-source's directory name)",
			},
			{
				Name:    "dockerfile",
				Short:   "Path to the Dockerfile",
				Default: core.DefaultValueSetter("Dockerfile"),
			},
			{
				Name:    "build-source",
				Short:   "Path to the build context",
				Default: core.DefaultValueSetter("."),
			},
			{
				Name:    "cache",
				Short:   "Use cache when building the image",
				Default: core.DefaultValueSetter("true"),
			},
			{
				Name:     "build-args.{key}",
				Short:    "Build-time variables",
				Required: false,
			},
			{
				Name:  "platform",
				Short: "Target platform to build for (e.g. linux/amd64, linux/arm64)",
			},
			{
				Name:    "port",
				Short:   "Port to expose",
				Default: core.DefaultValueSetter("8080"),
			},
			{
				Name:  "namespace-id",
				Short: "Container Namespace ID to deploy to",
			},
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.RegionNlAms,
				scw.RegionPlWaw,
				scw.Region(core.AllLocalities),
			),
		},
		Run: containerDeployRun,
	}
}

func containerDeployRun(ctx context.Context, argsI any) (i any, e error) {
	args := argsI.(*containerDeployRequest)
	buildSource, err := filepath.Abs(args.BuildSource)
	if err != nil {
		return nil, err
	}
	args.BuildSource = buildSource

	if args.Name == "" {
		args.Name = filepath.Base(args.BuildSource)
		if args.Name == "." {
			return nil, errors.New(
				"unable to determine application name, please specify it with name=",
			)
		}

		args.Name = "app-" + args.Name
	}

	logger := core.ExtractLogger(ctx)
	httpClient := core.ExtractHTTPClient(ctx)
	client := core.ExtractClient(ctx)
	containerAPI := container.NewAPI(client)
	registryAPI := registry.NewAPI(client)

	var namespace *container.Namespace
	if args.NamespaceID != nil {
		logger.Info("Fetching namespace")

		namespace, err = containerAPI.GetNamespace(&container.GetNamespaceRequest{
			Region:      args.Region,
			NamespaceID: *args.NamespaceID,
		}, scw.WithContext(ctx))
	} else {
		logger.Info("Creating or fetching namespace")

		namespace, err = getorcreate.Namespace(ctx, containerAPI, args.Region, args.Name)
		if err != nil {
			return nil, err
		}
	}
	if err != nil {
		return nil, fmt.Errorf("could not fetch namespace: %w", err)
	}

	logger.Info("Creating or fetching image registry")

	registryNamespace, err := getorcreate.Registry(ctx, registryAPI, args.Region, namespace.Name)
	if err != nil {
		return nil, err
	}
	tag := registryNamespace.Endpoint + "/" + args.Name + ":latest"

	logger.Info("Packing image")

	tar, err := archive.TarWithOptions(args.BuildSource, &archive.TarOptions{})
	if err != nil {
		return nil, fmt.Errorf("could not create tar: %w", err)
	}

	logger.Info("Building image")

	dockerClient, err := docker.New(docker.FromEnv, docker.WithHTTPClient(httpClient))
	if err != nil {
		return nil, fmt.Errorf("could not connect to Docker: %w", err)
	}
	defer dockerClient.Close()

	imageBuildResponse, err := dockerClient.ImageBuild(ctx, tar, docker.ImageBuildOptions{
		Dockerfile: args.Dockerfile,
		Tags:       []string{tag},
		NoCache:    !args.Cache,
		BuildArgs:  args.BuildArgs,
		Platforms:  ParsePlatforms(args.Platform),
	})
	if err != nil {
		return nil, fmt.Errorf("could not build image: %w", errors.Unwrap(err))
	}
	defer imageBuildResponse.Body.Close()

	err = processDockerStream(ctx, imageBuildResponse.Body, "build")
	if err != nil {
		return nil, err
	}

	accessKey, _ := client.GetAccessKey()
	secretKey, _ := client.GetSecretKey()
	authConfig := dockerregistry.AuthConfig{
		ServerAddress: registryNamespace.Endpoint,
		Username:      accessKey,
		Password:      secretKey,
	}

	encodedJSON, err := json.Marshal(authConfig)
	if err != nil {
		return nil, fmt.Errorf("could not marshal auth config: %w", err)
	}

	authStr := base64.URLEncoding.EncodeToString(encodedJSON)

	logger.Info("Pushing image")

	imagePushResponse, err := dockerClient.ImagePush(
		ctx,
		tag,
		docker.ImagePushOptions{RegistryAuth: authStr},
	)
	if err != nil {
		return nil, fmt.Errorf("could not push image: %w", err)
	}
	defer imagePushResponse.Close()

	err = processDockerStream(ctx, imagePushResponse, "push")
	if err != nil {
		return nil, err
	}

	logger.Info("Creating or fetching container")

	targetContainer, err := getorcreate.Container(
		ctx,
		containerAPI,
		args.Region,
		namespace.ID,
		args.Name,
		tag,
		args.Port,
	)
	if err != nil {
		return nil, fmt.Errorf("could not get or create container: %w", err)
	}

	logger.Info("Waiting for container to be available")

	targetContainer, err = containerAPI.WaitForContainer(&container.WaitForContainerRequest{
		Region:        args.Region,
		ContainerID:   targetContainer.ID,
		Timeout:       new(12*time.Minute + 30*time.Second),
		RetryInterval: core.DefaultRetryInterval,
	}, scw.WithContext(ctx))
	if err != nil {
		return nil, fmt.Errorf("failed to deploy container: %w", err)
	}

	logger.Info("Done")

	return targetContainer, nil
}

func processDockerStream(ctx context.Context, stream io.Reader, operation string) error {
	logger := core.ExtractLogger(ctx)

	err := jsonmessage.DisplayStream(
		stream,
		io.Discard,
		jsonmessage.WithMessagePrinter(func(message jsonstream.Message, _ io.Writer) error {
			if message.Error != nil {
				return message.Error
			}

			if message.Stream != "" {
				logger.Debugf("%s", message.Stream)

				return nil
			}

			// Skip progress updates to keep debug logs readable.
			if message.Progress != nil {
				return nil
			}

			if message.Status != "" {
				if message.ID != "" {
					logger.Debugf("%s: %s\n", message.ID, message.Status)
				} else {
					logger.Debugf("%s\n", message.Status)
				}
			}

			return nil
		}),
	)
	if err != nil {
		if jerr, ok := errors.AsType[*jsonstream.Error](err); ok {
			// If no error code is set, default to 1
			if jerr.Code == 0 {
				jerr.Code = 1
			}

			return fmt.Errorf(
				"docker %s failed with error code %d: %s",
				operation,
				jerr.Code,
				jerr.Message,
			)
		}
		return err
	}

	return nil
}

// ParsePlatforms parses a platform string (e.g. "linux/amd64", "linux/arm64/v8")
// into a slice of OCI platforms suitable for the Docker ImageBuildOptions.
func ParsePlatforms(platform string) []ocispec.Platform {
	if platform == "" {
		return nil
	}

	p, err := platforms.Parse(platform)
	if err != nil {
		return nil
	}

	return []ocispec.Platform{p}
}
