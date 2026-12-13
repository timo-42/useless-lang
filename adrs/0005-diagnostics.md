# ADR 0005 — Produce structured compiler diagnostics

Status — Proposed

Date — 2026-12-13

## Context

An agent fixing a missing match branch needs the location and missing
constructor names. A human reviewer needs the same information in a readable
message. Both compiler stages should support the same repair workflow.

## Options

- Emit prose directly from each check. Tools would have to parse messages
  that change when we improve the wording.
- Produce one diagnostic record and render it as text or machine-readable
  output. This requires maintaining stable fields across compiler stages.

## Decision

Propose one record per diagnostic with a stable code, phase, severity,
message, primary location and structured details. Identify source locations
by source-root-relative path and a zero-based, half-open byte range in the
original file. Use a file-level location when no token exists.

For example, the [missing branch example](../rfcs/0005-closed-types.md)
would identify the match expression, use code `missing_case` and include
`Check::Cancelled` in the list of missing constructors. Order the list by
constructor declaration order.

Render readable text by default and offer one JSON object per line for
tools. Write diagnostics to standard error. Sort by path, start byte, end
byte and code, placing file-level errors first within each file. Break ties
by the canonical rendering of the remaining fields.

## Consequences

Compile-fail tests can compare codes, locations and details across compiler
stages while allowing better prose. Include fixtures with multibyte comments
and CRLF to catch offsets computed on normalized text. The exact CLI option
and record encoding need agreement before tools depend on them.

## References

- [Suite CLI](0002-suite-cli.md)
- [Design goals](0003-language-design-goals.md)
- [Source text](../rfcs/0003-source-and-formatting.md)
- [Compiler tests](../tests/README.md)
