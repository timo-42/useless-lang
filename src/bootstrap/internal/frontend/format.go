package frontend

import "strings"

// The parser marks the few layout choices that depend on grammatical
// context. Printing original tokens preserves parentheses and digit spelling.
type layoutMark int

const (
	declarationStart layoutMark = 1 << iota
	lineStart
	prefixMinus
	groupStart
)

func (p *parser) mark(mark layoutMark) {
	if p.layout != nil {
		p.layout[p.peek().span.Start] |= mark
	}
}

// Format checks syntax without requiring imports or an entry point.
func Format(file, source string) (string, *Diagnostic) {
	tokens, d := lex(source)
	p := parser{tokens: tokens, layout: make(map[int]layoutMark)}
	if d == nil {
		_, d = p.parse()
	}
	if d != nil {
		d.Path = file
		return "", d
	}

	var out strings.Builder
	depth, end := 0, 0
	prev := ""
	var last layoutMark
	importing := false
	for _, t := range tokens {
		text := t.text
		mark := p.layout[t.span.Start]
		// Comments are the only non-whitespace trivia between tokens.
		gap := source[end:t.span.Start]
		comments := strings.Contains(gap, "//")
		if comments {
			for i, line := range strings.Split(gap, "\n") {
				if comment := strings.TrimSpace(line); comment != "" {
					if i > 0 && out.Len() > 0 {
						out.WriteByte('\n')
						out.WriteString(strings.Repeat("    ", depth))
					} else if out.Len() > 0 {
						out.WriteByte(' ')
					}
					out.WriteString(comment)
				}
			}
		}
		if text == "" {
			break
		}
		if text == "}" && !importing {
			depth--
		}
		switch {
		case out.Len() == 0:
		case mark == declarationStart && prev != "":
			out.WriteString("\n\n")
		case comments || mark&lineStart != 0 || text == "import" || text == "let" || text == "return" || text == "case" || (!importing && (prev == "{" || text == "}")):
			out.WriteByte('\n')
			out.WriteString(strings.Repeat("    ", depth))
		case prev == "(" || prev == "[" || prev == "::" || last&prefixMinus != 0 || importing && prev == "{":
		case text == ")" || text == "]" || text == "[" || text == "::" || text == ":" || text == "," || text == "(" && mark&groupStart == 0 || importing && text == "}":
		default:
			out.WriteByte(' ')
		}
		out.WriteString(text)
		if text == "import" {
			importing = true
		}
		if text == "{" && !importing {
			depth++
		}
		if text == "}" {
			importing = false
		}
		prev, last, end = text, mark, t.span.End
	}
	out.WriteByte('\n')
	return out.String(), nil
}
