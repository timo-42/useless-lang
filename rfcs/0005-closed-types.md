# RFC 0005 — Closed types and exhaustive matching

Status — Accepted

## Motivation and examples

Adding a new outcome should make the compiler point to every decision that
needs review. This [program](0002-first-program.md) exits with status 0
and produces no output.

```text
type Check {
    Completed(result: Exit)
    Skipped()
}

function status(check: Check) -> Exit {
    return match check {
        case Check::Completed(result) {
            result
        }
        case Check::Skipped() {
            Exit::Failure()
        }
    }
}

function main() -> Exit {
    return status(Check::Completed(Exit::Success()))
}
```

Adding `Cancelled()` to `Check` makes this program invalid. Report the missing
`Check::Cancelled` at the match in `status`. Adding a branch that produces
`Exit::Failure()` restores coverage.

## Language rules

- A type declaration introduces a distinct type with one or more named
  constructors. Two declarations with identical fields remain distinct.
  A type with one constructor represents a record.
- Constructor names are unique within a type. Field names are unique within
  a constructor. Each field has a declared type. For the first subset,
  reject cycles in field types so every value has a finite inline layout.
- Construct a value with the type and constructor names. Supply fields in
  declaration order with exactly the declared types. Evaluate fields once
  from left to right. Empty constructors take empty parentheses.
- Evaluate the matched expression once. Require exactly one branch per
  constructor of its type. Reject duplicate or unrelated constructors at
  the branch and list missing ones at the match.
- Bind every field in order within its branch using the
  [local binding rules](0004-functions.md). Check every branch against the
  same result type. Evaluate only the selected branch. Its final expression
  supplies the match value. Reject `return` inside a branch.

## Bootstrap impact

One construction rule and one match rule cover both records and alternatives.
The bootstrap compiler can use the same coverage checks for the built-in
`Exit` and user types. A self-hosted compiler could represent token kinds
this way. Storage for a whole syntax tree remains an open problem.

## Alternatives and open questions

A catch-all branch would hide missing decisions when a type grows. Requiring
every constructor by name keeps those changes visible. How often do users
need to ignore a field when matching a record?

## Implementation

- [x] [Specify closed types and matching](../spec/initial.md#closed-types-and-matching)
- [x] [Add positive and negative conformance cases](../tests/conformance/initial.md#closed-types-and-matching)
- [ ] Implement and test affected stages
- [ ] Update examples and documentation
