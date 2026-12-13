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

- A [frontend case](../tests/frontend/success.json) points from source to
  the expected tree. Compare the result of lowering before optimization.
- A [backend case](../tests/backend/success.core) feeds that same tree to
  each backend and checks the resulting program's behavior.
- A [validation case](../tests/validation/README.md) supplies Core directly
  to the validator. A malformed fixture fails before validation.

## Consequences

The [bootstrap adapter](../src/bootstrap/integration/core_test.go) covers
entry functions. The self-hosted compiler will need its own adapter.
Extend the fixtures as each form becomes executable. Before comparing
multi-module programs, agree on stable labels for their declarations and
local binders.

Keep end-to-end CLI tests for observable behavior. They reuse backend
expectations without requiring the compiler to read or emit Core files.
The fixture notation stays private to compiler development.

## References

- [Entry point](../spec/initial.md#entry-point)
- [Compiler tests](../tests/README.md)
- [Self-hosting roadmap](../ROADMAP.md#3-work-toward-self-hosting)
