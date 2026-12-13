# Representation

[Core guide](README.md) · [Worked examples](examples.md)

A Core S-expression is a JSON array with a string tag at index zero.
The tag fixes the number and order of the remaining elements. A repeated
slot holds a plain JSON array, including `[]` for zero items. This keeps
the size of each tagged form fixed even when a call has many arguments.

For example, the second operand of `Call` is a list of expressions.

```json
["Call", "choose", [
  ["Variable", "left"],
  ["Construct", "Exit::Failure", []]
]]
```

Strings in identity positions designate resolved declarations. The examples
use readable labels such as `checks::passed` to distinguish declarations
from different modules. Each reference uses the same label as its definition.
A compiler can store indices or handles internally. Local labels refer to
binders in the enclosing function, let or branch.

## Shapes

In the grammar below, quoted tags are literal JSON strings. Lowercase names
stand for slots. An identity is a nonempty JSON string. `list(x)` means a
JSON array of zero or more values of shape `x`. Whitespace is insignificant.

```text
program     = ["Program", entry, list(type), list(function)]
type        = ["Type", typeId, list(constructor)]
constructor = ["Constructor", constructorId, list(field)]
field       = ["Field", fieldId, typeId]
function    = ["Function", functionId, list(parameter), typeId, expr]
parameter   = ["Parameter", localId, typeId]

expr        = ["Int", decimal]
            | ["Prim", operation, list(expr)]
            | ["Variable", localId]
            | ["Call", functionId, list(expr)]
            | ["Let", localId, expr, expr]
            | ["Construct", constructorId, list(expr)]
            | ["Match", expr, list(branch)]
branch      = ["Branch", constructorId, list(localId), expr]
```

Every slot ending in `Id` is an identity. The entry is the function
identity of the entry file's `main`. The program's type list contains
user declarations. The built-in `Exit` and its constructors are always
available. A `Constructor` declares fields. A `Construct` supplies expressions
in that field order. Only the alternatives under `expr` evaluate.

The bootstrap also supplies `Int` without a type declaration. Encode
`decimal` as a string matching `0|-?[1-9][0-9]*` in full. An `operation`
is a [primitive name](validation.md#expression-types). For example,
`["Prim", "int.add", [["Int", "-2"], ["Int", "3"]]]` evaluates to 1.

Parameter and result types are explicit. A let binder gets its type from
the initializer, and a branch binder gets its type from the corresponding
field. The [validator](validation.md) can therefore derive every expression
type from the tree and its declarations.

## Reading JSON

A JSON reader handles delimiters, escaping and lists. A Core reader still
has to check tags, arities and slot shapes. For example, omitting the field
list in `["Construct", "Exit::Success"]` breaks the shape. In contrast,
`["Construct", "Exit::Missing", []]` has the right shape and fails during
declaration lookup. Keeping these errors separate makes negative tests useful.

The [shared tests](../../tests/README.md) use this notation directly.
For example, [success.core](../../tests/backend/success.core) contains
the complete program, and [success.json](../../tests/backend/success.json)
gives its expected exit status.

## Fixture identities

Use `main` for the entry function. Qualify every other function and user
type with its defining module path, including declarations in the entry
file. Append the constructor name to its owner's identity with `::`.
Keep field and local names in their enclosing scopes. The built-in type
and its constructors use `Exit`, `Exit::Success` and `Exit::Failure`.

Visit imports depth first in source order. Emit each module once, after
its dependencies. Preserve declaration order within the type and function
lists and source order within each declaration. See the
[public type fixture](../../tests/backend/modules/public-type.core).

For transforms, number expansions from 1 within each emitted function,
in source evaluation order before optimization. Assign a number when
entering a template, then visit its initializers, result and all branches
in source order. Visit arguments only at substitution sites. Append
`$N` to each local and pattern binder introduced by expansion N and its
references. Keep the original identities of substituted expressions.
See the [hygiene fixture](../../tests/backend/transforms/hygiene.core).
