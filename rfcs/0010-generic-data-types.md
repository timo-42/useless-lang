# RFC 0010 — Generic data types

Status — Implemented in [PR #15](https://github.com/timo-42/useless-lang/pull/15)

## Motivation and examples

A missing Boolean setting and a missing exit status have the same two
possibilities. One declaration in [std::option](../src/std/option.ul)
describes both while keeping their payloads distinct. The complete
[settings example](../tests/frontend/examples/option.ul) passes a present
Boolean to an ordinary function and exits with status 0 and no output.

<!-- example: option.ul -->

The [nested result example](../tests/frontend/examples/result.ul) distinguishes
a failed operation from a successful operation with no value.

## Language rules

Extend [closed types](0005-closed-types.md) with an ordered list of
type parameters. Write all arguments explicitly at a type use or
constructor, including constructors without fields. This gives
`Option[Exit]::None()` a unique type without surrounding context.
A match already has a typed subject, so its patterns omit arguments.
Substitution affects field types and preserves the existing evaluation
order, binding rules and exhaustive matching.

[This rejected program](../tests/frontend/generics/different.ul) passes
`Option[Option[Exit]]` to a function expecting `Option[Exit]`. Both use
the same declaration, but the arguments differ. Report `type_mismatch`
at the argument. Report `type_argument_count` at a type name with too few
or too many arguments. Reject unknown, hidden or duplicate names and
recursive field dependencies even in unused declarations.

## Bootstrap impact

The compiler resolves applications to concrete nominal types before
[Core validation](../docs/core/validation.md). It shares repeated
applications and emits no generic template. Both targets consume the
existing five expression forms. Earlier compilers can still compile
programs that do not import or declare generic data types.

## Alternatives and open questions

Inference would require rules for payload-free constructors. Explicit
arguments make the first implementation local to each type use.
[RFC 0011](0011-generic-functions-and-transforms.md) adds generic functions and transforms.
[Constraints and specialization](../ideas/language/generics.md)
and [compile-time selection](../ideas/language/comptime.md) remain open.
This decision leaves the existing rule against recursive layouts in place.

## Implementation

- [x] [Specify generic data types](../spec/initial.md#generic-data-types)
- [x] [Add positive and negative cases](../tests/conformance/initial.md#generic-data-types)
- [x] [Lower concrete applications](../docs/core/lowering.md#generic-data-types)
- [x] [Publish tested examples](../tests/frontend/examples/README.md)
