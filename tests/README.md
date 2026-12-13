# Compiler tests

A `.ul` file contains Useless source. A `.core` file contains a single
[JSON S-expression](../docs/core/representation.md). A matching `.json`
file gives the expected result for either input.

| Suite    | Input                                  | Expected result                                                                    |
| -------- | -------------------------------------- | ---------------------------------------------------------------------------------- |
| Frontend | [first.ul](frontend/examples/first.ul) | [first.json](frontend/examples/first.json) points to the expected Core tree.       |
| Backend  | [success.core](backend/success.core)   | [success.json](backend/success.json) gives the process status and optional output. |

## Choose the test suite

Follow [ADR 0009](../adrs/0009-shared-core-tests.md) for new behavior and
regressions. Keep inputs and expected results portable across compilers.

| Behavior                                                | Shared fixtures                                                                                                                                                             |
| ------------------------------------------------------- | --------------------------------------------------------------------------------------------------------------------------------------------------------------------------- |
| Valid source, including standard library calls          | Pair a [source case](frontend/examples/bool.json) with a complete [Core tree](backend/bool/logic.core) and [runtime expectation](backend/bool/logic.json). Run both stages. |
| Invalid source                                          | Record [diagnostics](frontend/unknown.json) in the frontend suite.                                                                                                          |
| Core validation or emission without a source equivalent | Supply Core and a backend expectation, including [rejection cases](backend/invalid/README.md).                                                                              |

A compiler adapter reads fixtures, invokes its stages and compares results.
Keep individual scenarios and assertions about program behavior in the
fixtures. Run CLI conformance in addition to the stage tests.

## Run the stage tests

Run the [bootstrap adapter](../src/bootstrap/integration/core_test.go)
from the repository root with Go 1.24 or newer and Node on PATH.

```sh
(cd src/bootstrap && CGO_ENABLED=0 go test -count=1 -v ./integration -run '^Test(Frontend|Backend|CoreShape)$')
```

The frontend test compares the complete lowered program with the decoded tree.
Whitespace and JSON formatting do not affect the comparison. The backend
test loads the same tree directly, emits both targets and checks their
behavior independently of lowering. For [invalid Core](backend/invalid/README.md), both targets must reject
the program before producing any bytes.

## Run end-to-end conformance tests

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

Group cases by topic within `frontend/` or `backend/`.
Each suite discovers input and expectation pairs recursively.
See the [initial cases](conformance/initial.md) for the behaviors to cover.

- For valid source, set `compile` to `true` and `core` to the relative path
  of a file under `backend/`, such as `../backend/success.core`. The
  end-to-end runner uses the backend expectation for the resulting binary.
  It only invokes the compiler CLI. A compiler can run this suite before
  it has a Core adapter.
- In the backend expectation, give the expected process `exit` (0 or 1).
  Both suites compare `stdout` and `stderr` exactly. Both default to empty
  strings. For invalid Core, use `{"reject": true}` as the entire backend
  expectation. Runtime expectations belong exclusively to backend cases.
- For invalid source like [unknown.ul](frontend/unknown.ul), set `compile` to
  `false` and list the expected errors in `diagnostics` in emission order.
  Each needs a `code`. The optional `at` identifies the last occurrence of
  that text in the original source bytes. Omit it for a file-level error.
  The compiler must exit with 1 and produce no artifact.
  See [unknown.json](frontend/unknown.json).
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

## Test every example

Under [ADR 0010](../adrs/0010-tested-examples.md), the documentation
publishes the [examples section](frontend/examples/) of the frontend suite.
Add a valid case there using the same rules as any other frontend test.
For example, [first.json](frontend/examples/first.json) pairs
[first.ul](frontend/examples/first.ul) with [success.core](backend/success.core).
Reuse an existing Core tree when it matches exactly. For a multi-file case,
import every helper from the entry program, directly or transitively.

Link the source from the [examples guide](frontend/examples/README.md).
To include a complete program in HTML, put `<!-- example: transforms/repeat.ul -->`
on its own line with a path relative to `tests/frontend/examples/`.
Keep a Markdown link alongside it for readers on GitHub.

Run the full suite from the repository root with Go and Node installed.

```sh
(cd src/bootstrap && CGO_ENABLED=0 go test -count=1 -v ./integration)
```

## Formatter fixtures

Pair each [formatter input](format/integers.ul) with its
[expected text](format/integers.expected) in `tests/format/`.
The integration adapter checks that formatting either file yields the
expected bytes, including the final newline.
