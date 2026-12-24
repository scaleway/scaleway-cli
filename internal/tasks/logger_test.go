package tasks_test

import (
	"testing"

	buildkit "github.com/moby/buildkit/client"
	"github.com/scaleway/scaleway-cli/v2/internal/tasks"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLoggerWriteAfterClose(t *testing.T) {
	logger, err := tasks.NewTasksLogger(t.Context(), tasks.PrinterModeQuiet)
	require.NoError(t, err)
	require.NoError(t, logger.CloseAndWait())

	assert.NotPanics(t, func() {
		logger.Write(&buildkit.SolveStatus{})
	})
}
