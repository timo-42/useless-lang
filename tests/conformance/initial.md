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

Run the [example](../../examples/bool.ul) with a local `std/bool.ul`
that declares only `public type Bool { Local() }`.

| Change                                                | Expected result                                          |
| ----------------------------------------------------- | -------------------------------------------------------- |
| None                                                  | Status 0 using the standard module                       |
| Replace `not(enabled)` with `enabled`                 | Status 1                                                 |
| Remove `Bool` from the imports                        | Reject the first unresolved type name                    |
| Pass a locally declared two-constructor type to `not` | Reject the argument even if both constructor names agree |
