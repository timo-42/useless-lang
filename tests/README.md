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
The machine-readable fixture format and runner remain open.
