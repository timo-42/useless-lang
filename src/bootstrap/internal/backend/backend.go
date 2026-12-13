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

func Emit(target string, program core.Program) ([]byte, error) {
	if err := core.Validate(program); err != nil {
		return nil, err
	}
	// Both command adapters use the same mapping from nominal Exit to status.
	var status byte
	if evaluate(program).constructor == core.Failure {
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
