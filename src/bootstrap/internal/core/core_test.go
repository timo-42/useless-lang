package core

import (
	"bufio"
	"bytes"
	"encoding/json"
	"io"
	"os"
	"testing"
)

type entryCase struct {
	Case       string   `json:"case"`
	Name       string   `json:"name"`
	Parameters []string `json:"parameters"`
	Result     string   `json:"result"`
	Construct  string   `json:"construct"`
	Valid      *bool    `json:"valid"`
}

func TestEntryValidation(t *testing.T) {
	file, err := os.Open("../../../../tests/ir/entry.jsonl")
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()

	seen := make(map[string]bool)
	lines := bufio.NewScanner(file)
	for line := 1; lines.Scan(); line++ {
		var c entryCase
		dec := json.NewDecoder(bytes.NewReader(lines.Bytes()))
		dec.DisallowUnknownFields()
		if err := dec.Decode(&c); err != nil {
			t.Fatalf("line %d: %v", line, err)
		}
		if dec.Decode(new(any)) != io.EOF {
			t.Fatalf("line %d: trailing data", line)
		}
		if c.Case == "" || seen[c.Case] || c.Name == "" || c.Parameters == nil || c.Valid == nil {
			t.Fatalf("line %d: missing field or repeated case", line)
		}
		seen[c.Case] = true
		t.Run(c.Case, func(t *testing.T) {
			f := c.function(t)
			if err := Validate(f); (err == nil) != *c.Valid {
				t.Errorf("expected valid=%t, Validate returned %v", *c.Valid, err)
			}
		})
	}
	if err := lines.Err(); err != nil {
		t.Fatal(err)
	}
	if len(seen) == 0 {
		t.Fatal("empty entry fixture suite")
	}
}

// Only the explicit "unknown" sentinel denotes a dangling Core reference.
// A typo in the fixture must fail the test even for a negative case.
func (c entryCase) function(t *testing.T) Function {
	t.Helper()
	types := map[string]Type{"Exit": Exit, "unknown": 0}
	constructors := map[string]Constructor{"Exit::Success": Success, "Exit::Failure": Failure, "unknown": 0}
	result, ok := types[c.Result]
	if !ok {
		t.Fatalf("invalid result label %q", c.Result)
	}
	ctor, ok := constructors[c.Construct]
	if !ok {
		t.Fatalf("invalid constructor label %q", c.Construct)
	}
	f := Function{Name: c.Name, Result: result, Body: Construct{Constructor: ctor}}
	for _, param := range c.Parameters {
		typ, ok := types[param]
		if !ok {
			t.Fatalf("invalid parameter label %q", param)
		}
		f.Parameters = append(f.Parameters, typ)
	}
	return f
}
