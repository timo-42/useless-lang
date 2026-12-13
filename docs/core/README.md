# Typed Core

Core is the private language between the source checker and the backends.
By the time a program reaches Core, the compiler knows which declaration
each reference means. Both backends receive the same validated program.

The entire [first program](../../tests/frontend/examples/first.ul) fits in one JSON
S-expression. Read each tagged array from left to right.

```json
["Program", "main", [], [
  ["Function", "main", [], "Exit", ["Construct", "Exit::Success", []]]
]]
```

The program selects `main` as its entry, declares no extra types and
defines one function. That function takes no parameters and returns an
`Exit` value. The final empty array means the constructor takes no fields.

## Guide

| Question                                   | Read                                |
| ------------------------------------------ | ----------------------------------- |
| How do I write a Core tree in JSON?        | [Representation](representation.md) |
| What does evaluating a tree do?            | [Semantics](semantics.md)           |
| What makes a tree well typed?              | [Validation](validation.md)         |
| Where do imports, bindings and returns go? | [Lowering](lowering.md)             |
| How do the forms work together?            | [Examples](examples.md)             |

## Scope and implementation

[ADR 0004](../../adrs/0004-typed-core.md) defines the initial five forms.
[Proposed ADR 0012](../../adrs/0012-integer-core.md) adds integer literals
and primitive operations in the bootstrap.
The [language specification](../../spec/initial.md) supplies their source
semantics. This guide uses JSON arrays as the concrete notation for those
forms. The shared tests store one tree per `.core` file. The compiler has no JSON
Core input or output command.

The [Go bootstrap](../../src/bootstrap/internal/core/core.go) represents
the entry identity, types, functions and all seven expression forms.
[ADR 0009](../../adrs/0009-shared-core-tests.md) describes the
shared source-to-Core and Core-to-binary fixtures. The separate
[reference evaluator experiment](../../ideas/compiler/core-experiment.md)
explores a larger language with its own syntax.
