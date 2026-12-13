# Source and Core examples

[Core guide](README.md) · [JSON shapes](representation.md)

## Entry function supported today

```text
function main() -> Exit {
    return Exit::Failure()
}
```

```json
["Program", "main", [], [
  ["Function", "main", [], "Exit", ["Construct", "Exit::Failure", []]]
]]
```

This program passes validation. The corresponding
[Core fixture](../../tests/backend/failure.core) has an
[expected exit status](../../tests/backend/failure.json) of 1.

## All five forms in the intended language

This example uses helpers, bindings and a user type beyond the current
bootstrap subset. The helper extracts the stored result or supplies a
default for a skipped check.

```text
type Check {
    Completed(result: Exit)
    Skipped()
}

function main() -> Exit {
    let check = Check::Completed(Exit::Success())
    return finish(check)
}

function finish(input: Check) -> Exit {
    return match input {
        case Check::Completed(result) {
            result
        }
        case Check::Skipped() {
            Exit::Failure()
        }
    }
}
```

```json
["Program", "main", [
  ["Type", "Check", [
    ["Constructor", "Check::Completed", [["Field", "result", "Exit"]]],
    ["Constructor", "Check::Skipped", []]
  ]]
], [
  ["Function", "main", [], "Exit",
    ["Let", "check",
      ["Construct", "Check::Completed", [["Construct", "Exit::Success", []]]],
      ["Call", "finish", [["Variable", "check"]]]]],
  ["Function", "finish", [["Parameter", "input", "Check"]], "Exit",
    ["Match", ["Variable", "input"], [
      ["Branch", "Check::Completed", ["result"], ["Variable", "result"]],
      ["Branch", "Check::Skipped", [], ["Construct", "Exit::Failure", []]]
    ]]]
]]
```

The let initializer constructs `Exit::Success` and wraps it in
`Check::Completed`. The call passes that value to `finish`. Its first
branch binds the stored field to `result` and returns it. Replacing the
initializer with `["Construct", "Check::Skipped", []]` selects the second
branch and returns `Exit::Failure`.

## A well-shaped tree that fails validation

Replace the body of `finish` with this expression.

```json
["Match", ["Variable", "input"], [
  ["Branch", "Check::Completed", ["result"], ["Variable", "result"]]
]]
```

The JSON parses and each node has the expected operands. The match still
fails [validation](validation.md) because it omits `Check::Skipped`, even
though the original caller only constructs `Check::Completed`.
