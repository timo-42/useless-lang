package main

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestCompilerErrors(t *testing.T) {
	dir := t.TempDir()
	input := filepath.Join(dir, "main.ul")
	out := filepath.Join(dir, "out")
	valid := "function main() -> Exit { return Exit::Success() }"
	write := func(path, text string) {
		t.Helper()
		if err := os.WriteFile(path, []byte(text), 0600); err != nil {
			t.Fatal(err)
		}
	}
	write(input, valid)
	write(out, "previous")
	for _, c := range []struct {
		args    []string
		status  int
		message string
	}{
		{[]string{"compiler", "--target", "other", input, "-o", out}, 2, "usage:"},
		{[]string{"compiler", "--target", "wasm", input, "-o", input}, 2, "overwrite"},
		{[]string{"compiler", "--target", "wasm", input}, 2, "usage:"},
	} {
		var stderr bytes.Buffer
		if got := run(c.args, &stderr); got != c.status || !strings.Contains(stderr.String(), c.message) {
			t.Errorf("%v: %d %s", c.args, got, &stderr)
		}
	}
	if data, err := os.ReadFile(input); err != nil || string(data) != valid {
		t.Fatalf("input changed: %q, %v", data, err)
	}
	write(input, "function main() -> Exit { Exit::Success() }")
	var stderr bytes.Buffer
	if got := run([]string{"compiler", "--target=wasm", input, "-o", out}, &stderr); got != 1 || !strings.Contains(stderr.String(), "insert return") {
		t.Fatalf("got %d %s", got, &stderr)
	}
	if data, err := os.ReadFile(out); err != nil || string(data) != "previous" {
		t.Fatalf("previous output changed: %q, %v", data, err)
	}
}
