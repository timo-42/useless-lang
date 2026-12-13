# ADR 0009 — Share typed Core fixtures across compiler stages

Status — Accepted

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

Tests for language features, standard library behavior, diagnostics, Core
validation and code generation must be implementation-independent.
This includes regression tests. A second compiler must be able to run the
same cases with its own adapter, without translating test programs or
recreating expected results from the bootstrap compiler.

Store each input and its expected result in the [shared suites](../tests/README.md).
Keep case selection, input variants and expected outcomes out of compiler
code. For example, when a Boolean flag changes a program's exit status,
check in both source variants and their corresponding Core and runtime
expectations. A test that edits one program in Go and checks both exit
statuses would leave the expected lowering unspecified.

Use a validated typed IR in both compilers. Share the five Core forms and
validation rules from [ADR 0004](0004-typed-core.md). Each compiler can choose
its internal storage, lowering algorithms and transformations. Compare
[diagnostic codes and locations](0005-diagnostics.md) independently of
message wording.

Use one [JSON S-expression](../docs/core/representation.md) per `.core`
file. Store expectations in matching `.json` files. Use symbolic identities
and ordered operands so test adapters can compare trees independently of
whitespace and each compiler's internal numbering.

Every build lowers source to a complete Core program before optimization.
Both targets validate that program before evaluating or emitting it.
Use two kinds of shared compiler fixture.

- **Source → Core.** Each successful [frontend case](../tests/frontend/examples/modules.case/main.json)
  names its expected [Core program](../tests/backend/modules/import.core).
  Compare the entire tree, including called functions and type declarations.
  Invalid source specifies diagnostics and produces no Core.
- **Core → binary.** Each backend case supplies Core directly to both
  targets. Its expectation describes the executable's behavior or requires
  [rejection before emission](../tests/backend/invalid/README.md).
  Malformed fixture syntax always fails the test.

A valid source case exercises both stages. The backend reads the checked-in
Core fixture directly, so a frontend bug cannot change the backend input.
Derive expectations from the specification and Core rules. Review generated
fixtures independently of the compiler that produced them.

Compiler-specific tests may cover implementation details such as an
adapter's handling of malformed fixture data or the Go cross-build.
They supplement shared fixtures. If a behavior cannot be expressed in the
current format, document the gap and extend the shared suite for it.

## Consequences

The [bootstrap adapter](../src/bootstrap/integration/core_test.go) checks
the same Core trees at both boundaries. The self-hosted compiler will need
its own adapter. Use the [fixture identity and ordering conventions](../docs/core/representation.md#fixture-identities)
so the two implementations can compare trees.

The CLI conformance runner adds an end-to-end check to the two stage tests.
It follows each source case's Core reference to obtain the executable's expected behavior.
The fixture notation stays private to compiler development.

## References

- [Go bootstrap and shared tests](0007-go-bootstrap.md#consequences)
- [Entry point](../spec/initial.md#entry-point)
- [Compiler tests](../tests/README.md)
- [Self-hosting roadmap](../ROADMAP.md#3-work-toward-self-hosting)
