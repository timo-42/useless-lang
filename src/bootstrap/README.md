# Bootstrap compiler

The [Go bootstrap compiler](../../adrs/0007-go-bootstrap.md) implements
[the first program](../../rfcs/0002-first-program.md). It accepts a single
file containing one optionally public `main` function returning
`Exit::Success()` or `Exit::Failure()`. Bindings, calls to helpers, user
types, matches, imports and formatting remain future work.

## Build and run

Use Go 1.24 or newer. From the repository root, build in a temporary directory
and compile [the example](../../examples/first.ul) for both targets.

```sh
out=$(mktemp -d)
(cd src/bootstrap && CGO_ENABLED=0 go build -o "$out/ul" ./cmd/ul)
"$out/ul" compiler --target wasm examples/first.ul -o "$out/first.wasm"
"$out/ul" compiler --target linux-amd64 examples/first.ul -o "$out/first"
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
Compile [the failure case](../../tests/run-pass/failure.ul) instead to
observe status 1. Check compilation succeeded before running an output.
Failed compilation leaves any previous artifact in place.

## Diagnostics

The compiler exits with 0 on success, 1 for invalid source and 2 for usage,
file or internal errors. It reports the first source error on standard
error. Use `--diagnostics jsonl` for a structured diagnostic.

```sh
"$out/ul" compiler --target wasm --diagnostics jsonl tests/compile-fail/unknown.ul -o "$out/bad.wasm"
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

The frontend lexes and parses source, checks the signature and resolves
the constructor. Both [emitters](../../adrs/0008-entry-artifacts.md) consume
[validated Core](../../adrs/0004-typed-core.md). Compilation uses only the
Go standard library.
