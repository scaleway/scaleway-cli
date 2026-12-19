package testshared

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
)

// CreateVariant declares a positive create test of a shared resource.
//
// The variant acquires the optional Aux resources (e.g. shared private
// networks the created resource refers to), then the Resource, and runs
// the create command of the Resource as the test command: in record mode
// the command is served from the capture instead of provisioning a second
// resource (Resource.ServeDuringBody), and in replay mode it is served
// from the create interaction of the cassette. The output is asserted by
// Check exactly like the command of any other test (TestCheckGolden,
// semantic checks), and the resource is destroyed when its last consumer
// completes.
//
// A namespace keeps its create tests as a table of variants, each row
// being one configuration of the resource: adding a create variant means
// adding a row, not wiring BeforeFuncs and AfterFuncs by hand.
type CreateVariant struct {
	Name     string // subtest name, part of the cassette and golden paths
	Commands *core.Commands
	Aux      []*Resource // shared resources acquired before, e.g. private networks
	Resource *Resource   // the resource created and destroyed by the variant
	Check    core.TestCheck
}

// Run executes the variant as a subtest of t.
func (v *CreateVariant) Run(t *testing.T) {
	t.Helper()

	// The create command runs again as the test command: it must be served
	// from the capture, not provision a second resource.
	v.Resource.ServeDuringBody()

	before := make([]core.BeforeFunc, 0, len(v.Aux)+1)
	for _, aux := range v.Aux {
		before = append(before, aux.Before())
	}
	before = append(before, v.Resource.Before())

	t.Run(v.Name, core.Test(&core.TestConfig{
		Commands:   v.Commands,
		BeforeFunc: core.BeforeFuncCombine(before...),
		Cmd:        v.Resource.CreateCmd(),
		Check:      v.Check,
	}))
}
