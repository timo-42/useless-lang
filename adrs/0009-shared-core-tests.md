# ADR 0009 — Share typed Core fixtures across compiler stages

Status — Proposed

Date — 2026-12-13

## Context

[ADR 0004](0004-typed-core.md) asks the validator to catch compiler bugs.
A source program cannot directly exercise a dangling constructor identity
because resolution should reject the program before lowering. Both the Go
bootstrap and the self-hosted compiler need tests at this boundary.

## Options

- Write independent validator tests in each compiler. The suites can drift
  as the language grows.
- Compare serialized compiler output. This ties tests to choices such as
  declaration numbering and how the compiler represents local bindings.
- Share inputs and expected validation outcomes. Each compiler needs a
  small adapter and can keep its own representation.

## Decision

Use a validated typed IR in both compilers. Share the five Core forms and
validation rules from [ADR 0004](0004-typed-core.md). Keep storage, lowering,
transformations and diagnostics private to each implementation.

Use one [JSON S-expression](../docs/core/representation.md) per `.core`
file. Store expectations in matching `.json` files. Use symbolic identities
and ordered operands so test adapters can compare trees independently of
whitespace and each compiler's internal numbering.

Every build lowers source to a complete Core program before optimization.
Both targets validate that program before evaluating or emitting it.
Use two kinds of shared compiler fixture.

- **Source → Core.** Each successful [frontend case](../tests/frontend/modules/import.case/main.json)
  names its expected [Core program](../tests/backend/modules/import.core).
  Compare the entire tree, including called functions and type declarations.
  Invalid source specifies diagnostics and produces no Core.
- **Core → binary.** Each backend case supplies Core directly to both
  targets. Its expectation describes the executable's behavior or requires
  [rejection before emission](../tests/backend/invalid/README.md).
  Malformed fixture syntax always fails the test.

## Consequences

The [bootstrap adapter](../src/bootstrap/integration/core_test.go) checks
the same Core trees at both boundaries. The self-hosted compiler will need
its own adapter. Use the [fixture identity and ordering conventions](../docs/core/representation.md#fixture-identities)
so the two implementations can compare trees.

The CLI conformance runner composes these pairs. It follows each source
case's Core reference to obtain the executable's expected behavior.
The fixture notation stays private to compiler development.

## References

- [Entry point](../spec/initial.md#entry-point)
- [Compiler tests](../tests/README.md)
- [Self-hosting roadmap](../ROADMAP.md#3-work-toward-self-hosting)
