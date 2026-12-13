# Lowering source to Core

[Core guide](README.md) · [Worked examples](examples.md)

The [bootstrap frontend](../../src/bootstrap/internal/frontend/frontend.go)
checks the entry and its dependencies, then [lowers concrete declarations](../../src/bootstrap/internal/frontend/lower.go).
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

[Conditional expressions](../../spec/initial.md#conditional-expressions)
use these same rules. Lower `if` to one `Match` with the condition as
subject and branches for `std::bool::Bool::True` and
`std::bool::Bool::False` in that order.
An `else if` places the next match inside the false branch. Compare the
[conditional](../../tests/frontend/examples/conditional.ul) and the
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

## Expression transforms

Check the [template](../../spec/initial.md#expression-transforms) and its
arguments before lowering. Omit transform declarations from Core. Lower
the body at the invocation, visiting each substituted argument in the
caller’s environment. Ordinary calls inside the body retain their resolved
function identity. Follow the [binder naming rules](representation.md#fixture-identities)
for introduced names.

The standard [infix example](../../tests/frontend/examples/transforms.ul)
and [explicit calls](../../tests/frontend/transforms/explicit.ul) use the
same substitution. In the [resulting tree](../../tests/backend/transforms/precedence.core),
the inner match appears only in the false branch of the outer disjunction.

## Generic data types

Check [generic declarations](../../spec/initial.md#generic-data-types)
once, with a distinct type parameter for each name. For each concrete
application, substitute the arguments into every constructor field.
A pattern uses the same constructor identity as the constructed value.
The [nested result](../../tests/backend/generics/result.core) shows the
concrete field types and branch bindings.

Keep ordinary types in declaration order. Append concrete applications
once each, in order of first use during lowering. Visit type arguments
from left to right before recording the enclosing type. Process fields
of queued types in turn, including those of unselected constructors.
Use the qualified type name followed by bracketed, comma-separated
argument identities, such as `std::result::Result[std::option::Option[Exit],Exit]`.
The builtin `Exit` keeps its existing identity. Templates have no Core
declaration. Validation and emission use ordinary closed types.

Nested substitutions can double the length of a type name at each step.
The bootstrap compiler limits the combined size of distinct applied type
identities to 1 MiB per program. It reports `expansion_limit` at the
declaration whose application exceeds that budget.

## Generic functions and transforms

After checking a generic body with abstract parameters, lower only
the concrete applications that occur in emitted code. Use the same
queue and 1 MiB identity budget as for [data types](#generic-data-types).
Visit call arguments before recording the target. For each new function
identity, substitute its type arguments in the result, parameters and
body. Reuse that function on subsequent calls. The [imported example](../../tests/backend/generics/forward.core)
uses `helpers::wrap[Exit]` twice and defines it once.

Expand a transform in its defining module with the invocation's type
bindings. When expanding an argument, restore the caller's type bindings
and local names. The [defaults tree](../../tests/backend/generics/defaults.core)
contains a call to `defaults::eager[Exit]`. The transform becomes a match
with the recovery call in the `None` branch.

## Exact integers and comparisons

For the [integer extension](../../adrs/0012-integer-core.md), strip redundant
leading zeros from decimal literals. Translate unary minus to subtraction
from zero. Use `int.add`, `int.sub`, `int.mul`, `int.eq` and `int.lt` for
`+`, `-`, `*`, `==` and `<`. A comparison brings in the bundled Boolean
module even when its names are absent from the source scope.

Negate equality for `!=` and less-than for `>=` with a Boolean match.
For `>` and `<=`, save the left operand and then the right in fresh lets.
Compare the saved right value to the left with `int.lt` and negate the
result for `<=`. See the [ordered calls](../../tests/backend/integers/bounds.core).
