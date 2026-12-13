# RFC 0008 — Boolean literals and conditional expressions

Status — Implemented in [PR #13](https://github.com/timo-42/useless-lang/pull/13)

## Motivation and examples

A predicate has two possible results. An expression can name the action
for each result without repeating both constructor names. This
[program](../examples/conditional.ul) exits with status 0 and no output.

```text
function main() -> Exit {
    let enabled = true
    return if enabled {
        Exit::Success()
    } else {
        Exit::Failure()
    }
}
```

## Language rules

The [source grammar](0003-source-and-formatting.md#language-rules) reserves
`true`, `false`, `if` and `else` as whole words. Rename declarations and
module path components that use these exact names. Longer identifiers
such as `if_enabled` remain valid.

Literals construct the corresponding [standard Boolean](0007-bool.md).
Neither literals nor conditionals bring library names into scope.
Explicit imports still govern names such as `Bool` and `not`.

Use `if condition { value } else { alternative }` anywhere an expression
is allowed. Evaluate the condition once. Check both blocks using
[match rules](0005-closed-types.md) and evaluate only the selected block.
The blocks can bind locals and must produce the same type. Report a type
mismatch at the alternative's result. Require a final `else` even in an
`else if` chain. Each `else if` nests in the preceding alternative.

```text
function main() -> Exit {
    let enabled = Exit::Success()
    return if enabled {
        Exit::Success()
    } else {
        Exit::Failure()
    }
}
```

Reject the use of `enabled` as a condition. Only the standard Boolean
type qualifies, even when another type has identical constructors.

## Bootstrap impact

The parser expands literals and conditionals into construction and
matching while preserving the original keyword locations. Resolve the
standard module once per program. The [five Core forms](../adrs/0004-typed-core.md)
already express the result. Both backends can consume the same fixtures
as an equivalent explicit match.

## Alternatives and open questions

An ordinary function would evaluate both arguments under the
[strict call rules](0004-functions.md). Requiring an explicit import for
literals would make their meaning depend on the names in scope.
The [design exploration](../ideas/language/data-types.md#conditionals)
also discusses short-circuit operators, which remain separate work.

## Implementation

- [x] [Specify literals and conditionals](../spec/initial.md#boolean-literals-and-conditionals)
- [x] [Add positive and negative cases](../tests/conformance/initial.md#boolean-literals-and-conditionals)
- [x] [Implement expansion](../src/bootstrap/internal/frontend/parser.go) and [verify lowering](../tests/frontend/conditionals/)
- [x] [Document the example](../src/bootstrap/README.md#use-conditional-expressions)
