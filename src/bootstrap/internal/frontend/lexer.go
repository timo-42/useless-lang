package frontend

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

// Offsets always refer to the unmodified UTF-8 input.
type Span struct {
	Start int `json:"start"`
	End   int `json:"end"`
}

type Diagnostic struct {
	Code     string            `json:"code"`
	Phase    string            `json:"phase"`
	Severity string            `json:"severity"`
	Message  string            `json:"message"`
	Path     string            `json:"path"`
	Span     *Span             `json:"span,omitempty"`
	Details  map[string]string `json:"details"`
}

type token struct {
	text string
	span Span
}

func (t token) problem(phase, code, message string) *Diagnostic {
	return &Diagnostic{Code: code, Phase: phase, Severity: "error", Message: message, Span: &t.span, Details: map[string]string{"found": t.text}}
}

func digit(b byte) bool { return b >= '0' && b <= '9' }

func letter(b byte) bool {
	return 'a' <= b && b <= 'z' || 'A' <= b && b <= 'Z'
}

func lex(src string) ([]token, *Diagnostic) {
	var tokens []token
	comment := false
	for i := 0; i < len(src); {
		start := i
		r, n := utf8.DecodeRuneInString(src[i:])
		bad := func(message string) ([]token, *Diagnostic) {
			return nil, (token{src[i : i+n], Span{i, i + n}}).problem("lex", "invalid_character", message)
		}
		switch {
		case r == utf8.RuneError && n == 1:
			return bad("invalid UTF-8")
		case r == 0:
			return bad("NUL in source")
		case r == '\r' && !strings.HasPrefix(src[i:], "\r\n"):
			return bad("bare carriage return")
		case r == '\n':
			comment = false
			i++
			continue
		case comment || r == ' ' || r == '\t' || r == '\r':
			i += n
			continue
		case strings.HasPrefix(src[i:], "//"):
			comment = true
			i += 2
			continue
		case letter(src[i]):
			i++
			for i < len(src) && (letter(src[i]) || src[i] == '_' || digit(src[i])) {
				i++
			}
		case digit(src[i]):
			for i < len(src) && digit(src[i]) {
				i++
			}
		case strings.HasPrefix(src[i:], "::"), strings.HasPrefix(src[i:], "->"),
			i+1 < len(src) && src[i+1] == '=' && strings.ContainsRune("=!<>", r):
			i += 2
		case strings.ContainsRune("(){}[]:,=+-*<>", r):
			i++
		default:
			return bad(fmt.Sprintf("unexpected character %q", r))
		}
		tokens = append(tokens, token{src[start:i], Span{start, i}})
	}
	return append(tokens, token{"", Span{len(src), len(src)}}), nil
}
