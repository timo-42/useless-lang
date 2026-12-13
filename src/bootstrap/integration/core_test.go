package integration

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/backend"
	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
	"github.com/timo-42/useless-lang/src/bootstrap/internal/frontend"
)

// Decode only the bootstrap subset. A malformed fixture must never count
// as a successful rejection by the validator.
func decodeCore(data []byte) (core.Function, error) {
	var p []any
	var f core.Function
	if err := json.Unmarshal(data, &p); err != nil {
		return f, err
	}
	if len(p) != 4 || p[0] != "Program" {
		return f, fmt.Errorf("expected Program with entry, types and functions")
	}
	types, _ := p[2].([]any)
	funcs, _ := p[3].([]any)
	if types == nil || len(types) != 0 || len(funcs) != 1 {
		return f, fmt.Errorf("expected no user types and one function")
	}
	fn, _ := funcs[0].([]any)
	if len(fn) != 5 || fn[0] != "Function" {
		return f, fmt.Errorf("expected Function with name, parameters, result and body")
	}
	f.Name, _ = fn[1].(string)
	params, _ := fn[2].([]any)
	if f.Name == "" || p[1] != f.Name || params == nil {
		return f, fmt.Errorf("expected matching entry identity and parameter list")
	}
	for _, param := range params {
		a, _ := param.([]any)
		if len(a) != 3 || a[0] != "Parameter" || a[2] != "Exit" {
			return f, fmt.Errorf("expected Exit parameter")
		}
		if name, _ := a[1].(string); name == "" {
			return f, fmt.Errorf("missing parameter identity")
		}
		f.Parameters = append(f.Parameters, core.Exit)
	}
	// Zero is outside both sets of resolved identities.
	switch fn[3] {
	case "Exit":
		f.Result = core.Exit
	case "unknown":
		f.Result = 0
	default:
		return f, fmt.Errorf("unexpected result label %v", fn[3])
	}
	body, _ := fn[4].([]any)
	if len(body) != 3 || body[0] != "Construct" {
		return f, fmt.Errorf("expected Construct with constructor and fields")
	}
	if fields, ok := body[2].([]any); !ok || len(fields) != 0 {
		return f, fmt.Errorf("expected empty field list")
	}
	switch body[1] {
	case "Exit::Success":
		f.Body.Constructor = core.Success
	case "Exit::Failure":
		f.Body.Constructor = core.Failure
	case "unknown":
		f.Body.Constructor = 0
	default:
		return f, fmt.Errorf("unexpected constructor label %v", body[1])
	}
	return f, nil
}

func readCore(t *testing.T, path string) core.Function {
	t.Helper()
	f, err := decodeCore(read(t, path))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return f
}

func TestCoreShape(t *testing.T) {
	for _, bad := range []string{
		`["Program","main",[],[]]`,
		`["Program","main",[],[["Function","main",[],"Exit",["Construct","Exit::Success"]]]]`,
		`["Program","main",[],[["Function","main",[],"Exit",["Construct","Exit::Typo",[]]]]]`,
		`["Program","main",[],[["Function","other",[],"Exit",["Construct","Exit::Success",[]]]]]`,
	} {
		if _, err := decodeCore([]byte(bad)); err == nil {
			t.Errorf("accepted malformed fixture %s", bad)
		}
	}
}

const repoRoot = "../../.."

func TestFrontend(t *testing.T) {
	cases, err := discover(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	for _, c := range cases {
		t.Run(filepath.Base(c.source), func(t *testing.T) {
			got, d := frontend.LowerModules(filepath.Base(c.source), string(read(t, c.source)), os.DirFS(filepath.Dir(c.source)))
			if !*c.Compile {
				if d == nil || d.Code != c.Diagnostics[0].Code {
					t.Fatalf("expected %s, got %+v", c.Diagnostics[0].Code, d)
				}
				return
			}
			if d != nil {
				t.Fatal(d)
			}
			if c.Core != "" {
				want := readCore(t, c.Core)
				if !reflect.DeepEqual(got, want) {
					t.Fatalf("lowered %+v, want %+v from %s", got, want, c.Core)
				}
			}
		})
	}
}

func TestBackend(t *testing.T) {
	paths, err := inputs(filepath.Join(repoRoot, "tests/backend"), ".core")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			f := readCore(t, path)
			want, err := backendExpectation(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, target := range []string{backend.Wasm, backend.LinuxAMD64} {
				t.Run(target, func(t *testing.T) {
					data, err := backend.Emit(target, f)
					if err != nil {
						t.Fatal(err)
					}
					out := filepath.Join(t.TempDir(), "program")
					if err := os.WriteFile(out, data, 0755); err != nil {
						t.Fatal(err)
					}
					checkArtifact(t, repoRoot, target, out, want)
				})
			}
		})
	}
}

func TestValidation(t *testing.T) {
	paths, err := inputs(filepath.Join(repoRoot, "tests/validation"), ".core")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			var want struct {
				Valid *bool `json:"valid"`
			}
			if err := decodeExpectation(sidecar(path), &want); err != nil {
				t.Fatal(err)
			}
			if want.Valid == nil {
				t.Fatal("missing valid")
			}
			f := readCore(t, path)
			if err := core.Validate(f); (err == nil) != *want.Valid {
				t.Fatalf("expected valid=%t, got %v", *want.Valid, err)
			}
		})
	}
}
