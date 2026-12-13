// Package backend emits standalone artifacts from validated Core.
package backend

import (
	"fmt"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

const (
	Wasm       = "wasm"
	LinuxAMD64 = "linux-amd64"
)

func Emit(target string, main core.Function) ([]byte, error) {
	if err := core.Validate(main); err != nil {
		return nil, err
	}
	// Both command adapters use the same mapping from nominal Exit to status.
	var status byte
	if main.Body.Constructor == core.Failure {
		status = 1
	}
	switch target {
	case Wasm:
		return wasmModule(status), nil
	case LinuxAMD64:
		return linuxExecutable(status)
	default:
		return nil, fmt.Errorf("unknown target %q", target)
	}
}
