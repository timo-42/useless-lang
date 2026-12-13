package frontend

import "strings"

type checker struct {
	boolean  *symbol
	concrete concreteInstances
	infix    map[string]*symbol
	entry    *symbol
	resolved map[*expression]*symbol
}

func (c *checker) check(modules []*module) *Diagnostic {
	c.infix = make(map[string]*symbol)
	for _, m := range modules {
		if m.name == "std::bool" {
			c.boolean = m.exports["Bool"]
		}
		for _, s := range m.locals {
			if d := s.checkSignature(); d != nil {
				return d
			}
			if s.infix {
				c.infix[s.name.text] = s
			}
		}
	}
	for _, m := range modules {
		for _, s := range m.locals {
			if s.function == nil {
				continue
			}
			locals := make(map[string]*symbol)
			for i, param := range s.function.params {
				locals[param.name.text] = s.signature[i]
			}
			kind, d := c.checkBlock(s, s.function.body, locals)
			if d != nil {
				return d
			}
			if kind != s.result {
				return m.problem(s.function.body.result.name, "type_mismatch", "return expression must have type "+s.result.typeName())
			}
		}
	}

	done := make(map[*symbol]bool)
	for _, m := range modules {
		for _, s := range m.locals {
			if d := checkCycles(s, done, nil); d != nil {
				return d
			}
		}
	}
	return nil
}

func (s *symbol) resolveParameters(params []parameter) ([]*symbol, *Diagnostic) {
	kinds := make([]*symbol, 0, len(params))
	names := make(map[string]bool)
	for _, p := range params {
		if names[p.name.text] {
			return nil, s.module.problem(p.name, "duplicate_name", "name already declared: "+p.name.text)
		}
		names[p.name.text] = true
		kind, d := s.resolveType(p.kind, true)
		if d != nil {
			return nil, d
		}
		kinds = append(kinds, kind)
	}
	return kinds, nil
}

func (s *symbol) checkSignature() *Diagnostic {
	s.parameters = make(map[string]*symbol)
	for _, p := range s.typeParams {
		if s.parameters[p.text] != nil || s.module.scope[p.text] != nil {
			return s.module.problem(p, "duplicate_name", "type parameter already declared: "+p.text)
		}
		s.parameters[p.text] = &symbol{declaration: declaration{name: p}, module: s.module}
	}
	if f := s.function; f != nil {
		params, d := s.resolveParameters(f.params)
		if d != nil {
			return d
		}
		s.signature = params
		s.result, d = s.resolveType(f.result, true)
		return d
	}
	s.constructors = make(map[string][]*symbol)
	for _, variant := range s.variants {
		if _, exists := s.constructors[variant.name.text]; exists {
			return s.module.problem(variant.name, "duplicate_name", "constructor already declared: "+variant.name.text)
		}
		fields, d := s.resolveParameters(variant.fields)
		if d != nil {
			return d
		}
		s.constructors[variant.name.text] = fields
	}
	return nil
}

func (c *checker) checkBlock(s *symbol, b block, locals map[string]*symbol) (*symbol, *Diagnostic) {
	for _, binding := range b.bindings {
		if locals[binding.name.text] != nil {
			return nil, s.module.problem(binding.name, "duplicate_name", "local already declared: "+binding.name.text)
		}
		kind, d := c.checkExpression(s, binding.value, locals)
		if d != nil {
			return nil, d
		}
		locals[binding.name.text] = kind
	}
	return c.checkExpression(s, b.result, locals)
}

func (c *checker) checkExpression(s *symbol, e *expression, locals map[string]*symbol) (*symbol, *Diagnostic) {
	m := s.module
	switch {
	case e.integer:
		for _, arg := range e.args {
			kind, d := c.checkExpression(s, arg, locals)
			if d != nil {
				return nil, d
			}
			if kind != integer {
				d := m.problem(arg.name, "type_mismatch", "integer operand must have type Int, got "+kind.typeName())
				d.Details["expected"], d.Details["actual"] = "Int", kind.typeName()
				return nil, d
			}
		}
		if relation(e.name.text) {
			return c.boolean, nil
		}
		return integer, nil
	case e.subject != nil:
		return c.checkMatch(s, e, locals)
	case !e.call:
		kind := locals[e.name.text]
		if kind == nil {
			return nil, m.problem(e.name, "unknown_name", "unknown local "+e.name.text)
		}
		return kind, nil
	case e.constructor.text != "":
		kind, d := s.resolveType(typeRef{e.name, e.typeArgs}, false)
		if d != nil {
			return nil, d
		}
		c.resolved[e] = kind
		fields, ok := kind.fields(e.constructor.text)
		if !ok {
			return nil, m.problem(e.constructor, "unknown_constructor", e.name.text+" has no constructor named "+e.constructor.text)
		}
		return kind, c.checkArguments(s, e, fields, locals)
	default:
		fn := m.scope[e.name.text]
		if e.infix {
			// A well-typed operand already depends on the standard Bool module.
			fn = c.infix[e.name.text]
			if fn == nil {
				if _, d := c.checkExpression(s, e.args[0], locals); d != nil {
					return nil, d
				}
				return nil, m.problem(e.args[0].name, "type_mismatch", "Boolean operator requires std::bool::Bool")
			}
		}
		if e.transform && (locals[e.name.text] != nil || fn == nil || !fn.transform) {
			return nil, m.problem(e.name, "unknown_transform", "unknown transform "+e.name.text)
		}
		if !e.transform && fn != nil && fn.transform {
			return nil, m.problem(e.name, "transform_required", "use transform "+e.name.text+"(...)")
		}
		if locals[e.name.text] != nil || fn == nil || fn.function == nil {
			return nil, m.problem(e.name, "unknown_function", "unknown function "+e.name.text)
		}
		target, d := s.instantiate(fn, e.name, e.typeArgs, false)
		if d != nil {
			return nil, d
		}
		c.resolved[e] = target
		// Calls between declarations form the cycle graph even when their type arguments change.
		s.dependencies = append(s.dependencies, reference{e.name, fn})
		return target.result, c.checkArguments(s, e, target.signature, locals)
	}
}

