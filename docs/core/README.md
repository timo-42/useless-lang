# Typed Core

Core is the private language between the source checker and the backends.
By the time a program reaches Core, the compiler knows which declaration
each reference means. Both backends receive the same validated program.

The entire [first program](../../examples/first.ul) fits in one JSON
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
| How do the five forms work together?       | [Examples](examples.md)             |

## Scope and implementation

[ADR 0004](../../adrs/0004-typed-core.md) defines the five forms.
The [language specification](../../spec/initial.md) supplies their source
semantics. This guide uses JSON arrays as the concrete notation for those
forms. The shared tests store one tree per `.core` file. The compiler has no JSON
Core input or output command.

The [Go bootstrap](../../src/bootstrap/internal/core/core.go) represents
one entry function directly. Its only body is a fieldless `Construct` for
`Exit::Success` or `Exit::Failure`. The built-in type and entry selection
are implicit. User types, helpers, variables, calls, lets and matches below
describe the intended design. The [self-hosted compiler](../../src/compiler/)
has yet to be implemented.

[Proposed ADR 0009](../../adrs/0009-shared-core-tests.md) describes how
both implementations could share frontend, backend and validation cases. The separate
[reference evaluator experiment](../../ideas/compiler/core-experiment.md)
explores a larger language with its own syntax.
