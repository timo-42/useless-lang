# ADR 0010 — Test every runnable example

Status — Accepted

Date — 2026-12-13

## Context

A copied test can keep passing after an example breaks. A separate
manifest also repeats the mapping from source programs to Core trees
that the frontend suite already maintains.

## Options

- Keep examples in a separate directory and register them with the test
  runner. This requires a second way to discover the same kind of test.
- Publish a section of the shared frontend suite. The directory selects
  programs for readers and the usual fixtures define their behavior.

## Decision

Every runnable example in the documentation must come from the
[examples section](../tests/frontend/examples/README.md) of the shared
frontend suite. Store each program once, alongside its JSON expectation.
The documentation builder renders those files directly as pages and
can include them in guides. Keep invalid cases outside this section.

Follow [ADR 0009](0009-shared-core-tests.md). Compare each source program
with its expected Core, test that Core independently on both targets
and run the program through the CLI. Check exit status and exact output.
For multi-file examples, verify that compilation reads every helper.

## Consequences

Adding an example uses ordinary fixture discovery. A compiler needs no
separate example manifest or runner. Documentation authors can link to
or embed a tested program without copying it. Provisional syntax in ideas
and incomplete Markdown fragments remain outside the executable suite.

## References

- [How to test every example](../tests/README.md#test-every-example)
- [Initial targets](0006-initial-targets.md)
- [Entry artifacts](0008-entry-artifacts.md)
