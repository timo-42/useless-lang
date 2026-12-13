# RFC 0009 — Expression transforms and short-circuit operators

Status — Implemented in [PR #14](https://github.com/timo-42/useless-lang/pull/14)

## Motivation and examples

A library author can use a typed template to place an expression inside a
branch. The explicit `transform` marker tells readers that ordinary
[argument evaluation](0004-functions.md) does not apply. This
[program](../tests/frontend/examples/transforms.ul) exits with status 0 and no output.
The override skips the conjunction and the transform skips the fallback.

```text
import std::bool::{Bool}

transform unless(condition: Bool, fallback: Exit) -> Exit {
    return if condition {
        Exit::Success()
    } else {
        fallback
    }
}

function main() -> Exit {
    let enabled = Bool::True()
    let ready = Bool::False()
    let override = Bool::True()
    return transform unless(override or enabled and ready, Exit::Failure())
}
```

## Language rules

Reserve `transform`, `infix`, `and` and `or` as whole words in the
[source grammar](0003-source-and-formatting.md). Existing identifiers
using those spellings need renaming. Parse every file independently of
its imports. A transform has a typed signature and a body with the same
rules as a function. Apply [module visibility](0006-modules.md) and
require explicit imports for calls across files.

Check the body in its defining module and all arguments at the invocation.
Substitute an argument at each use of its parameter. Preserve the argument's
original bindings and give introduced names fresh identities. A transform
can evaluate an argument zero times, once or repeatedly. Bind it with
`let` inside the transform when the result should be shared.

```text
transform identity(value: Exit) -> Exit {
    return value
}

function main() -> Exit {
    return identity(Exit::Success())
}
```

Report `transform_required` at the call to `identity`. Write
`transform identity(Exit::Success())` to request expansion. Reject cycles
through functions or transforms even in skipped branches.

Only the bundled [Boolean module](../src/std/bool.ul) may define the
two standard infix transforms. Its declarations determine which operands
execute. The grammar fixes spelling and precedence. Both operators
associate to the left, and `a or b and c` groups as `a or (b and c)`.
Parentheses permit other groupings. Both operands must have the standard
[Boolean type](0007-bool.md). The left executes once. Only a true left
operand of `and` or a false left operand of `or` requires the right operand.

## Bootstrap impact

Expand checked templates while lowering to the existing [typed Core](../adrs/0004-typed-core.md).
The compiler executes no user code during substitution. Limit expansion
depth and work to bound duplication even for acyclic templates. Preserve
source locations for definition and invocation errors. Use `ul expand`
to inspect the result before evaluation.

## Alternatives and open questions

The [macro exploration](../ideas/language/macros.md) considers allowing
imported grammar. Fixed calls keep syntax tooling independent of imports.
The [operator exploration](../ideas/language/custom-operators.md) considers
user-defined precedence. Future infix forms require a separate grammar
decision. Ordinary functions remain strict.

## Implementation

- [x] [Specify transforms](../spec/initial.md#expression-transforms) and [Boolean operators](../spec/initial.md#short-circuit-boolean-expressions)
- [x] [Add shared cases](../tests/conformance/initial.md#expression-transforms)
- [x] [Implement expansion](../src/bootstrap/internal/frontend/lower.go)
- [x] [Document inspection](../src/bootstrap/README.md#inspect-transforms)
