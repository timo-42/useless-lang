package integration

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"maps"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

type runtimeExpectation struct {
	Reject bool    `json:"reject,omitempty"`
	Exit   *int    `json:"exit"`
	Stdout *string `json:"stdout"`
	Stderr *string `json:"stderr"`
}

type expectation struct {
	Spec        string               `json:"spec"`
	ADRs        []string             `json:"adrs"`
	Compile     *bool                `json:"compile"`
	Core        string               `json:"core"`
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
	runtimeExpectation
}

var adrNumber = regexp.MustCompile(`^[0-9]{4}$`)

func (e expectation) validate(root string) error {
	if e.Compile == nil {
		return fmt.Errorf("missing compile")
	}
	if *e.Compile {
		if e.Core == "" || e.Diagnostics != nil {
			return fmt.Errorf("successful frontend case requires core and no diagnostics")
		}
	} else {
		if len(e.Diagnostics) == 0 || e.Core != "" {
			return fmt.Errorf("expected diagnostics and no core")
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
	if e.Reject {
		if e.Exit != nil || e.Stdout != nil || e.Stderr != nil {
			return e, fmt.Errorf("%s: rejected Core cannot have runtime expectations", path)
		}
		return e, nil
	}
	if e.Exit == nil || *e.Exit < 0 || *e.Exit > 1 {
		return e, fmt.Errorf("%s: expected exit 0 or 1", sidecar(path))
	}
	return e, nil
}

func discover(root string) ([]fixture, error) {
	cases, err := discoverFrontend(root)
	if err != nil {
		return nil, err
	}
	var entries map[string]string
	if err := decodeExpectation(filepath.Join(root, "tests/examples.json"), &entries); err != nil {
		return nil, err
	}
	if len(entries) == 0 {
		return nil, fmt.Errorf("tests/examples.json needs at least one entry")
	}
	for _, entry := range slices.Sorted(maps.Keys(entries)) {
		tree := entries[entry]
		if !fs.ValidPath(entry) || filepath.Ext(entry) != ".ul" || !fs.ValidPath(tree) || filepath.Ext(tree) != ".core" {
			return nil, fmt.Errorf("invalid example mapping %q to %q", entry, tree)
		}
		source := filepath.Join(root, "examples", filepath.FromSlash(entry))
		if _, err := os.Stat(source); err != nil {
			return nil, err
		}
		path := filepath.Join(root, "tests/backend", filepath.FromSlash(tree))
		want, err := backendExpectation(path)
		if err != nil {
			return nil, err
		}
		if want.Reject {
			return nil, fmt.Errorf("%s: example requires valid Core", source)
		}
		compile := true
		cases = append(cases, fixture{source: source, expectation: expectation{Compile: &compile, Core: path}, runtimeExpectation: want})
	}
	return cases, nil
}

func discoverFrontend(root string) ([]fixture, error) {
	paths, err := inputs(filepath.Join(root, "tests", "frontend"), ".ul")
	if err != nil {
		return nil, err
	}
	var cases []fixture
	for _, source := range paths {
		var e fixture
		e.source = source
		if err := decodeExpectation(sidecar(source), &e.expectation); err != nil {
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
			if e.Reject {
				return nil, fmt.Errorf("successful frontend case references rejected Core")
			}
			if err != nil {
				return nil, err
			}
		}
		cases = append(cases, e)
	}
	return cases, nil
}

func TestDiscover(t *testing.T) {
	const valid = `{"compile":false,"diagnostics":[{"code":"missing_entry"}]}`
	for _, tc := range []struct {
		name      string
		files     map[string]string
		wantError string
	}{
		{"shared core", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../backend/a.core"}`, "../backend/a.core": "", "../backend/a.json": `{"exit":0}`}, ""},
		{"missing core", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../backend/a.core"}`}, "a.core"},
		{"wrong directory", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../validation/a.core"}`}, "under tests/backend"},
		{"conflicting outcomes", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"../backend/a.core","exit":0}`}, "unknown field"},
		{"inline exit", map[string]string{"a.ul": "", "a.json": `{"compile":true,"exit":0}`}, "unknown field"},
		{"single", map[string]string{"entry/a.ul": "", "entry/a.json": valid}, ""},
		{"modules", map[string]string{"imports/a.case/main.ul": "", "imports/a.case/main.json": valid, "imports/a.case/lib/foo.ul": ""}, ""},
		{"missing source", map[string]string{"a.json": valid}, "a.ul"},
		{"missing expectation", map[string]string{"a.ul": ""}, "a.json"},
		{"unknown field", map[string]string{"a.ul": "", "a.json": `{"compile":true,"exit":0,"stout":""}`}, "unknown field"},
		{"missing core reference", map[string]string{"a.ul": "", "a.json": `{"compile":true}`}, "requires core"},
		{"missing diagnostic", map[string]string{"a.ul": "", "a.json": `{"compile":false}`}, "expected diagnostics"},
		{"unknown ADR", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"a.core","adrs":["9999"]}`}, "ADR 9999"},
		{"invalid spec", map[string]string{"a.ul": "", "a.json": `{"compile":true,"core":"a.core","spec":"oops"}`}, "invalid spec"},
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
			cases, err := discoverFrontend(root)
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
