# Compiler tests

Keep tests independent of compiler internals so both implementations can run
the same programs.

- `conformance/` checks rules from the specification.
- `compile-fail/` checks rejection of invalid programs and diagnostics.
- `run-pass/` checks execution results for complete programs.
- `regression/` preserves reproductions of fixed bugs.

The [initial conformance cases](conformance/initial.md) specify inputs and
expected outcomes. The machine-readable fixture format and runner remain open.
