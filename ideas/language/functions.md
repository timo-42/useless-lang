# Functions, patterns and control flow

Status — Idea

How do closures, partial calls, recursion and loops fit together?

The [function rules](../../rfcs/0004-functions.md) limit calls to an acyclic graph. A recursive descent parser soon runs into mutually recursive functions. Compare a parser that calls itself for a nested expression with one that keeps an explicit stack and loops. Both should diagnose excessive nesting at the same input location.

## Recursion and ordered clauses

One possible spelling combines a signature with ordered patterns.

```text
function factorial(number: Integer) -> Integer
    case 0 => 1
    case value => value * factorial(value - 1)
```

This example needs a nonnegative input. Exhaustiveness alone cannot prove termination. A negative argument still matches the second clause. An alternative is to keep the language’s single function body and put an explicit match inside it.

Try constructors, tuples, integer literals and nested patterns. Evaluate a guard only after matching its pattern. Count only unguarded branches toward coverage. Report a clause hidden by an earlier unconditional match at its own location. Lower nested patterns to simple matches while evaluating the input once.

## Functions as values

Consider passing a function to a token visitor. A partial application such as `report(source)` could supply the first argument of `report(source, token)` and return a function awaiting the token. This makes a missing argument harder to diagnose. Compare an explicit closure with implicit partial application and test an accidental omission in an existing call.

Under the [ownership experiment](memory-management.md), a closure could copy small values and move owned buffers into its environment. A returned closure cannot retain a call-scoped borrow. Should a callback invoked before return get an exception? Forbid borrowed captures altogether in the simpler variant. Measure the extra copying or argument passing this causes.

The [larger Core](../compiler/typed-core.md) could represent a zero-argument function as a function taking Unit and multi-argument calls as nested applications. Check that the argument order and timing of effects survive translation, especially if evaluating an intermediate application can itself fail.

## Iteration and early exits

Compare immutable recursion with a mutable local cursor, assignment, a loop and explicit break, continue and return. A loop translated into tail calls needs bounded stack use even without optimization. Test a million tokens and a deep expression separately. Trace the order of cursor advances, condition checks and [cleanup](error-handling.md) on every exit.
