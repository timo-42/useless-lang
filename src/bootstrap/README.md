# Bootstrap compiler

The [Go bootstrap compiler](../../adrs/0007-go-bootstrap.md) implements
the [initial language](../../spec/initial.md), including functions, bindings,
closed types, matches and explicit file imports. It also supports the
[draft integer operators](../../rfcs/0012-exact-integers.md).

## Build and run

Use Go 1.24 or newer. From the repository root, build in a temporary directory
and compile [the example](../../tests/frontend/examples/first.ul) for both targets.

```sh
out=$(mktemp -d)
(cd src/bootstrap && CGO_ENABLED=0 go build -o "$out/ul" ./cmd/ul)
"$out/ul" compiler --target wasm tests/frontend/examples/first.ul -o "$out/first.wasm"
"$out/ul" compiler --target linux-amd64 tests/frontend/examples/first.ul -o "$out/first"
```

With Node installed, run the Wasm module on the development host.

```sh
node tools/run-wasm.mjs "$out/first.wasm"
echo "$?"
```

On Linux AMD64, run the executable directly.

```sh
"$out/first"
echo "$?"
```

Both programs produce no output. The shell prints their exit status, 0.
Compile [the failure case](../../tests/frontend/failure.ul) instead to
observe status 1. Check compilation succeeded before running an output.
Failed compilation leaves any previous artifact in place.

## Compile a program with imports

The entry file's directory is the source root. An import such as
`import checks::result::{passed}` loads `checks/result.ul` from that root
and selects its public declaration `passed`. The same root applies to
imports in every dependency.

```sh
"$out/ul" compiler --target wasm tests/frontend/examples/modules.case/main.ul -o "$out/modules.wasm"
node tools/run-wasm.mjs "$out/modules.wasm"
```

See the [entry file](../../tests/frontend/examples/modules.case/main.ul) and its
[dependency](../../tests/frontend/examples/modules.case/checks/result.ul). The example exits
with status 0.

## Work with exact integers

The [counter example](../../tests/frontend/examples/integers.ul) uses
`Int` for offsets and lengths. Arithmetic uses exact values during
compilation. Comparisons produce the standard Boolean type.

```sh
"$out/ul" format tests/frontend/examples/integers.ul
"$out/ul" expand tests/frontend/examples/integers.ul
```

`ul format INPUT` parses one file and writes formatted source to standard
output. It preserves grouping, comments and literal digits. `ul expand`
displays canonical literals and primitive operations after lowering.

## Use Booleans

The compiler embeds [the standard library](../std/bool.ul) at build time.
An explicit `import std::bool::{Bool, not, xor}` selects the bundled module
even if a local `std/bool.ul` exists. Rebuild the compiler after editing
the library.

The [Boolean example](../../tests/frontend/examples/bool.ul) matches the exclusive
disjunction of a value and its opposite. It exits with status 0.

```sh
"$out/ul" compiler --target wasm tests/frontend/examples/bool.ul -o "$out/bool.wasm"
node tools/run-wasm.mjs "$out/bool.wasm"
```

## Use generic data types

The [optional setting](../../tests/frontend/examples/option.ul) imports
`std::option::{Option}`. Write `Option[Bool]::Some(Bool::True())` to supply a
value or `Option[Bool]::None()` to omit it. In a match, write
`case Option::Some(value)` because the subject fixes the type of `value`.

The [result example](../../tests/frontend/examples/result.ul) combines
`std::result::{Result}` with `Option` to distinguish an error, a missing
value and a present value.

<!-- example: result.ul -->

## Choose when to evaluate a default

Import `std::option::{Option, unwrap_or}` and write
`transform unwrap_or[Exit](setting, recover())` to call `recover()`
only when the setting is absent. An ordinary generic function evaluates
both arguments before entering its body.

Expand the [comparison program](../../tests/frontend/examples/defaults.ul)
to see the two recovery calls in different positions.

```sh
"$out/ul" expand tests/frontend/examples/defaults.ul
```

A [generic transform for results](../../tests/frontend/examples/recover_result.ul)
can use separate parameters for the success and error types.

<!-- example: recover_result.ul -->

## Bind Boolean values with let

In the [variables example](../../tests/frontend/examples/variables.ul), each `let` creates
an immutable local. The compiler infers `Bool` from the initializer.

```text
let muted = Bool::False()
let sound_enabled = not(muted)
let expected = Bool::True()
let matches = equal(sound_enabled, expected)
```

The final `match` turns `matches` into an exit status. Sound is enabled,
so the program exits with 0. Change only `muted` to `Bool::True()` and
recompile to get status 1.

```sh
"$out/ul" compiler --target wasm tests/frontend/examples/variables.ul -o "$out/variables.wasm"
node tools/run-wasm.mjs "$out/variables.wasm"
echo "$?"
```

## Use conditional expressions

The [conditional example](../../tests/frontend/examples/conditional.ul) imports `Bool`
from `std::bool` and constructs the condition with `Bool::True()`.
Each branch ends in a value.
Use the result in a binding, as an argument or after `return`.

```text
let enabled = Bool::True()
return if enabled {
    Exit::Success()
} else {
    Exit::Failure()
}
```

The example exits with status 0. Changing `Bool::True()` to
`Bool::False()` selects the alternative and gives status 1. An `else if` chain needs a final `else`.

## Inspect transforms

[Compare functions and transforms](../../tests/frontend/examples/transforms/README.md)
to see which arguments run, how often they run and in which order.

The [example](../../tests/frontend/examples/transforms.ul) declares a typed `unless`
transform. Its fallback expression is evaluated only if the condition
fails. The standard library implements `and` and `or` with the same
mechanism. The expression `override or enabled and ready` tests the
override first and skips the conjunction when the override is true.

```sh
"$out/ul" expand tests/frontend/examples/transforms.ul
"$out/ul" compiler --target wasm tests/frontend/examples/transforms.ul -o "$out/transforms.wasm"
node tools/run-wasm.mjs "$out/transforms.wasm"
```

The example exits with status 0. The inspection command prints expanded
function bodies before evaluation, including imported helpers, resolved
names and generated binders. This display is for inspection and may use
names and blocks outside the source grammar.

## Diagnostics

The compiler exits with 0 on success, 1 for invalid source and 2 for usage,
file or internal errors. It reports the first source error on standard
error. Use `--diagnostics jsonl` for a structured diagnostic.

```sh
"$out/ul" compiler --target wasm --diagnostics jsonl tests/frontend/unknown.ul -o "$out/bad.wasm"
```

Expect `unknown_constructor` at `Unknown`. Locations are relative to the
input directory. Text locations use `path:start:end`. Both formats use
zero-based byte offsets with an exclusive end. File-level errors omit the
span. See [ADR 0005](../../adrs/0005-diagnostics.md).

## Tests

Run the [shared cases](../../tests/README.md) with Node on PATH.

```sh
(cd src/bootstrap && CGO_ENABLED=0 go test -count=1 -v ./...)
```

The frontend parses each imported file, resolves declarations and checks
types and cycles across the reachable modules. It expands transforms and lowers types and functions
to a [Core program](../../docs/core/representation.md) before optimization.
Both [emitters](../../adrs/0008-entry-artifacts.md) validate that program
and evaluate its pure, acyclic entry to determine the exit status at
compile time. Compilation uses only the Go standard library.
