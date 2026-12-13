# RFC 0011 — Generic functions and transforms

Status — Implemented in [PR #16](https://github.com/timo-42/useless-lang/pull/16)

## Motivation and examples

A library can now supply one defaulting operation for every
[optional type](0010-generic-data-types.md). The [defaults program](../tests/frontend/examples/defaults.ul)
returns status 0 with no output. Both calls produce the same value.
Only the ordinary function evaluates `recover()` for a present option.

<!-- example: defaults.ul -->

A [user-defined transform](../tests/frontend/examples/recover_result.ul)
can also handle a result with independent value and error types.

## Language rules

Use the explicit type arguments from [RFC 0010](0010-generic-data-types.md)
on function and prefix transform declarations and calls. Do not infer
missing arguments. Check each body once in its defining module, treating
each parameter as a distinct opaque type. The [invalid transform](../tests/frontend/generics/unused_transform_body.ul)
returns a `T` where `U` is required. Reject it with `type_mismatch` at
`value` even if it is never called.

Preserve [strict calls](0004-functions.md) and [transform substitution](0009-transforms.md).
Check every argument, including a [skipped fallback](../tests/frontend/generics/wrong_fallback.ul).
Diagnose incorrect type arity with `type_argument_count` at the called
name. Reject a generic entry point with `invalid_entry`. A recursive
call with different arguments still creates a `call_cycle`.

## Bootstrap impact

The bootstrap compiler shares a concrete function for repeated calls
with the same type arguments. It expands generic transforms in the caller.
The [concrete Core](../docs/core/lowering.md#generic-functions-and-transforms)
uses existing forms and both backends. Earlier bootstrap compilers
cannot parse the new declaration in `std::option`.

## Alternatives and open questions

[Inference and constraints](../ideas/language/generics.md) could reduce
repetition and permit additional operations on type parameters.
[Compile-time selection](../ideas/language/comptime.md) would require
separate rules for inspecting types. Neither is included here.

## Implementation

- [x] [Specify generic functions and transforms](../spec/initial.md#generic-functions-and-transforms)
- [x] [Add positive and negative conformance cases](../tests/conformance/initial.md#generic-functions-and-transforms)
- [x] [Implement lazy defaults in the standard library](../src/std/option.ul)
- [x] [Publish tested examples](../tests/frontend/examples/README.md)
