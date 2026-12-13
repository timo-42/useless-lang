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

type expectation struct {
	Spec        string               `json:"spec"`
	ADRs        []string             `json:"adrs"`
	Compile     *bool                `json:"compile"`
	Exit        *int                 `json:"exit"`
	Stdout      *string              `json:"stdout"`
	Stderr      *string              `json:"stderr"`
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
	if *e.Compile {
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

// A .case directory is one program. Its other sources are modules.
func discover(root string) ([]fixture, error) {
	var cases []fixture
	add := func(path string) error {
		source := strings.TrimSuffix(path, ".json") + ".ul"
		if _, err := os.Stat(source); err != nil {
			return err
		}
		data, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		var e expectation
		dec := json.NewDecoder(bytes.NewReader(data))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&e); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		if len(bytes.TrimSpace(data[dec.InputOffset():])) != 0 {
			return fmt.Errorf("%s: trailing data", path)
		}
		if err := e.validate(root); err != nil {
			return fmt.Errorf("%s: %w", path, err)
		}
		cases = append(cases, fixture{source, e})
		return nil
	}
	dir := filepath.Join(root, "tests")
	err := filepath.WalkDir(dir, func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if !strings.HasSuffix(d.Name(), ".case") {
				return nil
			}
			if err := add(filepath.Join(path, "main.json")); err != nil {
				return err
			}
			return filepath.SkipDir
		}
		switch filepath.Ext(path) {
		case ".json":
			return add(path)
		case ".ul":
			_, err := os.Stat(strings.TrimSuffix(path, ".ul") + ".json")
			return err
		}
		return nil
	})
	if err == nil && len(cases) == 0 {
		return nil, fmt.Errorf("no fixtures in %s", dir)
	}
	return cases, err
}

func TestDiscover(t *testing.T) {
	const valid = `{"compile":true,"exit":0}`
	for _, tc := range []struct {
		name      string
		files     map[string]string
		wantError string
	}{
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
				path := filepath.Join(root, "tests", name)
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
