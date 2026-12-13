package main

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/backend"
	"github.com/timo-42/useless-lang/src/bootstrap/internal/frontend"
)

const usage = "usage: ul compiler --target wasm|linux-amd64 [--diagnostics text|jsonl] INPUT -o OUTPUT\n       ul expand INPUT\n       ul format INPUT"

func main() { os.Exit(run(os.Args[1:], os.Stderr)) }

type options struct {
	input, output, target, diagnostics string
	expand, format                     bool
}

// Accept flags on either side of the source file.
func parseArgs(args []string) (options, bool) {
	var o options
	if len(args) == 2 && (args[0] == "expand" || args[0] == "format") && args[1] != "" && !strings.HasPrefix(args[1], "-") {
		return options{input: args[1], expand: args[0] == "expand", format: args[0] == "format"}, true
	}
	if len(args) == 0 || args[0] != "compiler" {
		return o, false
	}
	args = args[1:]
	for len(args) > 0 {
		arg := args[0]
		args = args[1:]
		if !strings.HasPrefix(arg, "-") {
			if o.input != "" {
				return o, false
			}
			o.input = arg
			continue
		}
		key, value, ok := strings.Cut(arg, "=")
		if !ok {
			if len(args) == 0 {
				return o, false
			}
			value, args = args[0], args[1:]
		}
		if value == "" {
			return o, false
		}
		switch key {
		case "--target":
			o.target = value
		case "-o":
			o.output = value
		case "--diagnostics":
			o.diagnostics = value
		default:
			return o, false
		}
	}
	return o, o.input != "" && o.output != "" && (o.target == backend.Wasm || o.target == backend.LinuxAMD64) &&
		(o.diagnostics == "" || o.diagnostics == "text" || o.diagnostics == "jsonl")
}

func run(args []string, stderr io.Writer) int {
	o, ok := parseArgs(args)
	if !ok {
		fmt.Fprintln(stderr, usage)
		return 2
	}
	source, err := os.ReadFile(o.input)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	if o.format {
		text, d := frontend.Format(filepath.Base(o.input), string(source))
		if d != nil {
			return report(o, stderr, d)
		}
		if _, err := io.WriteString(os.Stdout, text); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	program, d := frontend.LowerModules(filepath.Base(o.input), string(source), os.DirFS(filepath.Dir(o.input)))
	if d != nil {
		return report(o, stderr, d)
	}
	if o.expand {
		if err := printExpansion(os.Stdout, program); err != nil {
			fmt.Fprintln(stderr, err)
			return 2
		}
		return 0
	}
	artifact, err := backend.Emit(o.target, program)
	if err != nil {
		fmt.Fprintln(stderr, "internal compiler error:", err)
		return 2
	}
	if err := writeOutput(o, artifact); err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}
	return 0
}

// Install only complete artifacts. A failed build leaves the old output intact.
func writeOutput(o options, data []byte) error {
	input, err := os.Stat(o.input)
	if err != nil {
		return err
	}
	if out, err := os.Stat(o.output); err == nil && os.SameFile(input, out) {
		return fmt.Errorf("output would overwrite the input file")
	}
	f, err := os.CreateTemp(filepath.Dir(o.output), ".ul-*")
	if err != nil {
		return err
	}
	defer os.Remove(f.Name())
	mode := os.FileMode(0644)
	if o.target == backend.LinuxAMD64 {
		mode = 0755
	}
	if _, err = f.Write(data); err == nil {
		err = f.Chmod(mode)
	}
	closeErr := f.Close()
	if err != nil {
		return err
	}
	if closeErr != nil {
		return closeErr
	}
	return os.Rename(f.Name(), o.output)
}

func report(o options, stderr io.Writer, d *frontend.Diagnostic) int {
	if o.diagnostics == "jsonl" {
		json.NewEncoder(stderr).Encode(d)
	} else {
		location := d.Path
		if d.Span != nil {
			location += fmt.Sprintf(":%d:%d", d.Span.Start, d.Span.End)
		}
		fmt.Fprintf(stderr, "%s: %s [%s]: %s\n", location, d.Severity, d.Code, d.Message)
	}
	return 1
}
