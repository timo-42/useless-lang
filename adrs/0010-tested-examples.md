# ADR 0010 — Test every runnable example

Status — Accepted

Date — 2026-12-13

## Context

Readers run programs directly from [examples](../examples/README.md).
A copied test can keep passing after an example breaks. A multi-file
program can also leave a helper behind when an import changes.

## Options

- Check selected examples by hand. New files can escape review.
- Compare examples with copies in the frontend suite. This duplicates
  sources and misses differences in import resolution.
- Run the published files as shared frontend and CLI cases and check
  which source files the compiler actually reads.

## Decision

Every `.ul` file under `examples/` must be a registered entry or a module
read while compiling a registered entry. Register each runnable program
in [the example manifest](../tests/examples.json) and point it to a
complete Core fixture under `tests/backend/`. Reuse an existing tree
when the programs lower identically. Keep diagnostics and intentionally
invalid programs in the test suites.

Follow [ADR 0009](0009-shared-core-tests.md). Check the actual example
against expected Core, test that Core independently on both targets and
compile and execute the example through the CLI. Require the expected
exit status and exact output. CI must fail on missing entries, untested
sources, invalid expectations or mismatched results.

## Consequences

Adding an example requires its expectation in the same change.
Dependencies need no separate entry unless they are also runnable
programs. A file in an example directory does not count as tested merely
because another file there ran. The documentation site renders the same
source files that CI tested. Provisional syntax in ideas and incomplete
Markdown fragments remain outside the executable suite.

## References

- [How to test every example](../tests/README.md#test-every-example)
- [Initial targets](0006-initial-targets.md)
- [Entry artifacts](0008-entry-artifacts.md)
