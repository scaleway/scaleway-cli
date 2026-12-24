package billing_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
	billing "github.com/scaleway/scaleway-cli/v2/internal/namespaces/billing/v2beta1"
	billingSDK "github.com/scaleway/scaleway-sdk-go/api/billing/v2beta1"
	"github.com/stretchr/testify/assert"
)

func Test_ChargeList(t *testing.T) {
	t.Run("list all pages", core.Test(&core.TestConfig{
		Commands: billing.GetCommands(),
		Cmd:      "scw billing charge list start-date-after=2026-10-30T00:00:00Z end-date-before=2026-11-01T00:00:00Z page-size=100",
		Check: core.TestCheckCombine(
			core.TestCheckExitCode(0),
			core.TestCheckGolden(),
			// ensures we retrieved at least 2 pages.
			func(t *testing.T, ctx *core.CheckFuncCtx) {
				t.Helper()
				charges := ctx.Result.([]*billingSDK.Charge)
				assert.Greater(t, len(charges), 100)
			},
		),
	}))
}
