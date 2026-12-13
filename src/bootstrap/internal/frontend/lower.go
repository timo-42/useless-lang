package frontend

import (
	"strconv"
	"strings"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

// Concrete applications follow ordinary declarations in first-use order. Process
// the queue as it grows because fields and bodies can require more applications.
type concreteInstances struct {
	names map[*symbol]string
	queue []*symbol
	bytes int
	err   *Diagnostic
}

// The entry keeps its conventional identity. Qualify every other declaration
// by its defining file, including private helpers in imported modules.
func (c *checker) id(s *symbol) string {
	if s == c.entry {
		return "main"
	}
	if s == exit || s == integer {
		return s.name.text
	}
	name := s.module.name + "::" + s.name.text
	if s.origin == nil {
		return name
	}
	instances := &c.concrete
	if id, ok := instances.names[s]; ok {
		return id
	}
	// Nested field substitutions can double the size of an identity at each
	// level even when the source declaration graph is acyclic.
	const maxIdentityBytes = 1 << 20
	instances.bytes += len(name) + 1 // Opening bracket, then a comma or closing bracket per argument.
	args := make([]string, len(s.arguments))
	for i, a := range s.arguments {
		args[i] = c.id(a)
		if instances.err != nil {
			return ""
		}
		instances.bytes += len(args[i]) + 1
		if instances.bytes > maxIdentityBytes {
			instances.err = s.module.problem(s.name, "expansion_limit", "generic identities exceed compiler limit")
			return ""
		}
	}
	id := name + "[" + strings.Join(args, ",") + "]"
	instances.names[s] = id
	instances.queue = append(instances.queue, s)
	return id
}

func (c *checker) lowerType(s *symbol) core.Type {
	t := core.Type{Name: c.id(s)}
	for _, v := range s.variants {
		ctor := core.Constructor{Name: t.Name + "::" + v.name.text}
		fields, _ := s.fields(v.name.text)
		for i, field := range v.fields {
			ctor.Fields = append(ctor.Fields, core.Field{Name: field.name.text, Type: c.id(fields[i])})
		}
		t.Constructors = append(t.Constructors, ctor)
	}
	return t
}

func (c *checker) lowerDeclaration(p *core.Program, s *symbol) *Diagnostic {
	if s.function == nil {
		p.Types = append(p.Types, c.lowerType(s))
		return c.concrete.err
	}
	f := core.Function{Name: c.id(s), Result: c.id(s.result)}
	for i, param := range s.function.params {
		f.Parameters = append(f.Parameters, core.Parameter{Name: param.name.text, Type: c.id(s.signature[i])})
	}
	l := lowerer{checker: c}
	f.Body = l.block(&environment{owner: s}, s.function.body)
	if l.err != nil {
		return l.err
	}
	p.Functions = append(p.Functions, f)
	return c.concrete.err
}

func (c *checker) lower(modules []*module) (core.Program, *Diagnostic) {
	c.concrete.names = make(map[*symbol]string)
	p := core.Program{Entry: "main"}
	for _, m := range modules {
		for _, s := range m.locals {
			if s.transform || len(s.typeParams) > 0 {
				continue
			}
			if d := c.lowerDeclaration(&p, s); d != nil {
				return core.Program{}, d
			}
		}
	}
	for i := 0; i < len(c.concrete.queue); i++ {
		if d := c.lowerDeclaration(&p, c.concrete.queue[i]); d != nil {
			return core.Program{}, d
		}
	}
	return p, nil
}

// A transform argument keeps its caller's module and lexical bindings.
// Revisit its syntax on each use, inside the branch that needs the value.
type environment struct {
	owner     *symbol
	suffix    string
	caller    *environment
	arguments map[string]*expression
}

// Bound nested substitution and total expansion work per function, including
// acyclic templates that duplicate an argument exponentially.
const (
	maxExpansionDepth = 256
	maxExpansionWork  = 65536
)

type lowerer struct {
	*checker
	origin      *module
	invocation  token
	serial      int
	comparisons int
	active      int
	work        int
	err         *Diagnostic
}

func (l *lowerer) block(env *environment, b block) core.Expr {
	// Visit initializers in source order before nesting the Core lets.
	var bindings []core.Let
	for _, binding := range b.bindings {
		value := l.expr(env, binding.value)
		if l.err != nil {
			return nil
		}
		bindings = append(bindings, core.Let{Name: binding.name.text + env.suffix, Value: value})
	}
	body := l.expr(env, b.result)
	for i := len(bindings) - 1; i >= 0; i-- {
		bindings[i].Body = body
		body = bindings[i]
	}
	return body
}

func (l *lowerer) expr(env *environment, e *expression) core.Expr {
	if l.err != nil {
		return nil
	}
	if l.active > 0 {
		l.work++
		if l.work > maxExpansionWork || l.active > maxExpansionDepth {
			l.err = l.origin.problem(l.invocation, "expansion_limit", "transform expansion exceeds compiler limit")
			l.err.Details["expanded_in"] = env.owner.module.file
			return nil
		}
	}
	if e.integer {
		return l.integerExpr(env, e)
	}
	if !e.call && e.subject == nil {
		if arg := env.arguments[e.name.text]; arg != nil {
			return l.expr(env.caller, arg)
		}
		return core.Variable{Name: e.name.text + env.suffix}
	}
	// A template's nested calls use its type arguments. Arguments above
	// re-enter their own environment, including the caller's type bindings.
	target := env.owner.substitute(l.resolved[e])
	if e.transform {
		if l.active == 0 {
			l.origin, l.invocation = env.owner.module, e.name
		}
		l.serial++
		// $ cannot occur in a source identifier. Each invocation gets its
		// own namespace for both let bindings and pattern variables.
		child := &environment{
			owner:     target,
			suffix:    "$" + strconv.Itoa(l.serial),
			caller:    env,
			arguments: make(map[string]*expression),
		}
		for i, param := range target.function.params {
			child.arguments[param.name.text] = e.args[i]
		}
		l.active++
		body := l.block(child, target.function.body)
		l.active--
		return body
	}
	if e.subject != nil {
		match := core.Match{Subject: l.expr(env, e.subject)}
		for _, b := range e.branches {
			if l.err != nil {
				return nil
			}
			branch := core.Branch{Constructor: l.id(target) + "::" + b.constructor.text, Body: l.block(env, b.body)}
			for _, name := range b.names {
				branch.Names = append(branch.Names, name.text+env.suffix)
			}
			match.Branches = append(match.Branches, branch)
		}
		return match
	}
	var args []core.Expr
	for _, arg := range e.args {
		args = append(args, l.expr(env, arg))
		if l.err != nil {
			return nil
		}
	}
	if e.constructor.text != "" {
		return core.Construct{Constructor: l.id(target) + "::" + e.constructor.text, Fields: args}
	}
	return core.Call{Function: l.id(target), Arguments: args}
}

func (l *lowerer) integerExpr(env *environment, e *expression) core.Expr {
	op := e.name.text
	if len(e.args) == 0 {
		digits := strings.TrimLeft(op, "0")
		if digits == "" {
			digits = "0"
		}
		return core.Int{Decimal: digits}
	}
	a := l.expr(env, e.args[0])
	if len(e.args) == 1 {
		return primitive(core.IntSub, core.Int{Decimal: "0"}, a)
	}
	b := l.expr(env, e.args[1])
	switch op {
	case "+":
		return primitive(core.IntAdd, a, b)
	case "-":
		return primitive(core.IntSub, a, b)
	case "*":
		return primitive(core.IntMul, a, b)
	case "==":
		return primitive(core.IntEq, a, b)
	case "!=":
		return negate(primitive(core.IntEq, a, b))
	case "<":
		return primitive(core.IntLt, a, b)
	case ">=":
		return negate(primitive(core.IntLt, a, b))
	case ">", "<=":
		// Save both operands in source order before reversing the comparison.
		l.comparisons++
		id := strconv.Itoa(l.comparisons)
		left, right := "$left"+id, "$right"+id
		var result core.Expr = primitive(core.IntLt, core.Variable{Name: right}, core.Variable{Name: left})
		if op == "<=" {
			result = negate(result)
		}
		return core.Let{Name: left, Value: a, Body: core.Let{Name: right, Value: b, Body: result}}
	}
	panic("unknown integer operator")
}

func primitive(op string, a, b core.Expr) core.Prim {
	return core.Prim{Operation: op, Arguments: []core.Expr{a, b}}
}

func negate(test core.Expr) core.Match {
	return core.Match{Subject: test, Branches: []core.Branch{
		{Constructor: core.True, Body: core.Construct{Constructor: core.False}},
		{Constructor: core.False, Body: core.Construct{Constructor: core.True}},
	}}
}
