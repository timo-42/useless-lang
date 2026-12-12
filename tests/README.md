# Compiler tests

Keep tests independent of compiler internals so both implementations can run
the same programs.

- `conformance/` checks rules from the specification.
- `compile-fail/` checks rejection of invalid programs and diagnostics.
- `run-pass/` checks execution results for complete programs.
- `regression/` preserves reproductions of fixed bugs.

The fixture format and test runner are undecided.
