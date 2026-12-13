package frontend

// The first source subset has one function and a nullary constructor call.
type function struct {
	name               token
	params             int
	result             token
	owner, constructor token
}

type parser struct {
	tokens []token
	err    *Diagnostic
}

func (p *parser) peek() token { return p.tokens[0] }

func (p *parser) accept(text string) bool {
	if p.err != nil || p.peek().text != text {
		return false
	}
	p.tokens = p.tokens[1:]
	return true
}

func (p *parser) expect(text string) {
	if !p.accept(text) && p.err == nil {
		p.err = p.peek().problem("parse", "expected_token", "expected "+text)
		p.err.Details["expected"] = text
	}
}

func (p *parser) name() token {
	if p.err != nil {
		return token{}
	}
	t := p.peek()
	switch t.text {
	case "function", "let", "return", "type", "match", "case", "import", "public":
	default:
		if len(t.text) > 0 && letter(t.text[0]) {
			p.tokens = p.tokens[1:]
			return t
		}
	}
	p.err = t.problem("parse", "expected_name", "expected an identifier")
	return token{}
}

func parse(tokens []token) (function, *Diagnostic) {
	p := parser{tokens: tokens}
	var f function
	p.accept("public")
	p.expect("function")
	f.name = p.name()
	p.expect("(")
	if !p.accept(")") {
		for {
			p.name()
			p.expect(":")
			p.name()
			f.params++
			if !p.accept(",") {
				break
			}
		}
		p.expect(")")
	}
	p.expect("->")
	f.result = p.name()
	p.expect("{")
	if p.err == nil && !p.accept("return") {
		return f, p.peek().problem("parse", "missing_return", "insert return before the result expression")
	}
	f.owner = p.name()
	p.expect("::")
	f.constructor = p.name()
	p.expect("(")
	p.expect(")")
	p.expect("}")
	if p.err == nil && p.peek().text != "" {
		return f, p.peek().problem("parse", "trailing_input", "expected end of file after the entry function")
	}
	return f, p.err
}
