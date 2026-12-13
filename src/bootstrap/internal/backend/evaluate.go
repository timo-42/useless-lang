package backend

import (
	"maps"
	"math/big"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

type value struct {
	integer     *big.Int
	constructor string
	fields      []value
}

type functions map[string]core.Function

// A validated program is closed, pure and acyclic. Both targets can
// specialize it to a process status before encoding the artifact.
func evaluate(p core.Program) value {
	fns := make(functions)
	for _, f := range p.Functions {
		fns[f.Name] = f
	}
	return fns.eval(fns[p.Entry].Body, make(map[string]value))
}

func (fns functions) eval(expr core.Expr, scope map[string]value) value {
	switch e := expr.(type) {
	case core.Int:
		n, _ := new(big.Int).SetString(e.Decimal, 10)
		return value{integer: n}
	case core.Prim:
		a := fns.eval(e.Arguments[0], scope).integer
		b := fns.eval(e.Arguments[1], scope).integer
		// Operands may be shared by multiple immutable bindings.
		switch e.Operation {
		case core.IntAdd:
			return value{integer: new(big.Int).Add(a, b)}
		case core.IntSub:
			return value{integer: new(big.Int).Sub(a, b)}
		case core.IntMul:
			return value{integer: new(big.Int).Mul(a, b)}
		case core.IntEq, core.IntLt:
			order := a.Cmp(b)
			if e.Operation == core.IntEq && order == 0 || e.Operation == core.IntLt && order < 0 {
				return value{constructor: core.True}
			}
			return value{constructor: core.False}
		}
	case core.Variable:
		return scope[e.Name]
	case core.Let:
		nested := maps.Clone(scope)
		nested[e.Name] = fns.eval(e.Value, scope)
		return fns.eval(e.Body, nested)
	case core.Construct:
		v := value{constructor: e.Constructor}
		for _, field := range e.Fields {
			v.fields = append(v.fields, fns.eval(field, scope))
		}
		return v
	case core.Call:
		fn := fns[e.Function]
		params := make(map[string]value)
		for i, arg := range e.Arguments {
			params[fn.Parameters[i].Name] = fns.eval(arg, scope)
		}
		return fns.eval(fn.Body, params)
	case core.Match:
		subject := fns.eval(e.Subject, scope)
		for _, branch := range e.Branches {
			if branch.Constructor == subject.constructor {
				nested := maps.Clone(scope)
				for i, name := range branch.Names {
					nested[name] = subject.fields[i]
				}
				return fns.eval(branch.Body, nested)
			}
		}
	}
	panic("invalid expression after Core validation")
}
