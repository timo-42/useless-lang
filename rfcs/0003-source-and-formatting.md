# RFC 0003 — Source text and formatting

Status — Accepted

## Motivation and examples

A formatter should preserve comments and keep unrelated declarations in place
when an agent edits one function. This complete [entry program](0002-first-program.md)
returns status 0 without output.

```text
// The command completed.
function main() -> Exit {
    return Exit::Success()
}
```

## Language rules

Read UTF-8 source. Accept spaces, tabs, LF and CRLF between tokens. A
`//` comment runs to the end of the line or file. Reject malformed UTF-8,
NUL and a bare carriage return at their first offending byte.

Identifiers start with an ASCII letter and continue with ASCII letters,
digits or underscores. Names are case sensitive. Reserve `function`, `let`, `return`,
`type`, `match`, `case`, `import`, `public`, `if`, `else`, `transform`, `infix`, `and` and `or`.
Match whole words so that `match_result` and `if_enabled` remain identifiers.

```text
function main() -> Exit {
    let case = Exit::Success()
    return Exit::Success()
}
```

Reject the binding at `case` because a keyword cannot name a value.

Use a fixed grammar. A parser can recognize a file without reading imports.
The following grammar collects the forms from
[functions](0004-functions.md), [closed types](0005-closed-types.md),
[modules](0006-modules.md), [conditional expressions](0008-conditionals.md)
and [transforms](0009-transforms.md).
A name is a non-keyword identifier. Brackets mean optional and braces mean repetition.

```text
file        = { import } { [ "public" ] ( function | transform | type ) }
import      = "import" name { "::" name } "::" "{" export { "," export } "}"
export      = name | "and" | "or"
names       = name { "," name }
function    = "function" name signature body
transform   = ( "transform" name | "infix" "transform" export ) signature body
signature   = "(" [ parameters ] ")" "->" name
parameters  = parameter { "," parameter }
parameter   = name ":" name
type        = "type" name "{" constructor { constructor } "}"
constructor = name "(" [ parameters ] ")"
body        = "{" { binding } "return" expression "}"
binding     = "let" name "=" expression
block       = "{" { binding } expression "}"
expression  = conjunction { "or" conjunction }
conjunction = primary { "and" primary }
primary     = name | name arguments | variant arguments | match | conditional
            | "transform" export arguments | "(" expression ")"
conditional = "if" expression block "else" ( block | conditional )
arguments   = "(" [ expression { "," expression } ] ")"
variant     = name "::" name
match       = "match" expression "{" branch { branch } "}"
branch      = "case" variant "(" [ names ] ")" block
```

Formatting uses four spaces per level, LF and one final newline. Put each
declaration, binding, constructor declaration, `return` and branch on its
own line.
Keep opening braces with their headers and indent block contents one level.
Separate top-level declarations with one blank line. Preserve declaration,
import and branch order. Keep comments with their tokens. Formatting twice
must produce the same bytes as formatting once.

## Bootstrap impact

The bootstrap and self-hosted parsers can share source fixtures. Test that
formatting preserves the parsed program and comments. Measure syntax checking
separately from compilation as required by [ADR 0003](../adrs/0003-language-design-goals.md).

## Alternatives and open questions

A naming convention could distinguish types by capitalization. The
grammar already distinguishes constructor calls by `::`. Line wrapping and
placement of comments between tokens still need fixtures.

## Implementation

- [x] [Specify source and formatting](../spec/initial.md#source-and-formatting)
- [x] [Add positive and negative conformance cases](../tests/conformance/initial.md#source-and-formatting)
- [ ] Implement and test affected stages
- [ ] Update examples and documentation
