# Initial language conformance cases

Each section starts with a valid program. Apply each change independently
to the original input. For valid programs, require a successful build before
checking process status and empty standard output and error. For invalid
programs, check rejection before execution. Paths omit the source extension.

## Entry point

[Entry rules](../../spec/initial.md#entry-point) · [Executable cases](../frontend/)

```text
function main() -> Exit {
    return Exit::Success()
}
```

| Change                           | Expected result                               |
| -------------------------------- | --------------------------------------------- |
| None                             | Status 0                                      |
| Replace `Success` with `Failure` | Status 1                                      |
| Replace `Success` with `Unknown` | Reject at `Unknown`                           |
| Rename `main` to `start`         | Report missing entry against the file         |
| Add parameter `value: Exit`      | Reject the entry signature at its declaration |

## Source and formatting

[Source rules](../../spec/initial.md#source-and-formatting)

```text
// café
function main() -> Exit {
    let return_value = Exit::Success()
    return return_value
}
```

Supply UTF-8 bytes with CRLF line endings and replace the four-space
indents with tabs. Expect status 0. Formatting must restore the shown
indentation, preserve the comment, use LF and end with one LF. Format
the result again and compare bytes for equality.

| Change to the CRLF input                                   | Expected result                         |
| ---------------------------------------------------------- | --------------------------------------- |
| Replace both uses of `return_value` with `return`          | Reject the keyword at the binding       |
| Replace the first CRLF with a bare CR                      | Reject at byte offset 8                 |
| Replace the first byte of `function` with NUL or byte `FF` | Reject at byte offset 10 in either case |

Offsets follow [ADR 0005](../../adrs/0005-diagnostics.md) and count original bytes from zero.

## Functions and bindings

[Function rules](../../spec/initial.md#functions-and-bindings)

```text
function main() -> Exit {
    let result = first(Exit::Success(), Exit::Failure())
    return result
}

function first(left: Exit, right: Exit) -> Exit {
    return left
}
```

| Change                                         | Expected result                                   |
| ---------------------------------------------- | ------------------------------------------------- |
| None                                           | Status 0 despite the forward reference            |
| Swap the two arguments                         | Status 1                                          |
| Omit the second argument                       | Reject the call for missing an argument           |
| Replace `return result` with `result`          | Reject at `result` and suggest inserting `return` |
| Replace `return result` with `return`          | Reject the missing expression                     |
| Insert `let result = result` before the return | Reject the repeated local                         |
| Replace the initializer with `result`          | Reject the reference before binding               |
| Replace `return left` with `return main()`     | Report the cycle through `main` and `first`       |

Both arguments are pure. The status alone cannot verify evaluation order
or whether the unused argument ran. Check those properties separately
with an evaluation trace once a compiler exists.

## Closed types and matching

[Type rules](../../spec/initial.md#closed-types-and-matching)

```text
type Check {
    Completed(result: Exit)
    Skipped()
}

function main() -> Exit {
    return match Check::Completed(Exit::Success()) {
        case Check::Completed(result) {
            result
        }
        case Check::Skipped() {
            Exit::Failure()
        }
    }
}
```

| Change                                                        | Expected result                                                                   |
| ------------------------------------------------------------- | --------------------------------------------------------------------------------- |
| None                                                          | Status 0                                                                          |
| Match `Check::Skipped()` instead                              | Status 1                                                                          |
| Add constructors `TimedOut()` and `Cancelled()` in that order | Report `missing_case` at the match with `Check::TimedOut` then `Check::Cancelled` |
| Repeat the skipped branch                                     | Reject the duplicate branch                                                       |
| Replace the completed branch body with `return result`        | Reject the nested return                                                          |
| Replace the skipped branch body with `Check::Skipped()`       | Reject the inconsistent branch types even though the branch is unselected         |
| Replace the skipped branch body with `main()`                 | Reject the call cycle in the unselected branch                                    |
| Change the field type from `Exit` to `Check`                  | Reject the recursive field type                                                   |

## Modules and imports

[Module rules](../../spec/initial.md#modules-and-imports) · [Executable cases](../frontend/modules/)

Place this helper in `checks/result`.

```text
public function passed() -> Exit {
    return Exit::Success()
}
```

Use `main` as the entry file.

```text
import checks::result::{passed}

function main() -> Exit {
    return passed()
}
```

| Change                                                             | Expected result                                      |
| ------------------------------------------------------------------ | ---------------------------------------------------- |
| None                                                               | Status 0                                             |
| Remove `public` from the helper                                    | Reject the private import                            |
| Add `failed` to the import list                                    | Reject the unused missing export at `failed`         |
| Remove the import                                                  | Reject the unresolved call to `passed`               |
| Make `main` public and add `import main::{main}` before the helper | Report the cycle through `main` and `checks::result` |

## Booleans

[Boolean rules](../../spec/initial.md#booleans) · [Executable cases](../frontend/bool/)

Run the [Boolean example](../frontend/examples/bool.ul). The equivalent
[conditional case](../frontend/conditionals/call.case/main.ul) must also use the
standard module despite a [local replacement](../frontend/conditionals/call.case/std/bool.ul).

| Change                                                | Expected result                                          |
| ----------------------------------------------------- | -------------------------------------------------------- |
| None                                                  | Status 0 using the standard module                       |
| Replace `not(enabled)` with `enabled`                 | Status 1                                                 |
| Remove `Bool` from the imports                        | Reject the first unresolved type name                    |
| Pass a locally declared two-constructor type to `not` | Reject the argument even if both constructor names agree |

## Conditional expressions

[Rules](../../spec/initial.md#conditional-expressions) · [Executable cases](../frontend/conditionals/)

The [conditional](../frontend/examples/conditional.ul) and
[explicit match](../frontend/conditionals/explicit_match.ul) must lower
to the [same Core program](../backend/conditionals/enabled.core).
Both exit with status 0 and no output. The [muted case](../frontend/conditionals/muted.ul)
takes the alternative and exits with status 1.

| Case                                                                                                                   | Expected result                                                |
| ---------------------------------------------------------------------------------------------------------------------- | -------------------------------------------------------------- |
| [Call as condition](../frontend/conditionals/call.case/main.ul)                                                        | One call in the match subject                                  |
| [Chained](../frontend/conditionals/chain.ul) and [nested](../frontend/conditionals/nested.ul) conditionals             | Identical Core, independent branch bindings, status 0          |
| [Missing alternative](../frontend/conditionals/missing_else.ul)                                                        | Expect `else` at the closing function brace                    |
| [Wrong condition](../frontend/conditionals/condition_type.ul) or [lookalike type](../frontend/conditionals/nominal.ul) | Type mismatch at the condition                                 |
| [Different result types](../frontend/conditionals/result_type.ul)                                                      | Type mismatch in the unselected alternative                    |
| [Branch-local name](../frontend/conditionals/branch_scope.ul)                                                          | Reject use outside the branch                                  |
| [Return in a branch](../frontend/conditionals/branch_return.ul)                                                        | Reject at `return`                                             |
| [Unimported type](../frontend/conditionals/no_implicit_name.ul)                                                        | Reject explicit use of `Bool`                                  |
| [Reserved name](../frontend/conditionals/keyword.ul)                                                                   | Reject binding named `if`                                      |
| [Keyword prefixes](../frontend/conditionals/prefix.ul)                                                                 | Accept `true` and `false` as locals and `if_enabled` as a name |
| Unbound [`true`](../frontend/conditionals/unbound_true.ul) or [`false`](../frontend/conditionals/unbound_false.ul)     | Report an unknown local at the identifier                      |

## Expression transforms

[Rules](../../spec/initial.md#expression-transforms) · [Executable cases](../frontend/transforms/)

The [unused argument](../frontend/transforms/unused.ul) and
[nested call](../frontend/transforms/nested.ul) reduce to the same
[success tree](../backend/success.core). The [repeated argument](../frontend/transforms/repeated.ul)
produces [two calls](../backend/transforms/repeated.core). Check that an
[imported transform](../frontend/transforms/hygiene.case/main.ul) retains
its private helper and keeps the caller's binding separate from its own.
The [pattern case](../frontend/transforms/pattern.ul) checks that neither
a field binder nor a template local captures the caller's names.

Reject calls with the wrong marker, argument count or type, including
an ill-typed unused argument. Reject recursive expansion, excessive
duplication and a transform used as the entry point.

### Function and transform comparisons

The [runnable examples](../frontend/examples/transforms/README.md) compare
ordinary calls and expansion in the same function. All valid cases exit
with status 0. Check the differences before optimization.

| Source                                                    | Expected Core                                                                              |
| --------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| [Skip](../frontend/examples/transforms/skip.ul)           | [Fallback in the failure branch](../backend/transforms/skip.core)                          |
| [Repeat](../frontend/examples/transforms/repeat.ul)       | [One, two and one calls to check](../backend/transforms/repeat.core)                       |
| [Reorder](../frontend/examples/transforms/reorder.ul)     | [Right operand bound before the left](../backend/transforms/reorder.core)                  |
| [Capture](../frontend/examples/transforms/capture.ul)     | [Two fresh bindings and the original caller reference](../backend/transforms/capture.core) |
| [Expansion](../frontend/examples/transforms/expansion.ul) | [Only the ordinary identity call remains](../backend/transforms/expansion.core)            |

Reject a [type argument](../frontend/transforms/type_argument.ul) at
`Exit` and a [generated declaration](../frontend/transforms/declaration.ul)
at `function`.

## Short-circuit Boolean expressions

[Rules](../../spec/initial.md#short-circuit-boolean-expressions) · [Executable cases](../frontend/transforms/)

Check the complete [and](../frontend/transforms/table_and.ul) and
[or](../frontend/transforms/table_or.ul) truth tables. The [infix form](../frontend/examples/transforms.ul),
[explicit calls](../frontend/transforms/explicit.ul) and [handwritten branches](../frontend/transforms/manual.ul)
share [one Core tree](../backend/transforms/precedence.core). Each right
operand occurs only in the branch that needs it. The program exits with
status 0. [Changing the grouping](../frontend/transforms/grouped.ul)
changes the tree and yields status 1.

Reject lookalike Boolean types, invalid skipped operands and user infix
declarations, including those under a project directory named `std`.

## Generic data types

[Rules](../../spec/initial.md#generic-data-types) · [Frontend cases](../frontend/generics/) · [Core cases](../backend/generics/)

| Source                                                                                                                                           | Expected behavior                                                                                            |
| ------------------------------------------------------------------------------------------------------------------------------------------------ | ------------------------------------------------------------------------------------------------------------ |
| [Some](../frontend/examples/option.ul) and [None](../frontend/generics/none.ul)                                                                  | Pass an optional Boolean to a function. Exit with 0 for the supplied true value and 1 for the missing value. |
| [Ok](../frontend/examples/result.ul) and [Err](../frontend/generics/error.ul)                                                                    | Bind the correct payload of a nested result. Exit with 0 and 1 respectively.                                 |
| [Pair](../frontend/generics/pair.ul)                                                                                                             | Substitute both parameters, including a nested field, and match the result of an ordinary transform.         |
| [Imported declarations](../frontend/generics/imported.case/main.ul)                                                                              | Resolve a forward reference in another module and share the same applied types across modules.               |
| [Wrong argument](../frontend/generics/different.ul) and [wrong field](../frontend/generics/field.ul)                                             | Reject incompatible applications and payloads at the argument.                                               |
| [Missing](../frontend/generics/missing.ul), [extra](../frontend/generics/extra.ul) or [unexpected](../frontend/generics/plain.ul) type arguments | Reject the application at its type name.                                                                     |
| [Cycle](../frontend/generics/cycle.ul) and [private argument](../frontend/generics/private.ul)                                                   | Check dependencies and visibility through nested applications.                                               |

## Generic functions and transforms

[Rules](../../spec/initial.md#generic-functions-and-transforms) · [Frontend cases](../frontend/generics/) · [Core cases](../backend/generics/)

| Source                                                                                                                                 | Expected behavior                                                                                                                                          |
| -------------------------------------------------------------------------------------------------------------------------------------- | ---------------------------------------------------------------------------------------------------------------------------------------------------------- |
| [Eager and lazy defaults](../frontend/examples/defaults.ul)                                                                            | The [Core tree](../backend/generics/defaults.core) puts one recovery call in the argument list and the other inside the missing-value branch. Exit with 0. |
| [Missing value](../frontend/generics/fallback.ul)                                                                                      | The lazy fallback supplies the failure status. Exit with 1.                                                                                                |
| [Result recovery](../frontend/examples/recover_result.ul)                                                                              | Substitute two distinct types and preserve the caller's binding of `value`. Exit with 0.                                                                   |
| [Imported helpers](../frontend/generics/forward.case/main.ul)                                                                          | Preserve the caller's type arguments inside a transform. Emit exactly two concrete versions of `wrap` in [Core](../backend/generics/forward.core).         |
| Unused [function](../frontend/generics/generic_function.ul) and [transform](../frontend/generics/generic_transform.ul)                 | Check both bodies and emit only the entry function.                                                                                                        |
| Invalid unused [function](../frontend/generics/unused_function_body.ul) and [transform](../frontend/generics/unused_transform_body.ul) | Reject a body that assumes a specific type or treats distinct parameters as interchangeable.                                                               |
| [Missing arguments](../frontend/generics/missing_function_args.ul) and [wrong fallback](../frontend/generics/wrong_fallback.ul)        | Check type arity at the name and value type at the argument, even in a skipped branch.                                                                     |
| [Changing type arguments](../frontend/generics/generic_cycle.ul)                                                                       | Reject recursion before trying to generate concrete functions.                                                                                             |

## Exact integers and comparisons

[Draft rules](../../rfcs/0012-exact-integers.md#language-rules) · [Frontend](../frontend/integers/) · [Core](../backend/integers/)

- The [counter](../frontend/examples/integers.ul) checks an offset and
  advances to the input length. Expect status 0.
- [Exact arithmetic](../frontend/integers/exact.ul) squares 2 to the
  power of 64, reuses the original value and checks signs and precedence.
  [Ordering](../frontend/integers/order.ul) checks a strict comparison
  and an inclusive boundary. Both exit with 0.
- [Bounds](../frontend/integers/bounds.ul) rejects an index equal to the
  length and exits with 1. Its [Core tree](../backend/integers/bounds.core)
  binds both calls in source order before reversing the comparison.
- [Boxed integers](../frontend/integers/field.ul) need no Boolean module.
  Check the [concrete field type](../backend/integers/field.core).
- Reject [chained comparisons](../frontend/integers/chain.ul) at the
  second operator and [invalid operands](../frontend/integers/skipped.ul)
  even in skipped branches. Reject [noncanonical literals](../backend/invalid/int-leading-zero.core)
  and [unknown primitives](../backend/invalid/int-unknown.core) before emission.
