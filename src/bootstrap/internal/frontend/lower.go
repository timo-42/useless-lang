package frontend

import "github.com/timo-42/useless-lang/src/bootstrap/internal/core"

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

func (c *checker) lower(modules []*module) core.Program {
	p := core.Program{Entry: "main"}
	for _, m := range modules {
		for _, s := range m.locals {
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
			f.Body = c.lowerBlock(m, s.function.body)
			p.Functions = append(p.Functions, f)
		}
	}
	return p
}

func (c *checker) lowerBlock(m *module, b block) core.Expr {
	body := c.lowerExpr(m, b.result)
	for i := len(b.bindings) - 1; i >= 0; i-- {
		binding := b.bindings[i]
		body = core.Let{Name: binding.name.text, Value: c.lowerExpr(m, binding.value), Body: body}
	}
	return body
}

func (c *checker) lowerExpr(m *module, e *expression) core.Expr {
	if e.subject != nil {
		match := core.Match{Subject: c.lowerExpr(m, e.subject)}
		for _, b := range e.branches {
			branch := core.Branch{Constructor: c.id(m.constructorOwner(b.owner)) + "::" + b.constructor.text, Body: c.lowerBlock(m, b.body)}
			for _, name := range b.names {
				branch.Names = append(branch.Names, name.text)
			}
			match.Branches = append(match.Branches, branch)
		}
		return match
	}
	if !e.call {
		return core.Variable{Name: e.name.text}
	}
	var args []core.Expr
	for _, arg := range e.args {
		args = append(args, c.lowerExpr(m, arg))
	}
	if e.constructor.text != "" {
		return core.Construct{Constructor: c.id(m.constructorOwner(e.name)) + "::" + e.constructor.text, Fields: args}
	}
	return core.Call{Function: c.id(c.resolved[e]), Arguments: args}
}
