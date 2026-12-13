# RFC 0008 — Conditional expressions

Status — Implemented in [PR #13](https://github.com/timo-42/useless-lang/pull/13)

## Motivation and examples

A predicate has two possible results. An expression can name the action
for each result without repeating both constructor names. This
[program](../tests/frontend/examples/conditional.ul) exits with status 0 and no output.

```text
import std::bool::{Bool}

function main() -> Exit {
    let enabled = Bool::True()
    return if enabled {
        Exit::Success()
    } else {
        Exit::Failure()
    }
}
```

## Language rules

The [source grammar](0003-source-and-formatting.md#language-rules) reserves
`if` and `else` as whole words. Rename declarations and
module path components that use these exact names. Longer identifiers
such as `if_enabled` remain valid.

Construct [standard Boolean](0007-bool.md) values with `Bool::True()` and
`Bool::False()` after importing `Bool`. The words `true` and `false` remain
ordinary identifiers. An `if` expression introduces no implicit imports.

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

The parser expands conditionals into matches while preserving keyword
locations. The checker uses the resolved type of the condition, so a
predicate can supply a Boolean without the caller naming its type.
The [five Core forms](../adrs/0004-typed-core.md)
already express the result. Both backends can consume the same fixtures
as an equivalent explicit match.

## Alternatives and open questions

An ordinary function would evaluate both arguments under the
[strict call rules](0004-functions.md). Using ordinary constructors keeps
Boolean values consistent with other closed types and avoids reserving
two more names.
The [design exploration](../ideas/language/data-types.md#conditionals)
also discusses the short-circuit operators added by [RFC 0009](0009-transforms.md).

## Implementation

- [x] [Specify conditional expressions](../spec/initial.md#conditional-expressions)
- [x] [Add positive and negative cases](../tests/conformance/initial.md#conditional-expressions)
- [x] [Implement expansion](../src/bootstrap/internal/frontend/parser.go) and [verify lowering](../tests/frontend/conditionals/)
- [x] [Document the example](../src/bootstrap/README.md#use-conditional-expressions)
