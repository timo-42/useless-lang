package frontend

type value struct {
	constructor string
	fields      []value
}

func (c *checker) evaluate(b block, locals map[string]value) value {
	for _, binding := range b.bindings {
		locals[binding.name.text] = c.evalExpression(binding.value, locals)
	}
	return c.evalExpression(b.result, locals)
}

func (c *checker) evalExpression(e *expression, locals map[string]value) value {
	if e.subject != nil {
		subject := c.evalExpression(e.subject, locals)
		for _, b := range e.branches {
			if b.constructor.text == subject.constructor {
				scope := cloneScope(locals)
				for i, name := range b.names {
					scope[name.text] = subject.fields[i]
				}
				return c.evaluate(b.body, scope)
			}
		}
		panic("checked match has no branch for constructor")
	}
	if !e.call {
		return locals[e.name.text]
	}
	args := make([]value, len(e.args))
	for i, arg := range e.args {
		args[i] = c.evalExpression(arg, locals)
	}
	if e.constructor.text != "" {
		return value{e.constructor.text, args}
	}
	f := c.resolved[e].function
	scope := make(map[string]value, len(args))
	for i, param := range f.params {
		scope[param.name.text] = args[i]
	}
	return c.evaluate(f.body, scope)
}
