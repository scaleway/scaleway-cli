package audit_trail

import (
	"context"

	"github.com/scaleway/scaleway-cli/v2/core"
	audit_trail "github.com/scaleway/scaleway-sdk-go/api/audit_trail/v1alpha1"
)

func eventListBuilder(c *core.Command) *core.Command {
	c.View = &core.View{
		Fields: []*core.ViewField{
			{
				FieldName: "RecordedAt",
			},
			{
				Label:     "Name",
				FieldName: "Resources.<index>.Name",
			},
			{
				FieldName: "StatusCode",
			},
			{
				FieldName: "MethodName",
			},
			{
				Label:     "Principal",
				FieldName: "Principal.ID",
			},
			{
				FieldName: "SourceIP",
			},
			{
				FieldName: "ProjectID",
			},
			{
				FieldName: "ProductName",
			},
			{
				FieldName: "RequestBody",
			},
			{
				FieldName: "RequestID",
			},
			{
				Label:     "User-Agent",
				FieldName: "UserAgent",
			},
			{
				FieldName: "ID",
			},
			{
				FieldName: "ServiceName",
			},
			{
				Label:     "Type",
				FieldName: "Resources.<index>.Type",
			},
			{
				Label:     "ResourceID",
				FieldName: "Resources.<index>.ID",
			},
		},
	}

	c.AddInterceptors(
		func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
			originalRes, err := runner(ctx, argsI)
			if err != nil {
				return nil, err
			}

			eventsResponse := originalRes.(*audit_trail.ListEventsResponse)

			return eventsResponse.Events, nil
		},
	)

	return c
}
