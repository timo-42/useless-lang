# RFC 0001 — Integers and bounded integers

Status — Accepted

The decision covers semantics and mandatory representation lowering. All
source spellings, including the program scaffolding below, are provisional.

## Motivation and examples

A clock should advance from 23 to 1 after two hours. An audio sample should
stop at the loudest representable level. A percentage calculation may need
to report an error to its caller. The type tells a reviewer which behavior
to expect before they read the arithmetic.

```text
type ClockHour = Int 0..23 overflow wrap
type Percentage = Int 0..100 overflow error
type AudioLevel = Int -32768..32767 overflow saturate

fn main() {
    let hour = ClockHour(23) + ClockHour(2)
    print(hour.to_int())
}
```

Expected output is `1`. Replacing the addition with `ClockHour(23) + 2`
where `2` has type `Int` fails type checking. Even a lossless conversion
must be explicit.

[ADR 0003](../adrs/0003-language-design-goals.md) favors code that agents
can edit and people can audit. A name such as `SaturatingU16` makes the
policy visible at the use site. One range mechanism covers library types
and domain types, keeping the language definition small.

## Language rules

The [integer specification](../spec/integers.md) defines the rules.
Core supplies exact `Int` arithmetic. Nominal declarations add bounds and
policy. The compiler chooses machine storage after resolving those types.

Construction and arithmetic answer different questions. For example,
`WrappingU8(300)` is an invalid constant, while `WrappingU8.wrap(300)`
explicitly requests the value 44. A dynamic range failure is a `RangeError`.
A checked arithmetic failure is an `Overflow`.

The initial operator protocol requires `T + T -> T`. Giving checked types
named operations keeps overflow recoverable without introducing associated
operator-result types solely for arithmetic.

## Bootstrap impact

The [bootstrap compiler](../src/bootstrap/README.md) needs exact constant
evaluation and nominal type checking before it can compile programs using
these declarations. It can use host big integers or a runtime library.
For small `Int` values a runtime may use immediate machine words and switch
to arbitrary precision as needed. Neither choice changes observable results.

Typed Core retains the resolved nominal identity and compiler-controlled
metadata. Two declarations can have identical metadata and distinct identities.

```text
bounded-int {
    base: Int
    minimum: 0
    maximum: 255
    overflow: wrap
}
```

For example, the semantic expansion of addition can be expressed as follows.

```text
let exact : Int = prim.int_add(reveal(a), reveal(b))
let result : WrappingU8 = prim.int_range_wrap[WrappingU8](exact)
```

The validator checks the origin of each bounded value. The backend can fuse
the exact operation and policy application. A full-range `WrappingU8` add
lowers to `add.i8` and a `WrappingI32` add to `add.i32`. A trapping add
branches on overflow, a saturating add selects a bound, and a checked add
constructs a result. For `ClockHour`, 25 fits in a byte but exceeds 23.
A native carry flag alone would miss this overflow.

Both compiler stages must honor compact storage even in unoptimized builds.
Declared ranges allow the compiler to simplify impossible comparisons and
remove proven redundant checks. Wider intermediates and native flags may
avoid allocating large integers. General flow-sensitive range inference
and type-level interval arithmetic are optional. The
[self-hosted compiler](../src/compiler/README.md) can use these features
once the bootstrap compiler supports them. Which types it needs is open.

## Alternatives and open questions

- Separate Core primitives for each width would duplicate the mechanism
  needed for application-specific ranges.
- Implicit widening or subtyping could change the arithmetic policy when
  an expression moves into a different context.
- A default policy for bare width names would hide an unresolved choice.
- The grammar, constant-expression classification, evaluation order,
  general result and trap facilities, and foreign trust declarations
  still need definitions. In particular, the distinction between constant
  and dynamic construction affects the result type.
- Floating point has separate precision and rounding concerns. The intended
  parameterized Core family belongs in a future floating-point proposal.
  No floating-point specification exists yet.

## Implementation

- [x] [Specify integer semantics and lowering](../spec/integers.md)
- [x] Record [positive and negative conformance cases](../tests/conformance/integers.md)
- [ ] Implement and test both compiler stages and the standard library
- [ ] Publish runnable examples and user documentation once syntax is settled
