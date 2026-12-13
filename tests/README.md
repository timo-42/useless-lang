# Compiler tests

Keep tests independent of compiler internals so both implementations can run
the same programs.

- `conformance/` checks rules from the specification.
- `compile-fail/` checks rejection of invalid programs and diagnostics.
- `run-pass/` checks execution results for complete programs.
- `regression/` preserves reproductions of fixed bugs.

The [initial conformance cases](conformance/initial.md) specify inputs and
expected outcomes. Run valid programs as native Linux AMD64 executables and
through a WebAssembly command host. Check each result against the expected
status and output for [both targets](../adrs/0006-initial-targets.md).

## First executable suite

The [entry manifest](conformance/entry.json) contains repository-relative
paths. Each `run` case records the expected process status. Each `reject`
case gives the diagnostic code and optionally the last occurrence of a
token to highlight. Omitting `at` requires a file-level diagnostic.

The [Go runner](../src/bootstrap/integration/entry_test.go) builds the CLI,
compiles each valid input twice per target and compares the bytes. It runs
Wasm with Node and inspects the native ELF on all hosts. Native execution
runs on Linux AMD64 in [GitHub Actions](../.github/workflows/bootstrap_compiler.yml).
See [local test instructions](../src/bootstrap/README.md#tests).
