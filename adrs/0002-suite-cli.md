# ADR 0002 — Use one `ul` binary with subcommands

Status — Accepted

Date — 2026-12-12

## Context

The compiler and formatter need command names that users can recognize
as part of the Useless Language suite. [ADR 0001](0001-language-name.md)
established `ul` as the language abbreviation.

## Options

- Give each tool its own executable name.
- Use `ul` as a single executable and select the tool with a subcommand.

## Decision

The language suite uses a single executable, `ul`, with subcommands such as
`ul compiler` and `ul format`.

## Consequences

Users need only one executable on their path. The suite must dispatch
each subcommand to the corresponding tool. Scripts can keep invoking
`ul compiler` as the project moves from the bootstrap compiler to the
self-hosted compiler.

## References

- [ADR 0001 — Name the language Useless Language (ul)](0001-language-name.md)
- [Project roadmap](../ROADMAP.md)
