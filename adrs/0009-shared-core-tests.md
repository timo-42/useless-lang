# ADR 0009 — Share typed Core validation cases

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

Store [portable validation cases](../tests/ir/README.md) under `tests/ir/`.
Each compiler's test adapter builds its own IR directly and asks its
validator to accept or reject it. A malformed fixture fails the test
before validation. Keep the public CLI and source conformance runner
independent of this format.

## Consequences

The bootstrap compiler can run the entry cases today. The self-hosted
compiler will need an adapter when its validator exists. Extend the suite
as each form becomes executable. Keep checks for lowering, transformations
and backend behavior beside each compiler.

## References

- [Entry point](../spec/initial.md#entry-point)
- [Compiler tests](../tests/README.md)
- [Self-hosting roadmap](../ROADMAP.md#3-work-toward-self-hosting)
