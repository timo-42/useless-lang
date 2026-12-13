package core

import (
	"fmt"
	"maps"
	"regexp"
)

type validator struct {
	types     map[string]Type
	owners    map[string]string
	fields    map[string][]Field
	functions map[string]Function
	calls     map[string][]string
}

// Validate recomputes expression types without access to the source checker.
func Validate(p Program) error {
	v := validator{
		types: make(map[string]Type), owners: make(map[string]string),
		fields: make(map[string][]Field), functions: make(map[string]Function),
		calls: make(map[string][]string),
	}
	v.types[IntType] = Type{Name: IntType}
	layout := make(map[string][]string)
	builtin := Type{Name: Exit, Constructors: []Constructor{{Name: Success}, {Name: Failure}}}
	for _, t := range append([]Type{builtin}, p.Types...) {
		if t.Name == "" || v.types[t.Name].Name != "" || len(t.Constructors) == 0 {
			return fmt.Errorf("invalid or duplicate type %q", t.Name)
		}
		v.types[t.Name] = t
		for _, ctor := range t.Constructors {
			if ctor.Name == "" || v.owners[ctor.Name] != "" {
				return fmt.Errorf("invalid or duplicate constructor %q", ctor.Name)
			}
			v.owners[ctor.Name] = t.Name
			v.fields[ctor.Name] = ctor.Fields
			names := make(map[string]bool)
			for _, field := range ctor.Fields {
				if field.Name == "" || names[field.Name] {
					return fmt.Errorf("invalid or duplicate field %q", field.Name)
				}
				names[field.Name] = true
				layout[t.Name] = append(layout[t.Name], field.Type)
			}
		}
	}
	for _, fields := range layout {
		for _, kind := range fields {
			if v.types[kind].Name == "" {
				return fmt.Errorf("unknown field type %q", kind)
			}
		}
	}
	if cyclic(layout) {
		return fmt.Errorf("recursive Core type")
	}
	for _, f := range p.Functions {
		if f.Name == "" || v.functions[f.Name].Name != "" || v.types[f.Result].Name == "" {
			return fmt.Errorf("invalid function declaration %q", f.Name)
		}
		v.functions[f.Name] = f
	}
	entry := v.functions[p.Entry]
	if p.Entry != "main" || len(entry.Parameters) != 0 || entry.Result != Exit {
		return fmt.Errorf("invalid Core entry signature")
	}
	for _, f := range p.Functions {
		scope := make(map[string]string)
		for _, param := range f.Parameters {
			if param.Name == "" || scope[param.Name] != "" || v.types[param.Type].Name == "" {
				return fmt.Errorf("invalid parameter %q", param.Name)
			}
			scope[param.Name] = param.Type
		}
		if v.infer(f.Name, scope, f.Body) != f.Result {
			return fmt.Errorf("invalid Core body for %q", f.Name)
		}
	}
	if cyclic(v.calls) {
		return fmt.Errorf("recursive Core call")
	}
	return nil
}

var decimal = regexp.MustCompile(`^(0|-?[1-9][0-9]*)$`)

// Comparisons construct these values directly, so check the bundled
// declaration even when the result is bound but never inspected.
func (v *validator) hasBool() bool {
	return len(v.types[Bool].Constructors) == 2 && v.owners[True] == Bool && v.owners[False] == Bool &&
		len(v.fields[True]) == 0 && len(v.fields[False]) == 0
}

// An empty identity signals an ill-typed expression.
func (v *validator) infer(fn string, scope map[string]string, expr Expr) string {
	switch e := expr.(type) {
	case Int:
		if decimal.MatchString(e.Decimal) {
			return IntType
		}
	case Prim:
		if len(e.Arguments) != 2 || v.infer(fn, scope, e.Arguments[0]) != IntType || v.infer(fn, scope, e.Arguments[1]) != IntType {
			return ""
		}
		switch e.Operation {
		case IntAdd, IntSub, IntMul:
			return IntType
		case IntEq, IntLt:
			if v.hasBool() {
				return Bool
			}
		}
	case Variable:
		return scope[e.Name]
	case Let:
		kind := v.infer(fn, scope, e.Value)
		if kind == "" || e.Name == "" || scope[e.Name] != "" {
			return ""
		}
		nested := maps.Clone(scope)
		nested[e.Name] = kind
		return v.infer(fn, nested, e.Body)
	case Construct:
		fields := v.fields[e.Constructor]
		if len(fields) != len(e.Fields) {
			return ""
		}
		for i, field := range fields {
			if v.infer(fn, scope, e.Fields[i]) != field.Type {
				return ""
			}
		}
		return v.owners[e.Constructor]
	case Call:
		target, ok := v.functions[e.Function]
		if !ok || len(target.Parameters) != len(e.Arguments) {
			return ""
		}
		v.calls[fn] = append(v.calls[fn], e.Function)
		for i, arg := range e.Arguments {
			if v.infer(fn, scope, arg) != target.Parameters[i].Type {
				return ""
			}
		}
		return target.Result
	case Match:
		kind := v.infer(fn, scope, e.Subject)
		if kind == "" || kind == IntType || len(e.Branches) != len(v.types[kind].Constructors) {
			return ""
		}
		seen := make(map[string]bool)
		var result string
		for _, b := range e.Branches {
			fields := v.fields[b.Constructor]
			if seen[b.Constructor] || v.owners[b.Constructor] != kind || len(fields) != len(b.Names) {
				return ""
			}
			seen[b.Constructor] = true
			nested := maps.Clone(scope)
			for i, name := range b.Names {
				if name == "" || nested[name] != "" {
					return ""
				}
				nested[name] = fields[i].Type
			}
			branch := v.infer(fn, nested, b.Body)
			if branch == "" || result != "" && branch != result {
				return ""
			}
			result = branch
		}
		return result
	}
	return ""
}

func cyclic(edges map[string][]string) bool {
	visiting := make(map[string]bool)
	var visit func(string) bool
	visit = func(name string) bool {
		if active, seen := visiting[name]; seen {
			return active
		}
		visiting[name] = true
		for _, next := range edges[name] {
			if visit(next) {
				return true
			}
		}
		visiting[name] = false
		return false
	}
	for name := range edges {
		if visit(name) {
			return true
		}
	}
	return false
}
