# ADR 0012 — Represent exact integers and primitive operations in Core

Status — Proposed

Date — 2026-12-13

## Context

[RFC 0012](../rfcs/0012-exact-integers.md) needs integer constants and
strict arithmetic. The five forms in [ADR 0004](0004-typed-core.md)
describe variables, calls, bindings, construction and matching. Encoding
each integer as a chain of constructors would make a small decimal
literal produce an arbitrarily large tree.

## Options

- Reserve special function names for arithmetic. This complicates call
  resolution and still leaves constants without a representation.
- Add a literal and a primitive application with a closed set of operations.
  Both can be checked independently from their operands.

## Decision

The bootstrap implements the second option. Use canonical signed decimal
strings for `Int` and two ordered arguments for `Prim`. Validate the five
[primitive signatures](../docs/core/validation.md#expression-types)
before evaluation. Reuse lets and Boolean matches for derived comparisons.
Keep the [shared fixture boundary](0009-shared-core-tests.md).

## Consequences

Core readers and visitors must handle two additional forms. Existing
programs retain their representation. The bootstrap can use arbitrary
precision during evaluation. Future backends that execute arithmetic at
runtime will need storage and allocation strategies for large integers.

## References

- [Representation](../docs/core/representation.md)
- [Lowering](../docs/core/lowering.md#exact-integers-and-comparisons)
- [Backend fixtures](../tests/backend/integers/)
