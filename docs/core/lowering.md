# Lowering source to Core

[Core guide](README.md) · [Worked examples](examples.md)

The [bootstrap frontend](../../src/bootstrap/internal/frontend/frontend.go)
checks the entry and its dependencies, then [lowers every declaration](../../src/bootstrap/internal/frontend/lower.go).
For example, the source expression `Exit::Success()` becomes
`["Construct", "Exit::Success", []]`. The Go implementation stores the
resolved constructor as a constant.

## Lowering the initial language

For the [initial language](../../spec/initial.md), the following
translation preserves the five forms of [ADR 0004](../../adrs/0004-typed-core.md).

1. Resolve [modules and imports](../../spec/initial.md#modules-and-imports).
   Check visibility, missing exports and import cycles here. An imported
   call uses the defining function's identity. Imports and `public` have
   no expression form.
2. Collect type declarations, constructor fields and function signatures.
   Preserve field and parameter order. Select the entry file's `main`.
3. Translate each local read to `Variable`, each function application to
   `Call` and each constructor application to `Construct`. Preserve the
   order of arguments and fields.
4. Use the expression following the final `return` as the function result.
   Wrap it in a `Let` for each preceding binding, working backwards so the
   first initializer runs first.
5. Lower a match input once and create a `Branch` for each source case.
   Bind its field names in order. Lower the branch's bindings the same way
   as a function's, using its final expression directly.
6. [Validate](validation.md) the resulting program before either backend
   consumes it.

[Boolean literals and conditionals](../../spec/initial.md#boolean-literals-and-conditionals)
use these same rules. Lower each literal to a nullary `Construct` of
`std::bool::Bool::True` or `std::bool::Bool::False`. Lower `if` to one
`Match` with the condition as subject and branches in true, false order.
An `else if` places the next match inside the false branch. Compare the
[conditional](../../tests/frontend/conditionals/enabled.ul) and the
[explicit match](../../tests/frontend/conditionals/explicit_match.ul)
against their [shared tree](../../tests/backend/conditionals/enabled.core).

For example, these statements inside a function bind `a` before `b`.

```text
let a = Exit::Success()
let b = a
return b
```

The inner initializer can read the outer binder because it appears in the
outer let's body.

```json
["Let", "a", ["Construct", "Exit::Success", []],
  ["Let", "b", ["Variable", "a"], ["Variable", "b"]]]
```
