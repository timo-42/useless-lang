# Functions and transforms

Each program compares a function with a transform. All five exit with
status 0 and produce no output. To see which expressions run, inspect
`main` before the compiler evaluates it. From the repository root, use
the [bootstrap compiler](../../../../src/bootstrap/README.md#build-and-run).

```sh
"$out/ul" expand tests/frontend/examples/transforms/reorder.ul
```

| Example                                | What to look for in the expansion                                                                                                                 |
| -------------------------------------- | ------------------------------------------------------------------------------------------------------------------------------------------------- |
| [Skip a fallback](skip.ul)             | The call to `eager` evaluates `recover()` even on success. The transform places `recover()` inside the failure branch.                            |
| [Repeat or share work](repeat.ul)      | Count the calls to `check()` in each expression. The function gets one value, `repeat` calls twice, and `share` calls once using a local binding. |
| [Change evaluation order](reorder.ul)  | Both calls supply `left()` first. The function receives arguments in source order. The transform binds `right()` first.                           |
| [Avoid name capture](capture.ul)       | The function has its own scope. The two expansions introduce `saved$1` and `saved$2`. The final read still refers to the caller's `saved`.        |
| [Expand into the caller](expansion.ul) | The function `identity` remains a call in Core. The transform `inline_identity` disappears during lowering.                                       |

The [shared tests](../../../conformance/initial.md#function-and-transform-comparisons)
check the complete Core trees. Exit status alone cannot distinguish
repeated, skipped or reordered pure computations.

## Repeat or share work

In [this program](repeat.ul), compare how often each expression evaluates `check()`.

<!-- example: transforms/repeat.ul -->

## Current limits

[Compile-time type selection](../../../../ideas/language/comptime.md) and
[declaration generation](../../../../ideas/language/macros.md) are exploratory.
The compiler rejects both [passing a type as a value](../../transforms/type_argument.ul)
and [returning a function declaration](../../transforms/declaration.ul).
