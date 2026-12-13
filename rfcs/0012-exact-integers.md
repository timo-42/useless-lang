# RFC 0012 — Exact integers and comparisons

Status — Draft (implemented in the bootstrap pending review)

## Motivation and examples

A lexer needs to count bytes, compare offsets with the input length and
accumulate decimal digits. A single exact integer type lets these operations
work the same way on every target. This proposal takes the first step of
the [integers and overflow idea](../ideas/language/integers.md).

The [counter example](../tests/frontend/examples/integers.ul) advances an immutable counter to the end of a
42-byte input. Offset 41 is valid and offset 42 is past the last byte.
The program returns status 0 with no output.

<!-- example: integers.ul -->

The example checks an index numerically. Collection access, loops and
mutable bindings remain outside this proposal.

## Language rules

### Values and names

Supply `Int` in every file under the same module name and public signature
rules as [`Exit`](../spec/initial.md#modules-and-imports). A declaration or
import that already uses this name at module scope will need renaming.
`Int` has no type parameters or constructors. Reject constructor calls on
`Int` and matches with an `Int` subject. Use comparisons and
[conditionals](0008-conditionals.md) to distinguish integer values.

An `Int` denotes a mathematical integer. Literals and arithmetic results
have no target-dependent width. For example, `9223372036854775807 + 1`
equals `9223372036854775808` on both targets. There are no implicit
conversions. An `Int` can appear in fields and as a type argument, as in
`Option[Int]`. An [opaque type parameter](0011-generic-functions-and-transforms.md)
does not support integer operators even if every caller supplies `Int`.

### Syntax and formatting

Extend [the expression grammar](../spec/initial.md#source-and-formatting)
by adding `integer` to `primary` and replacing `conjunction` as follows.
Keep the existing `or` production.

```text
conjunction = comparison { "and" comparison }
comparison  = sum [ relation sum ]
relation    = "==" | "!=" | "<" | "<=" | ">" | ">="
sum         = product { ( "+" | "-" ) product }
product     = unary { "*" unary }
unary       = "-" unary | primary
integer     = digit { digit }
digit       = "0" | "1" | "2" | "3" | "4" | "5" | "6" | "7" | "8" | "9"
```

Read the longest operator token, including the existing `->`. Read a
maximal run of ASCII digits in base ten. Leading zeros are allowed, so
`010` means ten. A minus sign is a separate operator. `-0` equals `0`.
Format binary operators with one space on each side and prefix minus
against its operand. Preserve literal digits and explicit grouping.

Prefix minus binds most tightly. Multiplication comes next, then addition
and subtraction, then comparisons, then `and` and finally `or`. Binary
arithmetic associates to the left. For example, `10 - 2 * 3 - 1` is 3.
A comparison permits only one relation at its level of grouping.

### Types and evaluation

| Expression                           | Operand types | Result | Meaning                          |
| ------------------------------------ | ------------- | ------ | -------------------------------- |
| `-x`                                 | `Int`         | `Int`  | Additive inverse                 |
| `x + y`, `x - y`, `x * y`            | `Int`, `Int`  | `Int`  | Exact sum, difference or product |
| `x == y`, `x != y`                   | `Int`, `Int`  | `Bool` | Equal or unequal values          |
| `x < y`, `x <= y`, `x > y`, `x >= y` | `Int`, `Int`  | `Bool` | Usual mathematical order         |

Evaluate each operand once, left to right, whenever the operator expression
is evaluated. Comparisons produce the [standard Boolean type](0007-bool.md)
even without an import. Writing the type name `Bool` still requires it
in scope. Integer operators are built in and cannot be overloaded.
[Short-circuit evaluation](0009-transforms.md) still applies to `and`
and `or`. For example, `x >= 0 and x < limit()` skips `limit()` for a
negative `x`.

### Diagnostics

Reject [a chained comparison](../tests/frontend/integers/chain.ul)
with `chained_comparison` at the second `<`. For `0 < offset < 42`,
suggest `0 < offset and offset < 42`.

Report `type_mismatch` at a non-integer operand, including the expected
and actual types in the [diagnostic](../adrs/0005-diagnostics.md).
For `1 + (2 < 3)`, the right operand has type `Bool`. For `if 1`, the
existing condition check expects `Bool` and finds `Int`.

## Bootstrap impact

The Go bootstrap must support integers before a self-hosted lexer can use
them. Earlier compilers can still build sources that avoid the new syntax
and type. Keep the existing standard modules usable during this transition.

[Proposed ADR 0012](../adrs/0012-integer-core.md) adds two expression forms to
[ADR 0004](../adrs/0004-typed-core.md). A proposed [Core](../docs/core/README.md)
tree for `41 + 1` is

```json
["Prim", "int.add", [["Int", "41"], ["Int", "1"]]]
```

Encode integer values as canonical decimal strings to avoid JSON number
precision loss. Use `0` for zero and omit leading zeros and positive signs.
Allow a minus sign only for negative values. Have the validator reject
noncanonical literals, unknown primitives, wrong arity and non-`Int`
operands. `int.add`, `int.sub` and `int.mul` return `Int`. `int.eq` and
`int.lt` return the standard `Bool`. All five primitives take two operands.

Lower negation to subtraction from zero. Derive `!=` and `>=` by negating
equality and less-than respectively. For `a > b` and `a <= b`, bind `a`
then `b` with fresh Core lets before comparing the saved values in reverse
order. Negate the result for `<=`. Boolean negation can use a Core match.

The [bootstrap evaluator](../src/bootstrap/internal/backend/evaluate.go)
can use Go's `math/big.Int` with a fresh destination for each operation
to preserve immutable bindings. It evaluates closed, acyclic programs
before [emitting either artifact](../adrs/0008-entry-artifacts.md), so
neither emitter needs an integer runtime yet. Runtime inputs will require
a representation and allocation strategy on each target.

## Alternatives and open questions

- A checked fixed-width type simplifies native storage but requires an
  overflow decision for every counter. Defer bounded types, explicit
  conversions and overflow policies to a separate proposal.
- Division and remainder need rules for zero divisors and negative
  operands. Defer them along with bitwise operations.
- Should source literals reject redundant leading zeros to catch mistaken
  octal notation? This draft treats every digit sequence as decimal.
- Repeated squaring can exhaust compiler memory even in an acyclic program.
  How should the compiler report resource exhaustion while preserving
  exact results for successful evaluations?

## Implementation

- [ ] Record the review outcome and update the [accepted specification](../spec/index.md) on acceptance.
- [x] Add [positive and negative conformance cases](../tests/conformance/initial.md#exact-integers-and-comparisons).
- [x] Test [invalid Core](../tests/backend/invalid/) and [both targets](../tests/backend/integers/).
- [x] Implement [source processing](../src/bootstrap/internal/frontend/), [validation](../src/bootstrap/internal/core/validate.go) and [evaluation](../src/bootstrap/internal/backend/evaluate.go).
- [x] Publish the [tested example](../tests/frontend/examples/integers.ul) and [Core guide](../docs/core/lowering.md#exact-integers-and-comparisons).
