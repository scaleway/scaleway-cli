//go:build wasm

package core

import "io"

// dispatchPlugin is disabled on wasm, which cannot execute external binaries.
func dispatchPlugin(_ []string, _ io.Reader, _, _ io.Writer) (exitCode int, handled bool) {
	return 0, false
}
