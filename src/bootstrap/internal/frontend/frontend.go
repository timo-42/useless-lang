// Package frontend checks source modules and lowers the entry to typed Core.
package frontend

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

type module struct {
	name, file string
	scope      map[string]*symbol
	exports    map[string]*symbol
	locals     []*symbol
}

type symbol struct {
	declaration
	module       *module
	signature    []*symbol
	result       *symbol
	constructors map[string][]*symbol
	dependencies []reference
}

type reference struct {
	name   token
	target *symbol
}

var exit = &symbol{
	declaration:  declaration{name: token{text: "Exit"}, public: true},
	constructors: map[string][]*symbol{"Success": nil, "Failure": nil},
}

func Lower(file, source string) (core.Function, *Diagnostic) {
	return LowerModules(file, source, nil)
}

// LowerModules resolves imports relative to root. The caller supplies the
// entry bytes separately so single-file clients can use the same frontend.
func LowerModules(file, source string, root fs.FS) (core.Function, *Diagnostic) {
	l := loader{root: root, modules: make(map[string]*module)}
	name := strings.ReplaceAll(strings.TrimSuffix(file, ".ul"), "/", "::")
	for _, component := range strings.Split(name, "::") {
		if !identifier(component) {
			return core.Function{}, fileProblem(file, "invalid_module_path", "invalid module path "+name)
		}
	}
	entry, d := l.load(name, file, source)
	if d != nil {
		return core.Function{}, d
	}
	main := entry.scope["main"]
	if main == nil || main.module != entry || main.function == nil {
		d := fileProblem(file, "missing_entry", "entry file must define main")
		d.Details["expected"] = "main"
		return core.Function{}, d
	}
	if len(main.function.params) != 0 || main.function.result.text != "Exit" {
		return core.Function{}, entry.problem(main.name, "invalid_entry", "expected function main() -> Exit")
	}
	c := checker{resolved: make(map[*expression]*symbol)}
	if d := c.check(l.order); d != nil {
		return core.Function{}, d
	}

	// Checked programs are pure and acyclic. Specialize the closed entry
	// at compile time so both backends can keep the existing Exit-only Core.
	result := c.evaluate(main.function.body, make(map[string]value))
	constructor := core.Success
	if result.constructor == "Failure" {
		constructor = core.Failure
	}
	return core.Function{Name: "main", Result: core.Exit, Body: core.Construct{Constructor: constructor}}, nil
}

type loader struct {
	root    fs.FS
	modules map[string]*module
	active  []string
	order   []*module
}

func fileProblem(file, code, message string) *Diagnostic {
	return &Diagnostic{Code: code, Phase: "check", Severity: "error", Path: file, Message: message, Details: map[string]string{}}
}

func (m *module) problem(t token, code, message string) *Diagnostic {
	d := t.problem("check", code, message)
	d.Path = m.file
	return d
}

func (l *loader) load(name, file, source string) (*module, *Diagnostic) {
	m := &module{name: name, file: file, scope: map[string]*symbol{"Exit": exit}, exports: make(map[string]*symbol)}
	tokens, d := lex(source)
	var parsed syntax
	if d == nil {
		parsed, d = parse(tokens)
	}
	if d != nil {
		d.Path = file
		return nil, d
	}
	l.active = append(l.active, name)
	defer func() { l.active = l.active[:len(l.active)-1] }()
	for _, decl := range parsed.declarations {
		if m.scope[decl.name.text] != nil {
			return nil, m.problem(decl.name, "duplicate_name", "name already declared: "+decl.name.text)
		}
		s := &symbol{declaration: decl, module: m}
		m.scope[decl.name.text] = s
		m.locals = append(m.locals, s)
		if decl.public {
			m.exports[decl.name.text] = s
		}
	}
	for _, imp := range parsed.imports {
		dep, d := l.loadImport(m, imp)
		if d != nil {
			return nil, d
		}
		for _, name := range imp.names {
			s := dep.exports[name.text]
			if s == nil {
				return nil, m.problem(name, "missing_export", dep.name+" does not export "+name.text)
			}
			if m.scope[name.text] != nil {
				return nil, m.problem(name, "duplicate_name", "name already declared: "+name.text)
			}
			m.scope[name.text] = s
		}
	}
	l.modules[name] = m
	l.order = append(l.order, m)
	return m, nil
}

func (l *loader) loadImport(m *module, imp selection) (*module, *Diagnostic) {
	parts := make([]string, len(imp.path))
	for i, t := range imp.path {
		parts[i] = t.text
	}
	name := strings.Join(parts, "::")
	if dep := l.modules[name]; dep != nil {
		return dep, nil
	}
	at := imp.path[0]
	at.span.End = imp.path[len(imp.path)-1].span.End
	for i, active := range l.active {
		if active == name {
			chain := strings.Join(l.active[i:], " -> ") + " -> " + name
			return nil, m.problem(at, "import_cycle", "import cycle: "+chain)
		}
	}
	file := path.Join(parts...) + ".ul"
	if l.root == nil {
		return nil, m.problem(at, "unknown_module", "cannot find module "+name)
	}
	source, err := fs.ReadFile(l.root, file)
	if err != nil {
		return nil, m.problem(at, "unknown_module", fmt.Sprintf("cannot read module %s: %v", name, err))
	}
	return l.load(name, file, string(source))
}
