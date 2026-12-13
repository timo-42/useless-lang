package frontend

import (
	"strconv"
	"strings"
)

// Intern applications by declaration and ordered argument identities. Pointer
// equality then implements nominal equality even for open types like Box[T].
type instanceSet struct {
	next  map[*symbol]*instanceSet
	value *symbol
}

func (s *symbol) base() *symbol {
	if s.origin != nil {
		return s.origin
	}
	return s
}

func (s *symbol) apply(args []*symbol) *symbol {
	if len(args) == 0 {
		return s
	}
	set := &s.instances
	for _, arg := range args {
		if set.next == nil {
			set.next = make(map[*symbol]*instanceSet)
		}
		if set.next[arg] == nil {
			set.next[arg] = new(instanceSet)
		}
		set = set.next[arg]
	}
	if set.value == nil {
		instance := &symbol{declaration: s.declaration, module: s.module, origin: s, arguments: args}
		// Calls are resolved after all signatures have been checked. Share the
		// substituted signature between the checker and Core lowering.
		if s.function != nil {
			instance.result = instance.substitute(s.result)
			for _, param := range s.signature {
				instance.signature = append(instance.signature, instance.substitute(param))
			}
		}
		set.value = instance
	}
	return set.value
}

// Substitute only parameters belonging to this declaration. Remember nested
// substitutions so repeated fields and nested applications share their work.
func (s *symbol) substitute(t *symbol) *symbol {
	if s.origin == nil {
		return t
	}
	if s.bindings == nil {
		s.bindings = make(map[*symbol]*symbol)
		for i, param := range s.typeParams {
			s.bindings[s.origin.parameters[param.text]] = s.arguments[i]
		}
	}
	if bound := s.bindings[t]; bound != nil {
		return bound
	}
	if t.origin == nil {
		return t
	}
	args := make([]*symbol, len(t.arguments))
	for i, a := range t.arguments {
		args[i] = s.substitute(a)
	}
	bound := t.origin.apply(args)
	s.bindings[t] = bound
	return bound
}

func (s *symbol) resolveType(ref typeRef, signature bool) (*symbol, *Diagnostic) {
	if t := s.parameters[ref.text]; t != nil {
		return s.instantiate(t, ref.token, ref.args, signature)
	}
	kind := s.module.scope[ref.text]
	if kind == nil || kind.function != nil {
		return nil, s.module.problem(ref.token, "unknown_type", "unknown type "+ref.text)
	}
	if signature && s.public && !kind.public {
		return nil, s.module.problem(ref.token, "private_type", "public declaration refers to private type "+ref.text)
	}
	if s.function == nil && kind.module != nil {
		s.dependencies = append(s.dependencies, reference{ref.token, kind})
	}
	return s.instantiate(kind, ref.token, ref.args, signature)
}

func (s *symbol) instantiate(target *symbol, name token, refs []typeRef, signature bool) (*symbol, *Diagnostic) {
	if len(refs) != len(target.typeParams) {
		want, got := strconv.Itoa(len(target.typeParams)), strconv.Itoa(len(refs))
		d := s.module.problem(name, "type_argument_count", name.text+" expects "+want+" type arguments, got "+got)
		d.Details["expected"], d.Details["actual"] = want, got
		return nil, d
	}
	args := make([]*symbol, len(refs))
	for i, ref := range refs {
		arg, d := s.resolveType(ref, signature)
		if d != nil {
			return nil, d
		}
		args[i] = arg
	}
	return target.apply(args), nil
}

// Resolve fields lazily after all signatures are known, including references
// to generic types declared later in the same module.
func (s *symbol) fields(name string) ([]*symbol, bool) {
	if fields, ok := s.constructors[name]; ok || s.origin == nil {
		return fields, ok
	}
	template, ok := s.origin.constructors[name]
	if !ok {
		return nil, false
	}
	fields := make([]*symbol, len(template))
	for i, t := range template {
		fields[i] = s.substitute(t)
	}
	if s.constructors == nil {
		s.constructors = make(map[string][]*symbol)
	}
	s.constructors[name] = fields
	return fields, true
}

// Limit diagnostic size when substitutions repeatedly duplicate a type.
func (s *symbol) typeName() string {
	var b strings.Builder
	var write func(*symbol)
	write = func(t *symbol) {
		b.WriteString(t.name.text)
		if len(t.arguments) == 0 {
			return
		}
		b.WriteByte('[')
		for i, arg := range t.arguments {
			if i > 0 {
				b.WriteString(", ")
			}
			if b.Len() > 256 {
				b.WriteString("...")
				break
			}
			write(arg)
		}
		b.WriteByte(']')
	}
	write(s)
	return b.String()
}
