package core_test

import (
	"context"
	"reflect"
	"testing"

	"github.com/c-bata/go-prompt"
	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/scaleway/scaleway-cli/v2/internal/alias"
	cliConfig "github.com/scaleway/scaleway-cli/v2/internal/config"
	"github.com/stretchr/testify/assert"
)

func TestShell_OptionToArgSpecName(t *testing.T) {
	tt := []struct {
		Option      string
		ArgSpecName string
	}{
		{
			"additional-volumes.0=hello",
			"additional-volumes.{index}",
		},
		{
			"pools.0.kubelet-args.",
			"pools.{index}.kubelet-args.{key}",
		},
	}
	for _, test := range tt {
		assert.Equal(t, core.OptionToArgSpecName(test.Option), test.ArgSpecName)
	}
}

func TestShell_isOption(t *testing.T) {
	tt := []struct {
		Arg      string
		IsOption bool
	}{
		{
			"image=",
			true,
		},
		{
			"pools.0.autoscaling=",
			true,
		},
		{
			"pools.0.kubelet-args.",
			true,
		},
	}
	for _, test := range tt {
		assert.Equal(
			t,
			core.ArgIsOption(test.Arg),
			test.IsOption,
			"%s option value is wrong",
			test.Arg,
		)
	}
}

// A positional value containing a dot looks like an option but has no matching arg spec.
func TestShell_CompletePositionalValueWithDot(t *testing.T) {
	type getArgs struct {
		Domain string
	}
	commands := core.NewCommands(&core.Command{
		Namespace: "test",
		Resource:  "domain",
		Verb:      "get",
		ArgsType:  reflect.TypeFor[getArgs](),
		ArgSpecs: core.ArgSpecs{{
			Name:       "domain",
			Positional: true,
			AutoCompleteFunc: func(context.Context, string, any) core.AutocompleteSuggestions {
				return core.AutocompleteSuggestions{
					{Value: "example.com"},
					{Value: "a.example.com"},
				}
			},
		}},
	})
	ctx := core.InjectMeta(t.Context(), &core.Meta{
		Commands:  commands,
		CliConfig: &cliConfig.Config{Alias: alias.EmptyConfig()},
	})

	buffer := prompt.NewBuffer()
	buffer.InsertText("test domain get ", false, true)

	assert.Equal(
		t,
		[]prompt.Suggest{{Text: "a.example.com"}, {Text: "example.com"}},
		core.NewShellCompleter(ctx).Complete(*buffer.Document()),
	)
}
