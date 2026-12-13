# RFC 0004 — Functions and immutable bindings

Status — Draft

## Motivation and examples

A named function lets an agent extract a calculation while keeping its input
and output types visible. This [program](0002-first-program.md) exits with
status 0 and produces no output.

```text
function first(left: Exit, right: Exit) -> Exit {
    left
}

function main() -> Exit {
    let result = first(Exit::Success(), Exit::Failure())
    result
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
- A block ends with one expression. Its value is the block result. Reject a
  function whose body result differs from the declared result type.
- For this first subset, reject cycles in the function call graph, including
  calls in unselected branches. Report the chain of calls forming the cycle.

```text
function identity(value: Exit) -> Exit {
    value
}

function main() -> Exit {
    identity()
}
```

Reject the call to `identity` because it expects one argument and received zero.

## Bootstrap impact

Direct calls and immutable locals suffice for the first helper functions.
The subset cannot yet traverse an arbitrarily deep syntax tree. The
self-hosted parser will need a separate decision on repeated computation.
Check evaluation order with a compiler trace until programs can observe it.

## Alternatives and open questions

Explicit local type annotations would repeat the result of a named call.
Requiring types at function boundaries keeps each body independently
checkable. Should a local binding also be allowed to hide a module name?

## Implementation

- [ ] Link updated specification
- [ ] Add positive and negative conformance cases
- [ ] Implement and test affected stages
- [ ] Update examples and documentation
