package integration

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/backend"
	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
	"github.com/timo-42/useless-lang/src/bootstrap/internal/frontend"
)

// Each Core record maps to a tagged array in declaration order. Check
// shape here and leave all identity and type checks to the validator.
func decodeCore(data []byte) (core.Program, error) {
	var raw any
	var program core.Program
	if err := json.Unmarshal(data, &raw); err != nil {
		return program, err
	}
	err := decodeSlot(raw, reflect.ValueOf(&program).Elem())
	return program, err
}

func decodeSlot(raw any, dst reflect.Value) error {
	items, array := raw.([]any)
	switch dst.Kind() {
	case reflect.String:
		name, ok := raw.(string)
		if !ok || name == "" {
			return fmt.Errorf("expected nonempty identity, got %v", raw)
		}
		dst.SetString(name)
	case reflect.Slice:
		if !array {
			return fmt.Errorf("expected list of %s", dst.Type().Elem())
		}
		for _, item := range items {
			element := reflect.New(dst.Type().Elem()).Elem()
			if err := decodeSlot(item, element); err != nil {
				return err
			}
			dst.Set(reflect.Append(dst, element))
		}
	case reflect.Interface:
		if len(items) == 0 {
			return fmt.Errorf("expected expression")
		}
		for _, form := range []core.Expr{core.Int{}, core.Prim{}, core.Variable{}, core.Call{}, core.Let{}, core.Construct{}, core.Match{}} {
			kind := reflect.TypeOf(form)
			if items[0] == kind.Name() {
				expr := reflect.New(kind).Elem()
				if err := decodeSlot(raw, expr); err != nil {
					return err
				}
				dst.Set(expr)
				return nil
			}
		}
		return fmt.Errorf("unknown expression tag %v", items[0])
	case reflect.Struct:
		if len(items) != dst.NumField()+1 || items[0] != dst.Type().Name() {
			return fmt.Errorf("expected %s with %d operands", dst.Type().Name(), dst.NumField())
		}
		for i, arg := range items[1:] {
			if err := decodeSlot(arg, dst.Field(i)); err != nil {
				return fmt.Errorf("%s.%s: %w", dst.Type().Name(), dst.Type().Field(i).Name, err)
			}
		}
	default:
		return fmt.Errorf("unsupported Core slot %s", dst.Type())
	}
	return nil
}

func readCore(t *testing.T, path string) core.Program {
	t.Helper()
	f, err := decodeCore(read(t, path))
	if err != nil {
		t.Fatalf("%s: %v", path, err)
	}
	return f
}

func TestCoreShape(t *testing.T) {
	for _, bad := range []string{
		`["Program","main",[],null]`,
		`["Program","main",[],[["Function","main",[],"Exit",["Construct","Exit::Success"]]]]`,
		`["Program","main",[],[["Function","main",[],"Exit",["Construct","",[]]]]]`,
		`["Program","main",[],[["Function",42,[],"Exit",["Construct","Exit::Success",[]]]]]`,
	} {
		if _, err := decodeCore([]byte(bad)); err == nil {
			t.Errorf("accepted malformed fixture %s", bad)
		}
	}
}

const repoRoot = "../../.."

// Track files the frontend actually reads, including transitive imports.
// An unused helper must not silently escape example coverage.
type trackedSources struct {
	dir  string
	read map[string]bool
}

func (s trackedSources) Open(name string) (fs.File, error) {
	f, err := os.DirFS(s.dir).Open(name)
	if err == nil {
		s.read[filepath.Join(s.dir, filepath.FromSlash(name))] = true
	}
	return f, err
}

func TestFrontend(t *testing.T) {
	cases, err := discover(repoRoot)
	if err != nil {
		t.Fatal(err)
	}
	covered := make(map[string]bool)
	for _, c := range cases {
		name, err := filepath.Rel(repoRoot, c.source)
		if err != nil {
			t.Fatal(err)
		}
		t.Run(filepath.ToSlash(name), func(t *testing.T) {
			covered[c.source] = true
			got, d := frontend.LowerModules(filepath.Base(c.source), string(read(t, c.source)), trackedSources{filepath.Dir(c.source), covered})
			if !*c.Compile {
				if d == nil || d.Code != c.Diagnostics[0].Code {
					t.Fatalf("expected %s, got %+v", c.Diagnostics[0].Code, d)
				}
				return
			}
			if d != nil {
				t.Fatal(d)
			}
			if err := core.Validate(got); err != nil {
				t.Fatal(err)
			}
			want := readCore(t, c.Core)
			if !reflect.DeepEqual(got, want) {
				t.Fatalf("lowered %+v, want %+v from %s", got, want, c.Core)
			}
		})
	}
	t.Run("example_coverage", func(t *testing.T) {
		err := filepath.WalkDir(filepath.Join(repoRoot, "tests", "frontend", "examples"), func(path string, d fs.DirEntry, err error) error {
			if err != nil {
				return err
			}
			if !d.IsDir() && filepath.Ext(path) == ".ul" && !covered[path] {
				t.Errorf("%s: import this helper from a tested example", path)
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	})
}

func TestBackend(t *testing.T) {
	paths, err := inputs(filepath.Join(repoRoot, "tests/backend"), ".core")
	if err != nil {
		t.Fatal(err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			program := readCore(t, path)
			want, err := backendExpectation(path)
			if err != nil {
				t.Fatal(err)
			}
			for _, target := range []string{backend.Wasm, backend.LinuxAMD64} {
				t.Run(target, func(t *testing.T) {
					data, err := backend.Emit(target, program)
					if want.Reject {
						if err == nil || data != nil {
							t.Fatal("expected invalid Core to fail before emission")
						}
						return
					}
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

func TestFormat(t *testing.T) {
	paths, err := filepath.Glob(filepath.Join(repoRoot, "tests/format/*.ul"))
	if err != nil || len(paths) == 0 {
		t.Fatalf("format fixtures: %v", err)
	}
	for _, path := range paths {
		t.Run(filepath.Base(path), func(t *testing.T) {
			src := string(read(t, path))
			want := string(read(t, path[:len(path)-len(".ul")]+".expected"))
			for _, input := range []string{src, want} {
				got, d := frontend.Format(filepath.Base(path), input)
				if d != nil || got != want {
					t.Fatalf("format: %+v\n%s\nwant:\n%s", d, got, want)
				}
			}
		})
	}
}
