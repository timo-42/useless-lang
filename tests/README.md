# Compiler tests

Run the same programs and expectations against each compiler. The
[Core validation cases](ir/README.md) run separately through each
compiler's own test adapter. Keep implementation-specific tests beside
the implementation.

## Run the suite

With Go 1.24 or newer and Node on PATH, run these commands from the
repository root. The first builds the bootstrap compiler. The second runs
the [shared runner](../tools/test-runner) against that executable.

```sh
out=$(mktemp -d)
(cd src/bootstrap && CGO_ENABLED=0 go build -o "$out/ul" ./cmd/ul)
tools/test-runner --compiler "$out/ul"
```

Pass another compiler's executable path to test the same suite against it.
It must support the [compiler CLI](../src/bootstrap/README.md#build-and-run).
The [Go integration tests](../src/bootstrap/integration/conformance_test.go)
build the bootstrap compiler by default when running
[the full tests](../src/bootstrap/README.md#tests).

Each valid input compiles twice per [target](../adrs/0006-initial-targets.md).
Repeated builds with the same compiler must produce identical bytes. The
runner executes Wasm with Node and inspects the native ELF on all hosts.
Native execution requires Linux AMD64, as used in [CI](../.github/workflows/bootstrap_compiler.yml).

## Add a case

Group cases by language topic under this directory. The runner discovers
each `.ul` file and its matching `.json` file recursively. Both are required.
See the [initial cases](conformance/initial.md) for the behaviors to cover.

- For a program like [success.ul](entry/success.ul), set `compile` to
  `true` and give the expected process `exit` (0 or 1). The runner compares
  `stdout` and `stderr` exactly. Both default to empty strings.
  See [success.json](entry/success.json).
- For invalid source like [unknown.ul](entry/unknown.ul), set `compile` to
  `false` and list the expected errors in `diagnostics` in emission order.
  Each needs a `code`. The optional `at` identifies the last occurrence of
  that text in the original source bytes. Omit it for a file-level error.
  The compiler must exit with 1 and produce no artifact.
  See [unknown.json](entry/unknown.json).
- For a multi-file program, use a directory ending in `.case` containing
  `main.ul`, `main.json` and any imported files. The runner treats the
  directory as one case. A diagnostic's optional `path` is relative to that
  directory and defaults to the entry filename.

## Trace a case to its rules

Use the optional `spec` field for the language rule and `adrs` for engineering
decisions the case exercises directly. The runner checks that references
resolve. They never select a compiler or change the expected result.

```json
{
  "spec": "spec/initial.md#entry-point",
  "adrs": ["0005"],
  "compile": false,
  "diagnostics": [{ "code": "missing_entry" }]
}
```

Here the [entry rule](../spec/initial.md#entry-point) requires a function
named `main`. [ADR 0005](../adrs/0005-diagnostics.md) defines how to report
its absence. Use four-digit strings from the [ADR index](../adrs/index.md).
