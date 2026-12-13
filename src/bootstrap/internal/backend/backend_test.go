package backend

import (
	"testing"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

func TestRejectMalformedCore(t *testing.T) {
	for _, bad := range []core.Function{
		{Name: "main", Result: core.Exit, Body: core.Construct{Constructor: "unknown"}},
		{Name: "other", Result: core.Exit, Body: core.Construct{Constructor: core.Success}},
		{Name: "main", Result: "unknown", Body: core.Construct{Constructor: core.Failure}},
		{Name: "main", Parameters: []core.Parameter{{Name: "value", Type: core.Exit}}, Result: core.Exit, Body: core.Construct{Constructor: core.Success}},
	} {
		for _, target := range []string{Wasm, LinuxAMD64} {
			if data, err := Emit(target, core.Program{Entry: "main", Functions: []core.Function{bad}}); err == nil || data != nil {
				t.Errorf("%s emitted invalid Core: %+v", target, bad)
			}
		}
	}
}
