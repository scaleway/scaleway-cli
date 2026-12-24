//go:build wasm

package core

// dispatchPlugin is disabled on wasm, which cannot execute external binaries.
func dispatchPlugin(_ []string) (exitCode int, handled bool) {
	return 0, false
}
