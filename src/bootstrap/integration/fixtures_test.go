package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

type runtimeExpectation struct {
	Exit   *int    `json:"exit"`
	Stdout *string `json:"stdout"`
	Stderr *string `json:"stderr"`
}

type expectation struct {
	Spec    string   `json:"spec"`
	ADRs    []string `json:"adrs"`
	Compile *bool    `json:"compile"`
	Core    string   `json:"core"`
	runtimeExpectation
	Diagnostics []expectedDiagnostic `json:"diagnostics"`
}

type expectedDiagnostic struct {
	Code string `json:"code"`
	At   string `json:"at"`
	Path string `json:"path"`
}

type fixture struct {
	source string
	expectation
}

var adrNumber = regexp.MustCompile(`^[0-9]{4}$`)

func (e expectation) validate(root string) error {
	if e.Compile == nil {
		return fmt.Errorf("missing compile")
	}
	if e.Core != "" {
		if !*e.Compile || e.Exit != nil || e.Stdout != nil || e.Stderr != nil || e.Diagnostics != nil {
			return fmt.Errorf("core requires successful compilation without inline runtime expectations")
		}
	} else if *e.Compile {
		if e.Exit == nil || *e.Exit < 0 || *e.Exit > 1 || e.Diagnostics != nil {
			return fmt.Errorf("expected exit 0 or 1 and no diagnostics")
		}
	} else {
		if len(e.Diagnostics) == 0 || e.Exit != nil || e.Stdout != nil || e.Stderr != nil {
			return fmt.Errorf("expected diagnostics without runtime expectations")
		}
		for _, d := range e.Diagnostics {
			if d.Code == "" || (d.Path != "" && !fs.ValidPath(d.Path)) {
				return fmt.Errorf("invalid diagnostic: %+v", d)
			}
		}
	}
	for _, id := range e.ADRs {
		if !adrNumber.MatchString(id) || id == "0000" {
			return fmt.Errorf("invalid ADR number %q", id)
		}
		matches, err := fs.Glob(os.DirFS(root), "adrs/"+id+"-*.md")
		if err != nil || len(matches) != 1 {
			return fmt.Errorf("cannot resolve ADR %s", id)
		}
	}
	if e.Spec != "" {
		path, anchor, _ := strings.Cut(e.Spec, "#")
		if !strings.HasPrefix(path, "spec/") || !fs.ValidPath(path) || anchor == "" {
			return fmt.Errorf("invalid spec reference %q", e.Spec)
		}
		data, err := os.ReadFile(filepath.Join(root, path))
		if err != nil {
			return err
		}
		for _, line := range strings.Split(string(data), "\n") {
			if strings.HasPrefix(line, "## ") && strings.ReplaceAll(strings.ToLower(line[3:]), " ", "-") == anchor {
				return nil
			}
		}
		return fmt.Errorf("unknown spec section %q", e.Spec)
	}
	return nil
}

func decodeExpectation(path string, dst any) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	dec := json.NewDecoder(bytes.NewReader(data))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	if len(bytes.TrimSpace(data[dec.InputOffset():])) != 0 {
		return fmt.Errorf("%s: trailing data", path)
	}
	return nil
}

func sidecar(input string) string {
	return strings.TrimSuffix(input, filepath.Ext(input)) + ".json"
}

// A frontend .case directory is one program. Its other sources are modules.
func inputs(dir, ext string) ([]string, error) {
	var paths []string
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if ext != ".ul" || !strings.HasSuffix(d.Name(), ".case") {
				return nil
			}
			path = filepath.Join(path, "main.ul")
		} else if filepath.Ext(path) == ".json" {
			_, err := os.Stat(strings.TrimSuffix(path, ".json") + ext)
			return err
		} else if filepath.Ext(path) != ext {
			return nil
		}
		if _, err := os.Stat(path); err != nil {
			return err
		}
		if _, err := os.Stat(sidecar(path)); err != nil {
			return err
		}
		paths = append(paths, path)
		if d.IsDir() {
			return filepath.SkipDir
		}
		return nil
	})
	if err == nil && len(paths) == 0 {
		return nil, fmt.Errorf("no fixtures in %s", dir)
	}
	return paths, err
}

