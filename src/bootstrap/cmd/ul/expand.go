package main

import (
	"fmt"
	"io"
	"strings"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

// Print checked function bodies before evaluation. Keep qualified identities
// and generated names visible, even when they are not source identifiers.
func printExpansion(out io.Writer, p core.Program) error {
	if err := core.Validate(p); err != nil {
		return err
	}
	for i, f := range p.Functions {
		var b strings.Builder
		if i > 0 {
			b.WriteByte('\n')
		}
		var params []string
		for _, param := range f.Parameters {
			params = append(params, param.Name+": "+param.Type)
		}
		fmt.Fprintf(&b, "function %s(%s) -> %s {\n", f.Name, strings.Join(params, ", "), f.Result)
		printBlock(&b, f.Body, "    ", "return ")
		b.WriteString("\n}\n")
		if _, err := io.WriteString(out, b.String()); err != nil {
			return err
		}
	}
	return nil
}

func printBlock(b *strings.Builder, expr core.Expr, indent, prefix string) {
	for {
		binding, ok := expr.(core.Let)
		if !ok {
			break
		}
		fmt.Fprintf(b, "%slet %s = ", indent, binding.Name)
		printExpr(b, binding.Value, indent)
		b.WriteByte('\n')
		expr = binding.Body
	}
	b.WriteString(indent + prefix)
	printExpr(b, expr, indent)
}

func printExpr(b *strings.Builder, expr core.Expr, indent string) {
	switch e := expr.(type) {
	case core.Int:
		b.WriteString(e.Decimal)
	case core.Prim:
		printApplication(b, e.Operation, e.Arguments, indent)
	case core.Variable:
		b.WriteString(e.Name)
	case core.Construct:
		printApplication(b, e.Constructor, e.Fields, indent)
	case core.Call:
		printApplication(b, e.Function, e.Arguments, indent)
	case core.Let:
		b.WriteString("{\n")
		printBlock(b, e, indent+"    ", "")
		b.WriteString("\n" + indent + "}")
	case core.Match:
		b.WriteString("match ")
		if _, nested := e.Subject.(core.Match); nested {
			b.WriteString("(\n")
			b.WriteString(indent + "    ")
			printExpr(b, e.Subject, indent+"    ")
			b.WriteString("\n" + indent + ")")
		} else {
			printExpr(b, e.Subject, indent)
		}
		b.WriteString(" {\n")
		for _, arm := range e.Branches {
			fmt.Fprintf(b, "%s    case %s(%s) {\n", indent, arm.Constructor, strings.Join(arm.Names, ", "))
			printBlock(b, arm.Body, indent+"        ", "")
			b.WriteString("\n" + indent + "    }\n")
		}
		b.WriteString(indent + "}")
	}
}

func printApplication(b *strings.Builder, name string, args []core.Expr, indent string) {
	b.WriteString(name + "(")
	for i, arg := range args {
		if i > 0 {
			b.WriteString(", ")
		}
		printExpr(b, arg, indent)
	}
	b.WriteByte(')')
}