func (c *checker) checkArguments(s *symbol, e *expression, expected []*symbol, locals map[string]*symbol) *Diagnostic {
	if len(e.args) != len(expected) {
		return s.module.problem(e.name, "argument_count", "incorrect number of arguments")
	}
	for i, arg := range e.args {
		kind, d := c.checkExpression(s, arg, locals)
		if d != nil {
			return d
		}
		if want := expected[i]; kind != want {
			return s.module.problem(arg.name, "type_mismatch", "argument must have type "+want.typeName()+", got "+kind.typeName())
		}
	}
	return nil
}

func (c *checker) checkMatch(s *symbol, e *expression, locals map[string]*symbol) (*symbol, *Diagnostic) {
	kind, d := c.checkExpression(s, e.subject, locals)
	if d != nil {
		return nil, d
	}
	m := s.module
	conditional := e.name.text == "if"
	if conditional && kind != c.boolean {
		d := m.problem(e.subject.name, "type_mismatch", "if condition must have type std::bool::Bool, got "+kind.typeName())
		d.Details["expected"], d.Details["actual"] = "std::bool::Bool", kind.typeName()
		return nil, d
	}
	c.resolved[e] = kind
	seen := make(map[string]bool)
	var result *symbol
	for _, b := range e.branches {
		fields, exists := kind.fields(b.constructor.text)
		if !exists || (!conditional && m.scope[b.owner.text] != kind.base()) {
			return nil, m.problem(b.constructor, "invalid_case", "case does not name a constructor of the matched type")
		}
		if seen[b.constructor.text] {
			return nil, m.problem(b.constructor, "duplicate_case", "constructor already matched: "+b.constructor.text)
		}
		seen[b.constructor.text] = true
		if len(b.names) != len(fields) {
			return nil, m.problem(b.constructor, "argument_count", "case must bind every constructor field")
		}
		branchLocals := cloneScope(locals)
		for i, name := range b.names {
			if branchLocals[name.text] != nil {
				return nil, m.problem(name, "duplicate_name", "local already declared: "+name.text)
			}
			branchLocals[name.text] = fields[i]
		}
		branchResult, d := c.checkBlock(s, b.body, branchLocals)
		if d != nil {
			return nil, d
		}
		if result != nil && result != branchResult {
			return nil, m.problem(b.body.result.name, "type_mismatch", e.name.text+" branches must have the same type")
		}
		result = branchResult
	}
	if len(seen) != len(kind.base().constructors) {
		var missing []string
		variants := kind.variants
		if kind == exit {
			variants = []variant{{name: token{text: "Success"}}, {name: token{text: "Failure"}}}
		}
		for _, v := range variants {
			if !seen[v.name.text] {
				missing = append(missing, kind.name.text+"::"+v.name.text)
			}
		}
		list := strings.Join(missing, ", ")
		d := m.problem(e.name, "missing_case", "missing cases: "+list)
		d.Details["missing"] = list
		return nil, d
	}
	return result, nil
}

func cloneScope[T any](scope map[string]T) map[string]T {
	cloned := make(map[string]T, len(scope))
	for name, value := range scope {
		cloned[name] = value
	}
	return cloned
}

func checkCycles(s *symbol, done map[*symbol]bool, active []*symbol) *Diagnostic {
	if done[s] {
		return nil
	}
	active = append(active, s)
	for _, dep := range s.dependencies {
		for i, ancestor := range active {
			if ancestor != dep.target {
				continue
			}
			var chain []string
			for _, member := range active[i:] {
				chain = append(chain, member.name.text)
			}
			chain = append(chain, ancestor.name.text)
			code := "type_cycle"
			if s.function != nil {
				code = "call_cycle"
			}
			return s.module.problem(dep.name, code, strings.Join(chain, " -> "))
		}
		if d := checkCycles(dep.target, done, active); d != nil {
			return d
		}
	}
	done[s] = true
	return nil
}
