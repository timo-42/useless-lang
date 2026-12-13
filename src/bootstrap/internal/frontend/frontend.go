// Package frontend checks source modules and lowers them to typed Core.
package frontend

import (
	"fmt"
	"io/fs"
	"path"
	"strings"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
	"github.com/timo-42/useless-lang/src/std"
)

type module struct {
	name, file string
	scope      map[string]*symbol
	exports    map[string]*symbol
	locals     []*symbol
}

type symbol struct {
	parameters map[string]*symbol
	origin     *symbol
	arguments  []*symbol
	instances  instanceSet
	bindings   map[*symbol]*symbol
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

var integer = &symbol{declaration: declaration{name: token{text: core.IntType}, public: true}}

var exit = &symbol{
	declaration:  declaration{name: token{text: "Exit"}, public: true},
	constructors: map[string][]*symbol{"Success": nil, "Failure": nil},
}

func Lower(file, source string) (core.Program, *Diagnostic) {
	return LowerModules(file, source, nil)
}

// LowerModules resolves bundled modules first, then imports relative to root.
// Callers supply entry bytes separately to support single-file programs.
func LowerModules(file, source string, root fs.FS) (core.Program, *Diagnostic) {
	l := loader{root: root, modules: make(map[string]*module)}
	name := strings.ReplaceAll(strings.TrimSuffix(file, ".ul"), "/", "::")
	for _, component := range strings.Split(name, "::") {
		if !identifier(component) {
			return core.Program{}, fileProblem(file, "invalid_module_path", "invalid module path "+name)
		}
	}
	entry, d := l.load(name, file, source, false)
	if d != nil {
		return core.Program{}, d
	}
	main := entry.scope["main"]
	if main == nil || main.module != entry || main.function == nil || main.transform {
		d := fileProblem(file, "missing_entry", "entry file must define main")
		d.Details["expected"] = "main"
		return core.Program{}, d
	}
	if len(main.typeParams) != 0 || len(main.function.params) != 0 ||
		main.function.result.text != "Exit" || len(main.function.result.args) != 0 {
		return core.Program{}, entry.problem(main.name, "invalid_entry", "expected function main() -> Exit")
	}
	c := checker{entry: main, resolved: make(map[*expression]*symbol)}
	if d := c.check(l.order); d != nil {
		return core.Program{}, d
	}

	return c.lower(l.order)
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

func (l *loader) load(name, file, source string, bundled bool) (*module, *Diagnostic) {
	m := &module{name: name, file: file, scope: map[string]*symbol{"Exit": exit, core.IntType: integer}, exports: make(map[string]*symbol)}
	tokens, d := lex(source)
	var parsed syntax
	if d == nil {
		parsed, d = (&parser{tokens: tokens}).parse()
	}
	if d != nil {
		d.Path = file
		return nil, d
	}
	l.active = append(l.active, name)
	defer func() { l.active = l.active[:len(l.active)-1] }()
	for _, decl := range parsed.declarations {
		if decl.infix && (!bundled || name != "std::bool" || !decl.public ||
			(decl.name.text != "and" && decl.name.text != "or")) {
			return nil, m.problem(decl.name, "invalid_infix", "only 'and' and 'or' in bundled std::bool may be infix transforms")
		}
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
	// Comparisons refer to the bundled type without importing its names.
	if op := parsed.comparison; op.text != "" && l.modules["std::bool"] == nil {
		if _, d := l.loadModule(m, []string{"std", "bool"}, op); d != nil {
			return nil, d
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
	at := imp.path[0]
	at.span.End = imp.path[len(imp.path)-1].span.End
	return l.loadModule(m, parts, at)
}

func (l *loader) loadModule(m *module, parts []string, at token) (*module, *Diagnostic) {
	name := strings.Join(parts, "::")
	if dep := l.modules[name]; dep != nil {
		return dep, nil
	}
	for i, active := range l.active {
		if active == name {
			chain := strings.Join(l.active[i:], " -> ") + " -> " + name
			return nil, m.problem(at, "import_cycle", "import cycle: "+chain)
		}
	}
	file := path.Join(parts...) + ".ul"
	if relative, ok := strings.CutPrefix(file, "std/"); ok {
		if source, err := std.Sources.ReadFile(relative); err == nil {
			return l.load(name, file, string(source), true)
		}
	}
	if l.root == nil {
		return nil, m.problem(at, "unknown_module", "cannot find module "+name)
	}
	source, err := fs.ReadFile(l.root, file)
	if err != nil {
		return nil, m.problem(at, "unknown_module", fmt.Sprintf("cannot read module %s: %v", name, err))
	}
	return l.load(name, file, string(source), false)
}
