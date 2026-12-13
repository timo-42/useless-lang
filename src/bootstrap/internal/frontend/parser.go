package frontend

type parameter struct {
	name, kind token
}

type declaration struct {
	name     token
	public   bool
	function *function
	variants []variant
}

type variant struct {
	name   token
	fields []parameter
}

type function struct {
	params []parameter
	result token
	body   block
}

type block struct {
	bindings []binding
	result   *expression
}

type binding struct {
	name  token
	value *expression
}

type expression struct {
	name, constructor token
	args              []*expression
	call              bool
	subject           *expression
	branches          []branch
}

type branch struct {
	owner, constructor token
	names              []token
	body               block
}

type selection struct {
	path, names []token
}

type syntax struct {
	boolUse      token
	imports      []selection
	declarations []declaration
}

type parser struct {
	boolUse token
	tokens  []token
	err     *Diagnostic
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
	if identifier(t.text) {
		p.tokens = p.tokens[1:]
		return t
	}
	p.err = t.problem("parse", "expected_name", "expected an identifier")
	return token{}
}

func identifier(name string) bool {
	switch name {
	case "function", "let", "return", "type", "match", "case", "import", "public", "true", "false", "if", "else":
		return false
	}
	if len(name) == 0 || !letter(name[0]) {
		return false
	}
	for i := 1; i < len(name); i++ {
		b := name[i]
		if !letter(b) && b != '_' && (b < '0' || b > '9') {
			return false
		}
	}
	return true
}

func parse(tokens []token) (syntax, *Diagnostic) {
	p := parser{tokens: tokens}
	var file syntax
	for p.accept("import") {
		imp := selection{path: []token{p.name()}}
		p.expect("::")
		for p.err == nil && !p.accept("{") {
			imp.path = append(imp.path, p.name())
			p.expect("::")
		}
		imp.names = p.names()
		p.expect("}")
		file.imports = append(file.imports, imp)
	}
	for p.err == nil && p.peek().text != "" {
		d := declaration{public: p.accept("public")}
		switch {
		case p.accept("function"):
			d.name = p.name()
			params := p.parameters()
			p.expect("->")
			result := p.name()
			d.function = &function{params, result, p.block(true)}
		case p.accept("type"):
			d.name = p.name()
			p.expect("{")
			for {
				d.variants = append(d.variants, variant{p.name(), p.parameters()})
				if p.err != nil || p.accept("}") {
					break
				}
			}
		default:
			p.err = p.peek().problem("parse", "trailing_input", "expected a function or type declaration")
		}
		file.declarations = append(file.declarations, d)
	}
	file.boolUse = p.boolUse
	return file, p.err
}

func (p *parser) names() []token {
	names := []token{p.name()}
	for p.accept(",") {
		names = append(names, p.name())
	}
	return names
}

func (p *parser) parameters() []parameter {
	p.expect("(")
	var params []parameter
	if !p.accept(")") {
		for {
			name := p.name()
			p.expect(":")
			params = append(params, parameter{name, p.name()})
			if !p.accept(",") {
				break
			}
		}
		p.expect(")")
	}
	return params
}

func (p *parser) block(returnRequired bool) block {
	p.expect("{")
	var b block
	for p.accept("let") {
		name := p.name()
		p.expect("=")
		b.bindings = append(b.bindings, binding{name, p.expression()})
	}
	if returnRequired && p.err == nil && !p.accept("return") {
		p.err = p.peek().problem("parse", "missing_return", "insert return before the result expression")
	}
	if !returnRequired && p.err == nil && p.peek().text == "return" {
		p.err = p.peek().problem("parse", "branch_return", "end the branch with a value without return")
	}
	b.result = p.expression()
	p.expect("}")
	return b
}

func (p *parser) expression() *expression {
	start := p.peek()
	if p.accept("true") || p.accept("false") {
		p.useBool(start)
		ctor := "True"
		if start.text == "false" {
			ctor = "False"
		}
		return &expression{name: start, constructor: token{text: ctor, span: start.span}, call: true}
	}
	if p.accept("if") {
		p.useBool(start)
		condition := p.expression()
		yes := p.block(false)
		p.expect("else")
		var no block
		if p.peek().text == "if" {
			no.result = p.expression()
		} else {
			no = p.block(false)
		}
		return &expression{name: start, subject: condition, branches: []branch{
			{owner: start, constructor: token{text: "True", span: start.span}, body: yes},
			{owner: start, constructor: token{text: "False", span: start.span}, body: no},
		}}
	}
	if p.accept("match") {
		e := &expression{name: start, subject: p.expression()}
		p.expect("{")
		for {
			p.expect("case")
			b := branch{owner: p.name()}
			p.expect("::")
			b.constructor = p.name()
			p.expect("(")
			if !p.accept(")") {
				b.names = p.names()
				p.expect(")")
			}
			b.body = p.block(false)
			e.branches = append(e.branches, b)
			if p.err != nil || p.accept("}") {
				break
			}
		}
		return e
	}
	e := &expression{name: p.name()}
	if p.accept("::") {
		e.constructor = p.name()
		p.expect("(")
		e.call = true
	} else {
		e.call = p.accept("(")
	}
	if e.call && !p.accept(")") {
		if p.peek().text == "}" || p.peek().text == "" {
			p.expect(")")
			return e
		}
		for {
			e.args = append(e.args, p.expression())
			if !p.accept(",") {
				break
			}
		}
		p.expect(")")
	}
	return e
}

// Record the first use for resolving the implicit standard module dependency.
func (p *parser) useBool(at token) {
	if p.boolUse.text == "" {
		p.boolUse = at
	}
}
