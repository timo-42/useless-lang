package integration

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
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
		status := 1
		if want {
			status = 0
		}
		t.Run(expr, func(t *testing.T) { checkBoolProgram(t, source, status) })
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

func TestBoolVariablesExample(t *testing.T) {
	source := string(read(t, filepath.Join(repoRoot, "examples", "variables.ul")))
	t.Run("unmuted", func(t *testing.T) {
		checkBoolProgram(t, source, 0)
	})
	t.Run("muted", func(t *testing.T) {
		muted := strings.Replace(source, "let muted = Bool::False()", "let muted = Bool::True()", 1)
		checkBoolProgram(t, muted, 1)
	})
}

func checkBoolProgram(t *testing.T, source string, status int) {
	t.Helper()
	p, d := frontend.Lower("main.ul", source)
	if d != nil {
		t.Fatalf("%+v", d)
	}
	for _, target := range []string{backend.Wasm, backend.LinuxAMD64} {
		t.Run(target, func(t *testing.T) {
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
