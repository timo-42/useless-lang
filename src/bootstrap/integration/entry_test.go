package integration

import (
	"bytes"
	"debug/elf"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
)

func read(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return data
}

func execute(t *testing.T, cmd *exec.Cmd, want int) []byte {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want || stdout.Len() != 0 {
		t.Fatalf("%v: want status %d and empty stdout; got %v, stdout %q, stderr %q", cmd.Args, want, err, &stdout, &stderr)
	}
	return stderr.Bytes()
}

func TestEntry(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	var cases struct {
		Run []struct {
			Source string
			Status int
		}
		Reject []struct{ Source, Code, At string }
	}
	if err := json.Unmarshal(read(t, filepath.Join(root, "tests/conformance/entry.json")), &cases); err != nil {
		t.Fatal(err)
	}
	if len(cases.Run) == 0 || len(cases.Reject) == 0 {
		t.Fatal("empty entry fixtures")
	}
	compiler := filepath.Join(t.TempDir(), "ul")
	build := exec.Command("go", "build", "-o", compiler, "./cmd/ul")
	build.Dir = ".."
	if b, err := build.CombinedOutput(); err != nil {
		t.Fatalf("build: %v: %s", err, b)
	}

	for _, target := range []string{"wasm", "linux-amd64"} {
		for _, c := range cases.Run {
			t.Run(target+"/"+filepath.Base(c.Source), func(t *testing.T) {
				dir := t.TempDir()
				compile := func(name string) string {
					path := filepath.Join(dir, name)
					cmd := exec.Command(compiler, "compiler", "--target", target, filepath.Join(root, c.Source), "-o", path)
					if stderr := execute(t, cmd, 0); len(stderr) != 0 {
						t.Fatalf("compile: %s", stderr)
					}
					return path
				}
				out := compile("first")
				artifact := read(t, out)
				if !bytes.Equal(artifact, read(t, compile("second"))) {
					t.Fatal("different bytes on repeated build")
				}
				var run *exec.Cmd
				if target == "wasm" {
					run = exec.Command("node", filepath.Join(root, "tools/run-wasm.mjs"), out)
				} else {
					file, err := elf.NewFile(bytes.NewReader(artifact))
					if err != nil {
						t.Fatal(err)
					}
					if file.Machine != elf.EM_X86_64 || file.Type != elf.ET_EXEC || file.Class != elf.ELFCLASS64 {
						t.Fatal("expected an AMD64 ELF executable")
					}
					if runtime.GOOS != "linux" || runtime.GOARCH != "amd64" {
						t.Skip("ELF verified; execution requires Linux AMD64")
					}
					run = exec.Command(out)
				}
				if stderr := execute(t, run, c.Status); len(stderr) != 0 {
					t.Fatalf("program stderr: %s", stderr)
				}
			})
		}
		for _, c := range cases.Reject {
			t.Run(target+"/"+filepath.Base(c.Source), func(t *testing.T) {
				path := filepath.Join(root, c.Source)
				out := filepath.Join(t.TempDir(), "invalid")
				cmd := exec.Command(compiler, "compiler", "--target", target, "--diagnostics", "jsonl", path, "-o", out)
				stderr := execute(t, cmd, 1)
				var d struct {
					Code, Severity, Phase, Message, Path string
					Span                                 *struct{ Start, End int }
				}
				if err := json.Unmarshal(stderr, &d); err != nil {
					t.Fatalf("%v: %s", err, stderr)
				}
				if d.Code != c.Code || d.Severity != "error" || d.Message == "" || d.Phase == "" || d.Path != filepath.Base(path) {
					t.Fatalf("diagnostic: %s", stderr)
				}
				if c.At == "" {
					if d.Span != nil {
						t.Fatal("expected file-level location")
					}
				} else {
					start := strings.LastIndex(string(read(t, path)), c.At)
					if start < 0 || d.Span == nil || d.Span.Start != start || d.Span.End != start+len(c.At) {
						t.Fatalf("expected span at %q: %s", c.At, stderr)
					}
				}
				if _, err := os.Stat(out); !os.IsNotExist(err) {
					t.Fatal("invalid source produced output")
				}
			})
		}
	}
}

func TestWasmHostError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.wasm")
	if err := os.WriteFile(path, []byte("invalid module"), 0600); err != nil {
		t.Fatal(err)
	}
	if stderr := execute(t, exec.Command("node", "../../../tools/run-wasm.mjs", path), 2); len(stderr) == 0 {
		t.Fatal("host failure needs a diagnostic")
	}
}
