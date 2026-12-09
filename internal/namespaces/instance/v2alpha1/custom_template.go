package instance

import (
	"context"
	"fmt"
	"reflect"

	"github.com/scaleway/scaleway-cli/v2/core"
	instance "github.com/scaleway/scaleway-sdk-go/api/instance/v2alpha1"
)

type customCreateTemplateRequest struct {
	*instance.CreateTemplateRequest
	PublicIPv4Count uint32
	PublicIPv6Count uint32
}

func TemplateCreateBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("name").Default = core.RandomValueGenerator("tmpl")
	c.ArgSpecs.GetByName("server-type").Required = true
	c.ArgSpecs.GetByName("public-ip-v4-count").Name = "public-ipv4-count"
	c.ArgSpecs.GetByName("public-ip-v6-count").Name = "public-ipv6-count"

	c.ArgsType = reflect.TypeFor[customCreateTemplateRequest]()

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		args := argsI.(*customCreateTemplateRequest)

		request := args.CreateTemplateRequest
		request.PublicIPV4Count = args.PublicIPv4Count
		request.PublicIPV6Count = args.PublicIPv6Count

		return runner(ctx, request)
	}

	return c
}

type customUpdateTemplateRequest struct {
	*instance.UpdateTemplateRequest
	PublicIPv4Count uint32
	PublicIPv6Count uint32
	Volumes         []*instance.CreateTemplateRequestVolumeTemplate
	PrivateNetworks []*instance.CreateTemplateRequestPrivateNetworkTemplate
}

func TemplateUpdateBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true
	c.ArgSpecs.GetByName("public-ip-v4-count").Name = "public-ipv4-count"
	c.ArgSpecs.GetByName("public-ip-v6-count").Name = "public-ipv6-count"
	c.ArgSpecs.GetByName("update-volumes.volumes.{index}.volume-type").Name = "volumes.{index}.volume-type"
	c.ArgSpecs.GetByName("update-volumes.volumes.{index}.name").Name = "volumes.{index}.name"
	c.ArgSpecs.GetByName("update-volumes.volumes.{index}.tags.{index}").Name = "volumes.{index}.tags.{index}"
	c.ArgSpecs.GetByName("update-volumes.volumes.{index}.size").Name = "volumes.{index}.size"
	c.ArgSpecs.GetByName("update-volumes.volumes.{index}.base-snapshot-id").Name = "volumes.{index}.base-snapshot-id"
	c.ArgSpecs.GetByName("update-volumes.volumes.{index}.image-label").Name = "volumes.{index}.image-label"
	c.ArgSpecs.GetByName("update-volumes.volumes.{index}.perf-iops").Name = "volumes.{index}.perf-iops"
	c.ArgSpecs.GetByName("update-private-networks.private-networks.{index}.private-network-id").Name = "private-networks.{index}.private-network-id"

	c.ArgsType = reflect.TypeFor[customUpdateTemplateRequest]()

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		args := argsI.(*customUpdateTemplateRequest)

		request := args.UpdateTemplateRequest
		request.PublicIPV4Count = &args.PublicIPv4Count
		request.PublicIPV6Count = &args.PublicIPv6Count
		request.UpdateVolumes = &instance.UpdateTemplateRequestUpdateVolumes{Volumes: args.Volumes}
		request.UpdatePrivateNetworks = &instance.UpdateTemplateRequestUpdatePrivateNetworks{
			PrivateNetworks: args.PrivateNetworks,
		}

		return runner(ctx, request)
	}

	return c
}

func TemplateDeleteBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true

	return c
}

func TemplateGetBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true

	return c
}

func TemplateCheckBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true

	return c
}

func TemplateCreateServerBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true
	c.ArgSpecs.GetByName("name").Default = core.RandomValueGenerator("tmpl")

	return c
}

func TemplateListBuilder(c *core.Command) *core.Command {
	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		rawResp, err := runner(ctx, argsI)
		if err != nil {
			return rawResp, err
		}

		templateList, ok := rawResp.(*instance.ListTemplatesResponse)
		if !ok {
			return "", fmt.Errorf(
				"expected response of type instance.ListTemplatesResponse, got %T",
				rawResp,
			)
		}

		return templateList.Templates, nil
	}

	c.View = &core.View{
		Fields: []*core.ViewField{
			{
				FieldName: "ID",
			},
			{
				FieldName: "Name",
			},
			{
				FieldName: "ServerType",
			},
			{
				FieldName: "Zone",
			},
			{
				FieldName: "Tags",
			},
			{
				FieldName: "ServerTags",
			},
			{
				FieldName: "PublicIPV4Count",
			},
			{
				FieldName: "PublicIPV6Count",
			},
			{
				FieldName: "SecurityGroupID",
			},
			{
				FieldName: "PlacementGroupID",
			},
			{
				FieldName: "FilesystemIDs",
			},
			{
				FieldName: "ProjectID",
			},
			{
				FieldName: "CreatedAt",
			},
			{
				FieldName: "UpdatedAt",
			},
		},
	}

	return c
}

//
// User Data
//

func TemplateSetUserDataBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true
	c.ArgSpecs.GetByName("content").CanLoadFile = true

	return c
}

func TemplateGetUserDataBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true

	return c
}

func TemplateListUserDataKeysBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true

	c.Interceptor = func(ctx context.Context, argsI any, runner core.CommandRunner) (any, error) {
		rawResp, err := runner(ctx, argsI)
		if err != nil {
			return rawResp, err
		}

		keyList, ok := rawResp.(*instance.ListTemplateUserDataKeysResponse)
		if !ok {
			return "", fmt.Errorf(
				"expected response of type instance.ListTemplateUserDataKeysResponse, got %T",
				rawResp,
			)
		}

		return keyList.Keys, nil
	}

	return c
}

func TemplateDeleteUserDataBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true

	return c
}

//
// Cloud Init
//

func TemplateSetCloudInitBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true
	c.ArgSpecs.GetByName("content").CanLoadFile = true

	return c
}

func TemplateGetCloudInitBuilder(c *core.Command) *core.Command {
	c.ArgSpecs.GetByName("template-id").Positional = true

	return c
}
