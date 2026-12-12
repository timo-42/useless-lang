# Integers and bounded integers

[Accepted RFC 0001](../rfcs/0001-integers.md) · [Conformance cases](../tests/conformance/integers.md)

The rules below define behavior. Examples and operation names illustrate
the design without fixing source syntax.

## Types

`Int` is the sole Core integer primitive. It denotes the mathematical
integers. Ordinary arithmetic is exact regardless of representation.

A bounded declaration introduces a fresh nominal type `T` with an inclusive
interval `[minimum, maximum]` and one overflow policy. Both endpoints must
be compile-time `Int` constants with `minimum <= maximum`. Equal endpoints
define a one-value type. Reject reversed bounds and nonconstant endpoints.

```text
type ClockHour = Int 0..23 overflow wrap
```

There is no integer subtyping or implicit conversion. Even declarations
with identical bounds and policies have distinct identities. Mixed-type
arithmetic requires an explicit conversion or a named library function.

## Construction and conversion

For an `Int` constant, `T(value)` yields a `T` if in range and is a
compile-time error otherwise. For a dynamic `Int`, it returns
`Result[T, RangeError]`. The arithmetic policy never changes these rules.

| Explicit conversion from `Int` | Result                                                      |
| ------------------------------ | ----------------------------------------------------------- |
| `T.checked(value)`             | `Result[T, RangeError]`, with an error outside the interval |
| `T.wrap(value)`                | `T` using the wrap rule                                     |
| `T.trapping(value)`            | `T` or a trap outside the interval                          |
| `T.saturating(value)`          | `T` using the saturation rule                               |

For a value of `T`, `value.to_int()` returns its exact `Int` value.

## Arithmetic

Apply the policy to the exact mathematical result `x` of each operation.
For operands of the same type `T`, ordinary `+`, `-` and `*` have result
type `T` when provided. The first three policies permit these operators.

| Policy     | In range                               | Out of range                                                           |
| ---------- | -------------------------------------- | ---------------------------------------------------------------------- |
| `wrap`     | Preserve `x`                           | Wrap within the declared interval                                      |
| `trap`     | Preserve `x`                           | Terminate execution with the integer-overflow trap in every build mode |
| `saturate` | Preserve `x`                           | Select the nearest endpoint                                            |
| `error`    | Return success containing `x` as a `T` | Return a recoverable `Overflow`                                        |

For wrapping, let `size = maximum - minimum + 1`. The result is
`minimum + modulo(x - minimum, size)`, where the remainder is in
`[0, size - 1]`. This applies to negative inputs and arbitrary range sizes.

For `error`, reject ordinary `+`, `-` and `*`. Provide the following
operations instead.

```text
T.checked_add(a: T, b: T) -> Result[T, Overflow]
T.checked_sub(a: T, b: T) -> Result[T, Overflow]
T.checked_mul(a: T, b: T) -> Result[T, Overflow]
```

## Mandatory standard library

For each width `n` in 8, 16, 32 and 64, provide all combinations below
using ordinary bounded declarations. Powers are mathematical notation.

| Prefix       | Policy     | Example declaration                                |
| ------------ | ---------- | -------------------------------------------------- |
| `Wrapping`   | `wrap`     | `type WrappingU8 = Int 0..255 overflow wrap`       |
| `Trapping`   | `trap`     | `type TrappingU8 = Int 0..255 overflow trap`       |
| `Saturating` | `saturate` | `type SaturatingU8 = Int 0..255 overflow saturate` |
| `Checked`    | `error`    | `type CheckedU8 = Int 0..255 overflow error`       |

Append `U` and the width for the range `0..(2^n - 1)`, or `I` and the
width for `-2^(n-1)..(2^(n-1) - 1)`. These 32 types include
`CheckedI64` and `SaturatingU16`. Bare aliases such as `U8` and `I32`
remain unavailable until a universal default overflow policy is documented.

## Core validation and lowering

Typed Core must retain the resolved nominal type, its `Int` base, bounds
and policy as non-forgeable metadata. User code cannot invoke an unchecked
constructor. The validator accepts bounded values only from valid constants,
validated conversions, policy operations or existing values of that type.

Use the smallest of 8, 16, 32 and 64 bits that holds the entire interval.
Use unsigned storage for nonnegative intervals and signed storage for
intervals containing negatives. If no width fits, use the normal `Int`
representation. This lowering is mandatory in every build mode.

Full-width standard wrapping operations lower directly to native modular
arithmetic. Other native operations must include the checks or selections
required by the declared policy and bounds. Wider registers are permitted
if values, memory layout, overflow behavior and foreign interfaces are
preserved. A non-power-of-two range must wrap at its own boundaries.

## Interfaces

Bounds and policy are part of the public type and compiled module interface.
Changing either breaks source and ABI compatibility. Validate incoming
foreign values unless the declaration explicitly uses the lowered
representation and is trusted to maintain the invariant. Safe code must
never observe an invalid bit pattern as a bounded value.