func backendExpectation(path string) (runtimeExpectation, error) {
	var e runtimeExpectation
	if _, err := os.Stat(path); err != nil {
		return e, err
	}
	if err := decodeExpectation(sidecar(path), &e); err != nil {
		return e, err
	}
	if e.Exit == nil || *e.Exit < 0 || *e.Exit > 1 {
		return e, fmt.Errorf("%s: expected exit 0 or 1", sidecar(path))
	}
	return e, nil
}

func discover(root string) ([]fixture, error) {
	paths, err := inputs(filepath.Join(root, "tests", "frontend"), ".ul")
	if err != nil {
		return nil, err
	}
	var cases []fixture
	for _, source := range paths {
		var e expectation
		if err := decodeExpectation(sidecar(source), &e); err != nil {
			return nil, err
		}
		if err := e.validate(root); err != nil {
			return nil, fmt.Errorf("%s: %w", sidecar(source), err)
		}
		if e.Core != "" {
			e.Core = filepath.Join(filepath.Dir(source), filepath.FromSlash(e.Core))
			rel, err := filepath.Rel(filepath.Join(root, "tests", "backend"), e.Core)
			if err != nil || !filepath.IsLocal(rel) || filepath.Ext(rel) != ".core" {
				return nil, fmt.Errorf("%s: expected .core file under tests/backend", source)
			}
			e.runtimeExpectation, err = backendExpectation(e.Core)
			if err != nil {
				return nil, err
			}
		}
		cases = append(cases, fixture{source, e})
	}
	return cases, nil
}

func TestDiscover(t *testing.T) {
	const valid = `{"compile":true,"exit":0}`
	for _, tc := range []struct {
		name      string
		files     map[string]string
		wantError string
	}{
		{"shared core", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../backend/a.core"}`, "../backend/a.core": "", "../backend/a.json": `{"exit":0}`}, ""},
		{"missing core", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../backend/a.core"}`}, "a.core"},
		{"wrong directory", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../validation/a.core"}`}, "under tests/backend"},
		{"conflicting outcomes", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../backend/a.core","exit":0}`}, "inline runtime"},
		{"single", map[string]string{"entry/a.ul": "", "entry/a.json": valid}, ""},
		{"modules", map[string]string{"imports/a.case/main.ul": "", "imports/a.case/main.json": valid, "imports/a.case/lib/foo.ul": ""}, ""},
		{"missing source", map[string]string{"a.json": valid}, "a.ul"},
		{"missing expectation", map[string]string{"a.ul": ""}, "a.json"},
		{"unknown field", map[string]string{"a.ul": "", "a.json": `{"compile":true,"exit":0,"stout":""}`}, "unknown field"},
		{"missing exit", map[string]string{"a.ul": "", "a.json": `{"compile":true}`}, "expected exit"},
		{"missing diagnostic", map[string]string{"a.ul": "", "a.json": `{"compile":false}`}, "expected diagnostics"},
		{"unknown ADR", map[string]string{"a.ul": "", "a.json": `{"compile":true,"exit":0,"adrs":["9999"]}`}, "ADR 9999"},
		{"invalid spec", map[string]string{"a.ul": "", "a.json": `{"compile":true,"exit":0,"spec":"oops"}`}, "invalid spec"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			for name, content := range tc.files {
				path := filepath.Join(root, "tests", "frontend", name)
				if err := os.MkdirAll(filepath.Dir(path), 0755); err != nil {
					t.Fatal(err)
				}
				if err := os.WriteFile(path, []byte(content), 0600); err != nil {
					t.Fatal(err)
				}
			}
			cases, err := discover(root)
			if tc.wantError != "" {
				if err == nil || !strings.Contains(err.Error(), tc.wantError) {
					t.Fatalf("want error containing %q, got %v", tc.wantError, err)
				}
			} else if err != nil || len(cases) != 1 {
				t.Fatalf("want one fixture, got %d: %v", len(cases), err)
			}
		})
	}
}
