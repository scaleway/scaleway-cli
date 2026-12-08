package container

import (
	"context"
	"errors"
	"reflect"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	cockpit "github.com/scaleway/scaleway-cli/v2/internal/namespaces/cockpit/v1"
	container "github.com/scaleway/scaleway-sdk-go/api/container/v1"
	"github.com/scaleway/scaleway-sdk-go/scw"
)

type containerLogsRequest struct {
	ContainerID  string
	Region       scw.Region
	TimeSpan     time.Duration
	EntryCount   *int
	Stream       bool
	PollInterval time.Duration
}

// resource resolves the container's project (container -> namespace -> project) so the Cockpit
// data source lookup is scoped to the right project, not just the default one.
func (r *containerLogsRequest) resource(ctx context.Context) (cockpit.Resource, error) {
	api := container.NewAPI(core.ExtractClient(ctx))

	c, err := api.GetContainer(&container.GetContainerRequest{
		ContainerID: r.ContainerID,
		Region:      r.Region,
	}, scw.WithContext(ctx))
	if err != nil {
		return cockpit.Resource{}, err
	}

	ns, err := api.GetNamespace(&container.GetNamespaceRequest{
		NamespaceID: c.NamespaceID,
		Region:      r.Region,
	}, scw.WithContext(ctx))
	if err != nil {
		return cockpit.Resource{}, err
	}

	return cockpit.Resource{
		Type:      "serverless_container",
		ID:        r.ContainerID,
		ProjectID: ns.ProjectID,
		Region:    r.Region,
	}, nil
}

func containerLogs() *core.Command {
	return &core.Command{
		Short:     `Show container logs`,
		Long:      `Display the logs of a container from the last 2 hours`,
		Namespace: "container",
		Resource:  "container",
		Verb:      "logs",
		Groups:    []string{"utility"},
		ArgsType:  reflect.TypeFor[containerLogsRequest](),
		ArgSpecs: core.ArgSpecs{
			{
				Name:       "container-id",
				Short:      "ID of the container which logs are to be displayed",
				Positional: true,
			},
			{
				Name:    "time-span",
				Short:   "Time range for which to retrieve container logs in duration format, defaults to 2h",
				Default: core.DefaultValueSetter("2h"),
			},
			{
				Name:  "entry-count",
				Short: "Maximum number of log entries to be displayed",
				ValidateFunc: func(_ *core.ArgSpec, value any) error {
					v, ok := value.(*int)
					if !ok || v == nil {
						return nil
					}
					if *v < 0 {
						return errors.New("entry-count must be non-negative")
					}

					return nil
				},
			},
			core.StreamArgSpec(),
			{
				Name:    "poll-interval",
				Short:   "How often to poll Cockpit for new lines when stream=true",
				Default: core.DefaultValueSetter("2s"),
			},
			core.RegionArgSpec(
				scw.RegionFrPar,
				scw.RegionNlAms,
				scw.RegionPlWaw,
			),
		},
		Run: func(ctx context.Context, argsI any) (any, error) {
			args := argsI.(*containerLogsRequest)

			resource, err := args.resource(ctx)
			if err != nil {
				return nil, err
			}

			return cockpit.Recent(ctx, resource, args.TimeSpan, args.EntryCount)
		},
		StreamFunc: func(ctx context.Context, argsI any, emit func(any) error) error {
			args := argsI.(*containerLogsRequest)

			resource, err := args.resource(ctx)
			if err != nil {
				return err
			}

			return cockpit.Stream(ctx, resource, args.TimeSpan, args.PollInterval, emit)
		},
	}
}
