package frontend

type parameter struct {
	name token
	kind typeRef
}

type typeRef struct {
	token
	args []typeRef
}

type declaration struct {
	typeParams       []token
	transform, infix bool
	name             token
	public           bool
	function         *function
	variants         []variant
}

type variant struct {
	name   token
	fields []parameter
}

type function struct {
	params []parameter
	result typeRef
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
	integer           bool // literal or built-in operator
	typeArgs          []typeRef
	transform, infix  bool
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
	comparison   token // first implicit dependency on std::bool
	imports      []selection
	declarations []declaration
}

type parser struct {
	layout     map[int]layoutMark
	tokens     []token
	err        *Diagnostic
	comparison token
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
	case "function", "let", "return", "type", "match", "case", "import", "public", "if", "else", "transform", "infix", "and", "or":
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

func (p *parser) parse() (syntax, *Diagnostic) {
	var file syntax
	for p.accept("import") {
		imp := selection{path: []token{p.name()}}
		p.expect("::")
		for p.err == nil && !p.accept("{") {
			imp.path = append(imp.path, p.name())
			p.expect("::")
		}
		imp.names = []token{p.exportName()}
		for p.accept(",") {
			imp.names = append(imp.names, p.exportName())
		}
		p.expect("}")
		file.imports = append(file.imports, imp)
	}
	for p.err == nil && p.peek().text != "" {
		p.mark(declarationStart)
		d := declaration{public: p.accept("public")}
		d.infix = p.accept("infix")
		if d.infix {
			p.expect("transform")
			d.transform = true
		} else {
			d.transform = p.accept("transform")
		}
		switch {
		case d.transform || p.accept("function"):
			if d.infix {
				d.name = p.exportName()
			} else {
				d.name = p.name()
				d.typeParams = p.typeParameters()
			}
			params := p.parameters()
			p.expect("->")
			result := p.typeRef()
			d.function = &function{params, result, p.block(true)}
		case !d.infix && p.accept("type"):
			d.name = p.name()
			d.typeParams = p.typeParameters()
			p.expect("{")
			for {
				p.mark(lineStart)
				d.variants = append(d.variants, variant{p.name(), p.parameters()})
				if p.err != nil || p.accept("}") {
					break
				}
			}
		default:
			p.err = p.peek().problem("parse", "trailing_input", "expected a function, transform or type declaration")
		}
		file.declarations = append(file.declarations, d)
	}
	file.comparison = p.comparison
	return file, p.err
}

// Standard infix words can also be selected by an explicit import.
func (p *parser) exportName() token {
	t := p.peek()
	if p.accept("and") || p.accept("or") {
		return t
	}
	return p.name()
}

func (p *parser) names() []token {
	names := []token{p.name()}
	for p.accept(",") {
		names = append(names, p.name())
	}
	return names
}

func (p *parser) typeParameters() []token {
	if !p.accept("[") {
		return nil
	}
	names := p.names()
	p.expect("]")
	return names
}

func (p *parser) typeRef() typeRef {
	return typeRef{p.name(), p.typeArguments()}
}

func (p *parser) typeArguments() []typeRef {
	if !p.accept("[") {
		return nil
	}
	args := []typeRef{p.typeRef()}
	for p.accept(",") {
		args = append(args, p.typeRef())
	}
	p.expect("]")
	return args
}

func (p *parser) parameters() []parameter {
	p.expect("(")
	var params []parameter
	if !p.accept(")") {
		for {
			name := p.name()
			p.expect(":")
			params = append(params, parameter{name, p.typeRef()})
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
	if !returnRequired {
		p.mark(lineStart)
	}
	b.result = p.expression()
	p.expect("}")
	return b
}

func (p *parser) expression() *expression {
	left := p.conjunction()
	for p.err == nil && p.peek().text == "or" {
		op := p.peek()
		p.accept("or")
		left = infixCall(op, left, p.conjunction())
	}
	return left
}

func (p *parser) conjunction() *expression {
	left := p.comparisonExpr()
	for p.err == nil && p.peek().text == "and" {
		op := p.peek()
		p.accept("and")
		left = infixCall(op, left, p.comparisonExpr())
	}
	return left
}

func relation(op string) bool {
	switch op {
	case "==", "!=", "<", "<=", ">", ">=":
		return true
	}
	return false
}

func (p *parser) comparisonExpr() *expression {
	start := p.tokens
	left := p.sum()
	op := p.peek()
	if !relation(op.text) || !p.accept(op.text) {
		return left
	}
	if p.comparison.text == "" {
		p.comparison = op
	}
	middle := p.tokens
	right := p.sum()
	if next := p.peek(); p.err == nil && relation(next.text) {
		message := "use two comparisons joined by 'and'"
		// Show the actual rewrite when each operand is a single name or literal.
		if len(start)-len(middle) == 2 && len(middle)-len(p.tokens) == 1 && len(p.tokens) >= 3 {
			end := p.tokens[1].text
			if end != "" && (identifier(end) || digit(end[0])) && !continuesOperand(p.tokens[2].text) {
				message += ": " + start[0].text + " " + op.text + " " + middle[0].text + " and " + middle[0].text + " " + next.text + " " + end
			}
		}
		p.err = next.problem("parse", "chained_comparison", message)
	}
	return integerExpr(op, left, right)
}

func continuesOperand(text string) bool {
	switch text {
	case "+", "-", "*", "(", "[", "::":
		return true
	}
	return relation(text)
}

func integerExpr(t token, args ...*expression) *expression {
	return &expression{integer: true, name: t, args: args}
}

func (p *parser) sum() *expression {
	left := p.product()
	for {
		op := p.peek()
		if !p.accept("+") && !p.accept("-") {
			return left
		}
		left = integerExpr(op, left, p.product())
	}
}

func (p *parser) product() *expression {
	left := p.unary()
	for p.peek().text == "*" && p.err == nil {
		op := p.peek()
		p.accept("*")
		left = integerExpr(op, left, p.unary())
	}
	return left
}

func (p *parser) unary() *expression {
	op := p.peek()
	if op.text == "-" {
		p.mark(prefixMinus)
	}
	if p.accept("-") {
		return integerExpr(op, p.unary())
	}
	return p.primary()
}

func infixCall(op token, left, right *expression) *expression {
	return &expression{name: op, transform: true, infix: true, call: true, args: []*expression{left, right}}
}

func (p *parser) primary() *expression {
	if p.peek().text == "(" {
		p.mark(groupStart)
	}
	if p.accept("(") {
		e := p.expression()
		p.expect(")")
		return e
	}
	start := p.peek()
	if start.text != "" && digit(start.text[0]) && p.accept(start.text) {
		return integerExpr(start)
	}
	if p.accept("if") {
		condition := p.expression()
		yes := p.block(false)
		p.expect("else")
		var no block
		if p.peek().text == "if" {
			no.result = p.primary()
		} else {
			no = p.block(false)
		}
		return &expression{name: start, subject: condition, branches: []branch{
			{constructor: token{text: "True", span: start.span}, body: yes},
			{constructor: token{text: "False", span: start.span}, body: no},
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
	e := &expression{transform: p.accept("transform")}
	if e.transform {
		e.name = p.exportName()
	} else {
		e.name = p.name()
	}
	e.typeArgs = p.typeArguments()
	if !e.transform && p.accept("::") {
		e.constructor = p.name()
	}
	if e.transform || e.constructor.text != "" || len(e.typeArgs) > 0 {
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
