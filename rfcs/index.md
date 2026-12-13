# RFC index

Find proposals by feature or related terminology. See the [RFC guide](README.md)
for statuses and the proposal template.

| RFC and title                                                       | Status | Topics                                                                                       | Related ADRs and spec sections                                                                    |
| ------------------------------------------------------------------- | ------ | -------------------------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------------- |
| [0002 — First executable program](0002-first-program.md)            | Draft  | Entry function, main, Exit, process status                                                   | [Typed Core](../adrs/0004-typed-core.md)                                                          |
| [0003 — Source text and formatting](0003-source-and-formatting.md)  | Draft  | UTF-8, comments, identifiers, grammar, formatter                                             | [Design goals](../adrs/0003-language-design-goals.md), [Diagnostics](../adrs/0005-diagnostics.md) |
| [0004 — Functions and immutable bindings](0004-functions.md)        | Draft  | Explicit return, strict evaluation, argument order, let, type checking, explicit conversions | [Typed Core](../adrs/0004-typed-core.md)                                                          |
| [0005 — Closed types and exhaustive matching](0005-closed-types.md) | Draft  | Nominal enums, records, constructors, match, exhaustiveness                                  | [Typed Core](../adrs/0004-typed-core.md), [Diagnostics](../adrs/0005-diagnostics.md)              |
| [0006 — File modules and explicit imports](0006-modules.md)         | Draft  | Module paths, visibility, public exports, dependencies                                       | [Typed Core](../adrs/0004-typed-core.md)                                                          |
