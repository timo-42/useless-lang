# RFC 0004 — Functions and immutable bindings

Status — Accepted

## Motivation and examples

A named function lets an agent extract a calculation while keeping its input
and output types visible. This [program](0002-first-program.md) exits with
status 0 and produces no output.

```text
function first(left: Exit, right: Exit) -> Exit {
    return left
}

function main() -> Exit {
    let result = first(Exit::Success(), Exit::Failure())
    return result
}
```

## Language rules

- Every parameter and function result has a declared type. Function names
  are visible throughout their module regardless of declaration order.
- A call names a function and supplies exactly one argument per parameter.
  Check each argument against the corresponding type. Conversions must be
  explicit. A type mismatch is an error at the argument.
- Evaluate all arguments once from left to right before entering the body,
  including the unused second argument above.
- Evaluate each `let` initializer once in source order. The immutable name
  takes the initializer's type and becomes visible after the initializer.
  Reject a repeated parameter or a binding that hides a visible local name.
- After zero or more bindings, every function body must end with exactly
  one `return` followed by an expression. Evaluate that expression once
  and return its value to the caller. Reject a result whose type differs
  from the declared result type.
- Only a function body can contain `return`, in that final position.
  A [match branch](0005-closed-types.md) ends with an expression whose
  value becomes the value of the match. In `return match`, the function
  returns that value.
- For this first subset, reject cycles in the function call graph, including
  calls in unselected branches. Report the chain of calls forming the cycle.

```text
function identity(value: Exit) -> Exit {
    return value
}

function main() -> Exit {
    return identity()
}
```

Reject the call to `identity` because it expects one argument and received zero.

```text
function main() -> Exit {
    Exit::Success()
}
```

Reject the bare expression at `Exit` and suggest inserting `return` before
it. A bare `return` without a result expression is also invalid.

## Bootstrap impact

The [grammar](0003-source-and-formatting.md) lets the parser enforce the
position of `return`. The [typed Core](../adrs/0004-typed-core.md) can
use the returned expression directly as the body after the bindings.

Direct calls and immutable locals suffice for the first helper functions.
The subset cannot yet traverse an arbitrarily deep syntax tree. The
self-hosted parser will need a separate decision on repeated computation.
Check evaluation order with a compiler trace until programs can observe it.

## Alternatives and open questions

An implicit result would let function bodies and match branches share one
grammar rule. A required `return` makes the function exit visible and gives
editors a consistent place to insert bindings. Early returns would require
a separate control-flow proposal.

Explicit local type annotations would repeat the result of a named call.
Requiring types at function boundaries keeps each body independently
checkable. Should a local binding also be allowed to hide a module name?

## Implementation

- [x] [Specify functions and bindings](../spec/initial.md#functions-and-bindings)
- [x] [Add positive and negative conformance cases](../tests/conformance/initial.md#functions-and-bindings)
- [ ] Implement and test affected stages
- [ ] Update examples and documentation
