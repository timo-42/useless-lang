# Integer conformance cases

These cases cover the [integer specification](../../spec/integers.md)
from [RFC 0001](../../rfcs/0001-integers.md). They describe expected
outcomes for both compilers. The [test guide](../README.md) leaves the
fixture format and runner open.

## Arithmetic

Each operand has the stated type. Run each case in debug and optimized
builds. In the table, `Hour` wraps over 0..23, `Offset` wraps over -2..2,
`Only` wraps over 7..7 and `Level` saturates over -100..100.

| Type           | Operation                              | Expected outcome       |
| -------------- | -------------------------------------- | ---------------------- |
| `Int`          | 18446744073709551615 + 1               | 18446744073709551616   |
| `Int`          | -9223372036854775808 - 1               | -9223372036854775809   |
| `WrappingU8`   | 255 + 1                                | 0                      |
| `WrappingU8`   | 0 - 1                                  | 255                    |
| `WrappingI32`  | 2147483647 + 1                         | -2147483648            |
| `Hour`         | 23 + 2                                 | 1                      |
| `Hour`         | 0 - 1                                  | 23                     |
| `Hour`         | 23 × 23                                | 1                      |
| `Offset`       | -2 - 1                                 | 2                      |
| `Only`         | 7 + 7                                  | 7                      |
| `TrappingU8`   | 254 + 1                                | 255                    |
| `TrappingU8`   | 255 + 1                                | Integer-overflow trap  |
| `SaturatingU8` | 250 + 20                               | 255                    |
| `SaturatingU8` | 3 - 10                                 | 0                      |
| `Level`        | -90 - 20                               | -100                   |
| `CheckedU8`    | `checked_add(254, 1)`                  | Success with 255       |
| `CheckedU8`    | `checked_add(255, 1)`                  | Recoverable `Overflow` |
| `CheckedU8`    | `checked_sub(0, 1)`                    | Recoverable `Overflow` |
| `CheckedU64`   | `checked_mul(18446744073709551615, 2)` | Recoverable `Overflow` |

## Construction and conversion

| Input                                        | Expected outcome                           |
| -------------------------------------------- | ------------------------------------------ |
| `WrappingU8(42)` with constant 42            | Value 42 of type `WrappingU8`              |
| `WrappingU8(x)` with dynamic `Int` 42        | Success containing 42 of type `WrappingU8` |
| `WrappingU8(x)` with dynamic `Int` 300       | Recoverable `RangeError`                   |
| `WrappingU8.checked(300)`                    | Recoverable `RangeError`                   |
| `WrappingU8.wrap(300)`                       | 44                                         |
| `WrappingU8.saturating(300)`                 | 255                                        |
| `WrappingU8.trapping(300)`                   | Trap                                       |
| `WrappingU64(18446744073709551615).to_int()` | Exact `Int` 18446744073709551615           |

## Compile-time rejection

Check each case independently. The reason is required, the diagnostic
wording is provisional.

| Input                                                                      | Reason                                       |
| -------------------------------------------------------------------------- | -------------------------------------------- |
| `type Bad = Int 4..3 overflow wrap`                                        | Reversed interval                            |
| `type Bad = Int 0..x overflow trap` with dynamic `x`                       | Nonconstant bound                            |
| `WrappingU8(300)` with constant 300                                        | Constant outside range                       |
| `Hour(3) + OtherHour(1)` with identical declarations under different names | Distinct nominal identities                  |
| `WrappingU8(1) + WrappingU16(2)`                                           | No implicit widening                         |
| Pass `Hour(3)` to an `Int` parameter                                       | No implicit conversion to `Int`              |
| Apply each of `+`, `-`, `*` to two `CheckedU8` values                      | Checked arithmetic requires named operations |

## Storage and interfaces

Verify the storage chosen for each declared interval in both build modes,
independently of register width.

| Inclusive range                           | Required storage |
| ----------------------------------------- | ---------------- |
| 0..100                                    | Unsigned 8-bit   |
| -100..100                                 | Signed 8-bit     |
| 0..256                                    | Unsigned 16-bit  |
| 0..65535                                  | Unsigned 16-bit  |
| -2147483648..2147483647                   | Signed 32-bit    |
| 0..18446744073709551615                   | Unsigned 64-bit  |
| -9223372036854775808..9223372036854775807 | Signed 64-bit    |
| 0..18446744073709551616                   | Normal `Int`     |
| -9223372036854775809..0                   | Normal `Int`     |

- Verify all 32 library declarations against the four policies, two
  signedness choices and four widths in the specification.
- Reject a forged typed Core value of 24 for `Hour`. At an untrusted
  foreign boundary, accept 23 and prevent 24 from entering safe code.
- Change only the upper bound, then only the policy, in separate versions
  of an exported type. Each change must affect its compiled interface.
