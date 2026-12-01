package container

import (
	"context"
	"fmt"
	"reflect"
	"time"

	"github.com/dustin/go-humanize"
	"github.com/fatih/color"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/core/human"
	"github.com/scaleway/scaleway-sdk-go/api/container/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

var (
	containerDeployTimeout = 12*time.Minute + 30*time.Second

	containerStatusMarshalSpecs = human.EnumMarshalSpecs{
		container.ContainerStatusCreating:      &human.EnumMarshalSpec{Attribute: color.FgBlue},
		container.ContainerStatusDeleting:      &human.EnumMarshalSpec{Attribute: color.FgBlue},
		container.ContainerStatusError:         &human.EnumMarshalSpec{Attribute: color.FgRed},
		container.ContainerStatusLocked:        &human.EnumMarshalSpec{Attribute: color.FgRed},
		container.ContainerStatusLocking:       &human.EnumMarshalSpec{Attribute: color.FgBlue},
		container.ContainerStatusReady:         &human.EnumMarshalSpec{Attribute: color.FgGreen},
		container.ContainerStatusUnknownStatus: &human.EnumMarshalSpec{Attribute: color.Faint},
		container.ContainerStatusUpdating:      &human.EnumMarshalSpec{Attribute: color.FgBlue},
		container.ContainerStatusUpgrading:     &human.EnumMarshalSpec{Attribute: color.FgBlue},
	}
)

func waitForContainer(ctx context.Context, _, respI any) (any, error) {
	c := respI.(*container.Container)

	client := core.ExtractClient(ctx)
	api := container.NewAPI(client)

	return api.WaitForContainer(&container.WaitForContainerRequest{
		ContainerID:   c.ID,
		Region:        c.Region,
		Timeout:       new(containerDeployTimeout),
		RetryInterval: core.DefaultRetryInterval,
	})
}

func containerContainerRedeployBuilder(command *core.Command) *core.Command {
	command.WaitFunc = waitForContainer

	return command
}

func containerContainerCreateBuilder(command *core.Command) *core.Command {
	type createArgs struct {
		container.CreateContainerRequest
		MemoryLimitBytes *memoryLimitBytes
	}

	run := command.Run
	command.ArgsType = reflect.TypeFor[createArgs]()
	command.Run = func(ctx context.Context, input any) (any, error) {
		request := input.(*createArgs)
		request.CreateContainerRequest.MemoryLimitBytes = (*scw.Size)(request.MemoryLimitBytes)

		return run(ctx, &request.CreateContainerRequest)
	}
	command.WaitFunc = waitForContainer

	return command
}

func containerContainerUpdateBuilder(command *core.Command) *core.Command {
	type updateArgs struct {
		container.UpdateContainerRequest
		MemoryLimitBytes *memoryLimitBytes
	}

	run := command.Run
	command.ArgsType = reflect.TypeFor[updateArgs]()
	command.Run = func(ctx context.Context, input any) (any, error) {
		request := input.(*updateArgs)
		request.UpdateContainerRequest.MemoryLimitBytes = (*scw.Size)(request.MemoryLimitBytes)

		return run(ctx, &request.UpdateContainerRequest)
	}
	command.WaitFunc = waitForContainer

	return command
}

type memoryLimitBytes scw.Size

func (size *memoryLimitBytes) UnmarshalArgs(value string) error {
	parsed, err := ParseMemoryLimitBytes(value)
	if err != nil {
		return err
	}
	*size = memoryLimitBytes(parsed)

	return nil
}

// ParseMemoryLimitBytes parses a memory limit expressed either in raw bytes
// (e.g. "536870912") or with a unit (e.g. "512MB", "1G", "1GB").
func ParseMemoryLimitBytes(value string) (scw.Size, error) {
	bytes, err := humanize.ParseBytes(value)
	if err != nil {
		return 0, fmt.Errorf(
			"%q must be a number of bytes or a value with a unit (e.g. 512MB, 1GB)",
			value,
		)
	}

	return scw.Size(bytes), nil
}
