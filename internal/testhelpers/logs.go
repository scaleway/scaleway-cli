package testhelpers

import (
	"bytes"
	"context"
	"strings"
	"testing"
	"time"

	"github.com/scaleway/scaleway-cli/v2/core"
	"github.com/stretchr/testify/require"
)

// LimitStream stops the real stream after count successful emissions, regardless
// of how many lines the printer writes for headers or multiline messages.
func LimitStream(cmd *core.Command, count int) {
	stream := cmd.StreamFunc
	cmd.StreamFunc = func(ctx context.Context, args any, emit func(any) error) error {
		ctx, cancel := context.WithTimeout(ctx, 2*time.Minute)
		defer cancel()

		received := 0

		return stream(ctx, args, func(entry any) error {
			if err := emit(entry); err != nil {
				return err
			}
			received++
			if received == count {
				cancel()
			}

			return ctx.Err()
		})
	}
}

// CheckLogTable counts timestamped rows, ignoring indented message continuations.
func CheckLogTable(count int) core.TestCheck {
	return func(t *testing.T, ctx *core.CheckFuncCtx) {
		t.Helper()
		header, body, _ := strings.Cut(string(ctx.Stdout), "\n")
		require.Equal(
			t,
			"TIMESTAMP RESOURCE INSTANCE MESSAGE",
			strings.Join(strings.Fields(header), " "),
		)

		rows := 0
		for line := range strings.SplitSeq(body, "\n") {
			timestamp, _, _ := strings.Cut(line, " ")
			if timestamp == "" {
				continue
			}
			_, err := time.Parse(time.RFC3339, timestamp)
			require.NoError(t, err)
			rows++
		}
		require.Equal(t, count, rows)
	}
}

// CheckNoLogSecret checks all three outputs without printing the key on failure.
func CheckNoLogSecret(t *testing.T, ctx *core.CheckFuncCtx) {
	t.Helper()
	key, ok := ctx.Client.GetSecretKey()
	require.True(t, ok && key != "")

	if bytes.Contains(ctx.Stdout, []byte(key)) {
		t.Fatal("IAM secret key exposed in stdout")
	}
	if bytes.Contains(ctx.Stderr, []byte(key)) {
		t.Fatal("IAM secret key exposed in stderr")
	}
	if strings.Contains(ctx.LogBuffer, key) {
		t.Fatal("IAM secret key exposed in debug logs")
	}
}
