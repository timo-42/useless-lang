package integration

import (
	"bytes"
	"debug/elf"
	"encoding/json"
	"flag"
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

func execute(t *testing.T, cmd *exec.Cmd, want int, wantStdout string) []byte {
	t.Helper()
	var stdout, stderr bytes.Buffer
	cmd.Stdout, cmd.Stderr = &stdout, &stderr
	err := cmd.Run()
	if cmd.ProcessState == nil || cmd.ProcessState.ExitCode() != want || stdout.String() != wantStdout {
		t.Fatalf("%v: want status %d and stdout %q; got %v, stdout %q, stderr %q", cmd.Args, want, wantStdout, err, &stdout, &stderr)
	}
	return stderr.Bytes()
}

var compilerPath = flag.String("compiler", "", "path to an existing ul executable")

func TestConformance(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	cases, err := discover(root)
	if err != nil {
		t.Fatal(err)
	}
	compiler := *compilerPath
	if compiler == "" {
		compiler = filepath.Join(t.TempDir(), "ul")
		build := exec.Command("go", "build", "-o", compiler, "./cmd/ul")
		build.Dir = ".."
		if b, err := build.CombinedOutput(); err != nil {
			t.Fatalf("build: %v: %s", err, b)
		}
	}
	for _, target := range []string{"wasm", "linux-amd64"} {
		for _, c := range cases {
			name, err := filepath.Rel(filepath.Join(root, "tests"), c.source)
			if err != nil {
				t.Fatal(err)
			}
			t.Run(target+"/"+filepath.ToSlash(name), func(t *testing.T) {
				if *c.Compile {
					checkProgram(t, root, compiler, target, c)
				} else {
					checkRejection(t, compiler, target, c)
				}
			})
		}
	}
}

func checkProgram(t *testing.T, root, compiler, target string, c fixture) {
	dir := t.TempDir()
	compile := func(name string) string {
		path := filepath.Join(dir, name)
		cmd := exec.Command(compiler, "compiler", "--target", target, c.source, "-o", path)
		if stderr := execute(t, cmd, 0, ""); len(stderr) != 0 {
			t.Fatalf("compile: %s", stderr)
		}
		return path
	}
	out := compile("first")
	artifact := read(t, out)
	if !bytes.Equal(artifact, read(t, compile("second"))) {
		t.Fatal("different bytes on repeated build")
	}
	checkArtifact(t, root, target, out, c.runtimeExpectation)
}

func checkArtifact(t *testing.T, root, target, out string, c runtimeExpectation) {
	var run *exec.Cmd
	if target == "wasm" {
		run = exec.Command("node", filepath.Join(root, "tools/run-wasm.mjs"), out)
	} else {
		file, err := elf.NewFile(bytes.NewReader(read(t, out)))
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

	stdout, stderr := "", ""
	if c.Stdout != nil {
		stdout = *c.Stdout
	}
	if c.Stderr != nil {
		stderr = *c.Stderr
	}
	if got := execute(t, run, *c.Exit, stdout); string(got) != stderr {
		t.Fatalf("program stderr: got %q, want %q", got, stderr)
	}
}

func checkRejection(t *testing.T, compiler, target string, c fixture) {
	out := filepath.Join(t.TempDir(), "invalid")
	cmd := exec.Command(compiler, "compiler", "--target", target, "--diagnostics", "jsonl", c.source, "-o", out)
	stderr := execute(t, cmd, 1, "")
	lines := bytes.Split(bytes.TrimSuffix(stderr, []byte("\n")), []byte("\n"))
	if len(lines) != len(c.Diagnostics) {
		t.Fatalf("want %d diagnostics, got %s", len(c.Diagnostics), stderr)
	}
	for i, want := range c.Diagnostics {
		var d struct {
			Code, Severity, Phase, Message, Path string
			Span                                 *struct{ Start, End int }
		}
		if err := json.Unmarshal(lines[i], &d); err != nil {
			t.Fatalf("%v: %s", err, stderr)
		}
		path := want.Path
		if path == "" {
			path = filepath.Base(c.source)
		}
		if d.Code != want.Code || d.Severity != "error" || d.Message == "" || d.Phase == "" || d.Path != path {
			t.Fatalf("want %s in %s, got %s", want.Code, path, lines[i])
		}
		if want.At == "" {
			if d.Span != nil {
				t.Fatal("expected file-level location")
			}
		} else {
			start := strings.LastIndex(string(read(t, filepath.Join(filepath.Dir(c.source), path))), want.At)
			if start < 0 || d.Span == nil || d.Span.Start != start || d.Span.End != start+len(want.At) {
				t.Fatalf("expected span at %q: %s", want.At, lines[i])
			}
		}
	}
	if _, err := os.Stat(out); !os.IsNotExist(err) {
		t.Fatal("invalid source produced output")
	}
}

func TestWasmHostError(t *testing.T) {
	path := filepath.Join(t.TempDir(), "bad.wasm")
	if err := os.WriteFile(path, []byte("invalid module"), 0600); err != nil {
		t.Fatal(err)
	}
	if stderr := execute(t, exec.Command("node", "../../../tools/run-wasm.mjs", path), 2, ""); len(stderr) == 0 {
		t.Fatal("host failure needs a diagnostic")
	}
}

// Keep the introductory example covered by the success fixture.
func TestFirstExample(t *testing.T) {
	if !bytes.Equal(read(t, "../../../examples/first.ul"), read(t, "../../../tests/frontend/success.ul")) {
		t.Fatal("examples/first.ul differs from tests/frontend/success.ul")
	}
}
