package core_test

import (
	"context"
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/spf13/cobra"
	"github.com/stretchr/testify/assert"
)

func TestIsShellCommand(t *testing.T) {
	tests := []struct {
		args []string
		want bool
	}{
		{args: []string{"scw", "shell"}, want: true},
		{args: []string{"scw", "-p", "my_profile", "shell"}, want: true},
		{args: []string{"scw", "-p", "my_profile", "shell", "--help"}, want: true},
		{args: []string{"scw", "shell", "-p", "my_profile"}, want: true},
		{args: []string{"scw", "-D", "shell"}, want: true},
		{args: []string{"scw", "-p", "shell"}, want: false},
		{args: []string{"scw", "-P", "my_profile", "shell"}, want: false},
		{args: []string{"scw", "instance", "shell"}, want: false},
		{args: []string{"scw", "instance", "-p", "x", "shell"}, want: false},
		{args: []string{"scw", "--help"}, want: false},
	}

	for _, tt := range tests {
		assert.Equal(t, tt.want, core.IsShellCommand(tt.args), "args: %v", tt.args)
	}
}

func TestRunShell_HelpWithProfileFlag(t *testing.T) {
	for _, tt := range []struct {
		name string
		args []string
	}{
		{name: "no flag", args: []string{"scw", "shell", "--help"}},
		{name: "profile flag before shell", args: []string{"scw", "-p", "my_profile", "shell", "--help"}},
	} {
		t.Run(tt.name, func(t *testing.T) {
			rootCmd := &cobra.Command{Use: "scw"}
			helpCalled := false
			shellCmd := &cobra.Command{Use: "shell"}
			shellCmd.SetHelpFunc(func(_ *cobra.Command, _ []string) { helpCalled = true })
			rootCmd.AddCommand(shellCmd)

			core.RunShell(context.Background(), nil, nil, rootCmd, tt.args)

			assert.True(t, helpCalled)
		})
	}
}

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
