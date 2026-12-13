package frontend

import (
	"testing"

	"github.com/timo-42/useless-lang/src/bootstrap/internal/core"
)

func TestTrivia(t *testing.T) {
	src := "// café\r\npublic\tfunction main ()->Exit{return// ☀\r\nExit :: Failure ( ) }//done"
	f, d := Lower("main.ul", src)
	if d != nil || f.Functions[0].Body.(core.Construct).Constructor != core.Failure {
		t.Fatalf("%+v, %+v", f, d)
	}
}

func TestInvalidSource(t *testing.T) {
	for _, c := range []struct {
		src, code string
		start     int
	}{
		{"// café\r", "invalid_character", 8},
		{"// café\r\n\xff", "invalid_character", 10},
		{"// café\r\n\x00", "invalid_character", 10},
		{"// no functions", "missing_entry", -1},
		{"function return() -> Exit {}", "expected_name", 9},
		{"function main()->Other{return Exit::Failure()}", "invalid_entry", 9},
		{"function main()->Exit{return Other::Success()}", "unknown_type", 29},
		{"function main()->Exit{return}", "expected_name", 28},
		{"function main()->Exit{return Exit::Success(}", "expected_token", 43},
		{"function main()->Exit{return Exit::Success()} extra", "trailing_input", 46},
	} {
		_, d := Lower("test.ul", c.src)
		if d == nil || d.Code != c.code {
			t.Errorf("%q: expected %s, got %+v", c.src, c.code, d)
			continue
		}
		if c.start < 0 && d.Span != nil || c.start >= 0 && (d.Span == nil || d.Span.Start != c.start) {
			t.Errorf("%q: expected offset %d, got %+v", c.src, c.start, d.Span)
		}
	}
}
