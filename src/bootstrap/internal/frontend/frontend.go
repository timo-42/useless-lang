// Package frontend lowers a single entry file to typed Core.
package frontend

import "github.com/timo-42/useless-lang/src/bootstrap/internal/core"

func Lower(path, src string) (core.Function, *Diagnostic) {
	tokens, d := lex(src)
	var main core.Function
	if d == nil {
		var f function
		if len(tokens) > 1 {
			f, d = parse(tokens)
		}
		if d == nil {
			main, d = resolve(f)
		}
	}
	if d != nil {
		d.Path = path
	}
	return main, d
}

func resolve(f function) (core.Function, *Diagnostic) {
	var main core.Function
	if f.name.text != "main" {
		return main, &Diagnostic{Code: "missing_entry", Phase: "check", Severity: "error", Message: "entry file must define main", Details: map[string]string{"expected": "main"}}
	}
	if f.params != 0 || f.result.text != "Exit" {
		return main, f.name.problem("check", "invalid_entry", "expected function main() -> Exit")
	}
	if f.owner.text != "Exit" {
		return main, f.owner.problem("check", "unknown_type", "expected the built-in type Exit")
	}
	var ctor core.Constructor
	switch f.constructor.text {
	case "Success":
		ctor = core.Success
	case "Failure":
		ctor = core.Failure
	default:
		return main, f.constructor.problem("check", "unknown_constructor", "Exit has no constructor named "+f.constructor.text)
	}
	return core.Function{Name: f.name.text, Result: core.Exit, Body: core.Construct{Constructor: ctor}}, nil
}
