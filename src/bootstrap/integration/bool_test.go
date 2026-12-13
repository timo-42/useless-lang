package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"testing"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/backend"
	"github.com/timo-42/useless-lang/src/bootstrap/internal/frontend"
)

func TestBool(t *testing.T) {
	check := func(expr string, want bool) {
		t.Helper()
		source := fmt.Sprintf(`import std::bool::{Bool, not, equal, not_equal, xor}
function main() -> Exit {
    return match %s {
        case Bool::True() { Exit::Success() }
        case Bool::False() { Exit::Failure() }
    }
}`, expr)
		p, d := frontend.Lower("main.ul", source)
		if d != nil {
			t.Fatalf("%s: %+v", expr, d)
		}
		status := 1
		if want {
			status = 0
		}
		for _, target := range []string{backend.Wasm, backend.LinuxAMD64} {
			t.Run(target+"/"+expr, func(t *testing.T) {
				data, err := backend.Emit(target, p)
				if err != nil {
					t.Fatal(err)
				}
				out := filepath.Join(t.TempDir(), "program")
				if err := os.WriteFile(out, data, 0755); err != nil {
					t.Fatal(err)
				}
				checkArtifact(t, repoRoot, target, out, runtimeExpectation{Exit: &status})
			})
		}
	}
	values := []string{"Bool::False()", "Bool::True()"}
	for i, left := range values {
		check("not("+left+")", i == 0)
		for j, right := range values {
			args := "(" + left + ", " + right + ")"
			check("equal"+args, i == j)
			check("not_equal"+args, i != j)
			check("xor"+args, i != j)
		}
	}
}
