//go:build !wasm

package core

import (
	"errors"
	"fmt"
	"io"
	"os/exec"
	"strings"
)

// dispatchPlugin implements external plugins, the same way git runs `git foo`
// from an executable `git-foo` on PATH: `scw foo` looks for `scw-foo` and
// executes it with the remaining arguments passed through unchanged.
func dispatchPlugin(
	args []string,
	stdin io.Reader,
	stdout io.Writer,
	stderr io.Writer,
) (exitCode int, handled bool) {
	if len(args) < 2 || strings.HasPrefix(args[1], "-") {
		return 0, false
	}
	bin, err := exec.LookPath("scw-" + args[1])
	if err != nil {
		return 0, false
	}

	cmd := exec.Command(bin, args[2:]...)
	cmd.Stdin, cmd.Stdout, cmd.Stderr = stdin, stdout, stderr
	if err := cmd.Run(); err != nil {
		if exitErr, ok := errors.AsType[*exec.ExitError](err); ok {
			return exitErr.ExitCode(), true
		}
		_, _ = fmt.Fprintln(stderr, err)

		return 1, true
	}

	return 0, true
}
