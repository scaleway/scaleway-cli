//go:build !wasm

package core

import (
	"os"
	"syscall"
)

var followStopSignals = []os.Signal{os.Interrupt, syscall.SIGTERM, syscall.SIGHUP}
