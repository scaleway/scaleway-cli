package core_test

import (
	"testing"

	"github.com/scaleway/scaleway-cli/v2/core"
)

func TestExtractLoggerWithoutMeta(t *testing.T) {
	l := core.ExtractLogger(t.Context())

	l.Debug("debug")
	l.Debugf("%s", "debug")
	l.Info("info")
	l.Infof("%s", "info")
	l.Warning("warning")
	l.Warningf("%s", "warning")
	l.Error("error")
	l.Errorf("%s", "error")
}
