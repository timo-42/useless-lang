package frontend

import (
	"strconv"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

// The entry keeps its conventional identity. Qualify every other declaration
// by its defining file, including private helpers in imported modules.
func (c *checker) id(s *symbol) string {
	if s == c.entry {
		return "main"
	}
	if s == exit {
		return core.Exit
	}
	return s.module.name + "::" + s.name.text
}

func (c *checker) lower(modules []*module) (core.Program, *Diagnostic) {
	p := core.Program{Entry: "main"}
	for _, m := range modules {
		for _, s := range m.locals {
			if s.transform {
				continue
			}
			if s.function == nil {
				t := core.Type{Name: c.id(s)}
				for _, v := range s.variants {
					ctor := core.Constructor{Name: t.Name + "::" + v.name.text}
					for i, field := range v.fields {
						ctor.Fields = append(ctor.Fields, core.Field{Name: field.name.text, Type: c.id(s.constructors[v.name.text][i])})
					}
					t.Constructors = append(t.Constructors, ctor)
				}
				p.Types = append(p.Types, t)
				continue
			}
			f := core.Function{Name: c.id(s), Result: c.id(s.result)}
			for i, param := range s.function.params {
				f.Parameters = append(f.Parameters, core.Parameter{Name: param.name.text, Type: c.id(s.signature[i])})
			}
			l := lowerer{checker: c}
			f.Body = l.block(&environment{module: m}, s.function.body)
			if l.err != nil {
				return core.Program{}, l.err
			}
			p.Functions = append(p.Functions, f)
		}
	}
	return p, nil
}

// A transform argument keeps its caller's module and lexical bindings.
// Revisit its syntax on each use, inside the branch that needs the value.
type environment struct {
	module    *module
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
	origin     *module
	invocation token
	serial     int
	active     int
	work       int
	err        *Diagnostic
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
			l.err.Details["expanded_in"] = env.module.file
			return nil
		}
	}
	if e.transform {
		if l.active == 0 {
			l.origin, l.invocation = env.module, e.name
		}
		target := l.resolved[e]
		l.serial++
		// $ cannot occur in a source identifier. Each invocation gets its
		// own namespace for both let bindings and pattern variables.
		child := &environment{
			module:    target.module,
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
			branch := core.Branch{Constructor: l.id(l.resolved[e]) + "::" + b.constructor.text, Body: l.block(env, b.body)}
			for _, name := range b.names {
				branch.Names = append(branch.Names, name.text+env.suffix)
			}
			match.Branches = append(match.Branches, branch)
		}
		return match
	}
	if !e.call {
		if arg := env.arguments[e.name.text]; arg != nil {
			return l.expr(env.caller, arg)
		}
		return core.Variable{Name: e.name.text + env.suffix}
	}
	var args []core.Expr
	for _, arg := range e.args {
		args = append(args, l.expr(env, arg))
		if l.err != nil {
			return nil
		}
	}
	if e.constructor.text != "" {
		return core.Construct{Constructor: l.id(env.module.scope[e.name.text]) + "::" + e.constructor.text, Fields: args}
	}
	return core.Call{Function: l.id(l.resolved[e]), Arguments: args}
}
