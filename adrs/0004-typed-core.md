# ADR 0004 — Validate a small typed Core

Status — Accepted

Date — 2026-12-13

## Context

The bootstrap compiler and its successor need a way to isolate mistakes in
name resolution, type checking and code generation. A small intermediate
representation gives us a place to inspect what each compiler understood.

## Options

- Generate target code directly from checked syntax. This keeps the first
  compiler short but ties the backend to every source construct.
- Lower checked syntax to a typed Core. This adds a translation and a
  validator while giving the backend fewer cases to handle.

## Decision

Use a private Core with typed function definitions, resolved declaration
identities and five expression forms for the initial language.

| Form      | Meaning                                                  |
| --------- | -------------------------------------------------------- |
| Variable  | Read a parameter or local binding                        |
| Call      | Evaluate arguments in order and call a resolved function |
| Let       | Evaluate an initializer and bind its result in the body  |
| Construct | Build a resolved constructor from ordered fields         |
| Match     | Inspect a value and evaluate the selected branch         |

For example, the body of the [first program](../rfcs/0002-first-program.md)
becomes `Construct(Exit::Success, [])`. The host adapter maps the result to
a process status. Core has no process-specific expression.

Give the validator the type declarations, function signatures and bodies.
Have it recompute expression types from those inputs independently of the
source checker. Check scope, call and field arguments, branch coverage,
result types and the restrictions on cycles. Run it before code
generation and after each transformation in compiler tests.

## Consequences

Test the validator directly with malformed Core, such as a match missing a
constructor. A failure after successful source checking indicates a compiler
bug. Keep shared conformance tests focused on observable program behavior
so a second compiler can use another internal representation.

Measure the extra compilation time separately. Syntax checking can stop
after parsing. Review any new Core form alongside the additional rules and
operations it requires.

## References

- [Core guide and JSON notation](../docs/core/README.md)
- [Design goals](0003-language-design-goals.md)
- [Functions](../rfcs/0004-functions.md)
- [Closed types](../rfcs/0005-closed-types.md)
- [Modules](../rfcs/0006-modules.md)
- [Compiler tests](../tests/README.md)
- [Proposed shared Core fixtures across compiler stages](0009-shared-core-tests.md)
