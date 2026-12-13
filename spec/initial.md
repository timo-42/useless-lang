# Initial language specification

These rules cover the first executable subset. The build supplies a source
root and an entry file. The [bootstrap convention](../adrs/0008-entry-artifacts.md) uses
an explicit entry file and the `.ul` extension. See the [index](index.md) for the corresponding decisions and tests.

## Entry point

[RFC 0002](../rfcs/0002-first-program.md) · [Conformance cases](../tests/conformance/initial.md#entry-point)

The entry file must define one function named `main` with no parameters
and result type `Exit`. The compiler supplies the name `Exit` in every file.
Its definition follows the [closed type rules](#closed-types-and-matching).

```text
type Exit {
    Success()
    Failure()
}
```

The host calls `main` once. `Exit::Success()` gives process status 0 and
`Exit::Failure()` gives status 1. Both executions leave standard output
and standard error empty. Report a missing entry function against the
entry file, an invalid signature at its declaration and an unknown
constructor at its name.

## Source and formatting

[RFC 0003](../rfcs/0003-source-and-formatting.md) · [Conformance cases](../tests/conformance/initial.md#source-and-formatting)

Read UTF-8 source. Accept spaces, tabs, LF and CRLF between tokens. A
`//` comment runs to the end of the line or file. Reject malformed UTF-8,
NUL and a bare carriage return at their first offending byte.

Identifiers start with an ASCII letter and continue with ASCII letters,
digits or underscores. Names are case sensitive. Reserve `function`, `let`, `return`,
`type`, `match`, `case`, `import`, `public`, `if`, `else`, `transform`, `infix`, `and` and `or`.
Match whole words so that `match_result` and `if_enabled` remain identifiers.

A name is a non-keyword identifier. Parse each file independently of its
imports. Brackets indicate optional syntax and braces indicate repetition.

```text
file        = { import } { [ "public" ] ( function | transform | type ) }
import      = "import" name { "::" name } "::" "{" export { "," export } "}"
export      = name | "and" | "or"
names       = name { "," name }
function    = "function" name [ typeParams ] signature body
transform   = ( "transform" name [ typeParams ] | "infix" "transform" export ) signature body
signature   = "(" [ parameters ] ")" "->" typeRef
parameters  = parameter { "," parameter }
parameter   = name ":" typeRef
typeRef     = name [ typeArgs ]
typeArgs    = "[" typeRef { "," typeRef } "]"
typeParams  = "[" names "]"
type        = "type" name [ typeParams ] "{" constructor { constructor } "}"
constructor = name "(" [ parameters ] ")"
body        = "{" { binding } "return" expression "}"
binding     = "let" name "=" expression
block       = "{" { binding } expression "}"
expression  = conjunction { "or" conjunction }
conjunction = primary { "and" primary }
primary     = name | name [ typeArgs ] arguments | typeRef "::" name arguments | match | conditional
            | "transform" export [ typeArgs ] arguments | "(" expression ")"
conditional = "if" expression block "else" ( block | conditional )
arguments   = "(" [ expression { "," expression } ] ")"
variant     = name "::" name
match       = "match" expression "{" branch { branch } "}"
branch      = "case" variant "(" [ names ] ")" block
```

Formatting uses four spaces per level, LF and one final newline. Put each
declaration, binding, constructor declaration, `return` and branch on its
own line.
Keep opening braces with their headers and indent block contents one level.
Separate top-level declarations with one blank line. Preserve declaration,
import and branch order. Keep comments with their tokens. Formatting twice
must produce the same bytes as formatting once.

## Functions and bindings

[RFC 0004](../rfcs/0004-functions.md) · [Conformance cases](../tests/conformance/initial.md#functions-and-bindings)

- Every parameter and function result has a declared type. Function names
  are visible throughout their module regardless of declaration order.
- A call names a function and supplies exactly one argument per parameter.
  Check each argument against the corresponding type. Conversions must be
  explicit. A type mismatch is an error at the argument.
- Evaluate all arguments once from left to right before entering the body,
  even if the function ignores an argument.
- Evaluate each `let` initializer once in source order. The immutable name
  takes the initializer's type and becomes visible after the initializer.
  Reject a repeated parameter or a binding that hides a visible local name.
- After zero or more bindings, every function body must end with exactly
  one `return` followed by an expression. Evaluate that expression once
  and return its value to the caller. Reject a result whose type differs
  from the declared result type.
- Only a function body can contain `return`, in that final position.
  A [match](#closed-types-and-matching) or
  [conditional](#conditional-expressions) branch ends with an
  expression whose value becomes the value of the enclosing expression.
- For this first subset, reject cycles in the function call graph, including
  calls in unselected branches. Report the chain of calls forming the cycle.

Reject a bare final expression at its first token and suggest inserting
`return` before it. Reject `return` without a result expression.

## Closed types and matching

[RFC 0005](../rfcs/0005-closed-types.md) · [Conformance cases](../tests/conformance/initial.md#closed-types-and-matching)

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
  [local binding rules](#functions-and-bindings). Check every branch against the
  same result type. Evaluate only the selected branch. Its final expression
  supplies the match value. Reject `return` inside a branch.

## Generic data types

[RFC 0010](../rfcs/0010-generic-data-types.md) · [Conformance cases](../tests/conformance/initial.md#generic-data-types)

- A closed type may declare one or more type parameters, as in
  `type Pair[A, B]`. Each name is unique, cannot hide a name in module
  scope and is available only in the declaration's field types.
  Check every declaration even if unused. Reject cycles through field
  types, including dependencies inside type arguments.
- Supply exactly one explicit type argument per parameter in declaration
  order. Arguments may themselves be applied types. The declaration and
  all ordered arguments determine identity, even for an unused parameter.
  Check visibility through the entire argument list in public signatures.
- In `Option[Exit]::Some(value)` substitute `Exit` for `T` in the field
  types before checking the arguments. Require the type arguments even
  for `Option[Exit]::None()`. Cases use `Option::Some(value)` and
  `Option::None()`. The subject fixes the arguments and field bindings.
  Apply the usual [exhaustiveness rules](#closed-types-and-matching).
- Functions and transforms can use concrete applied types in signatures
  and bodies. They may also declare [their own parameters](#generic-functions-and-transforms).
- The bundled [std::option](../src/std/option.ul) defines `Option[T]`
  with `None()` and `Some(value: T)`. The bundled
  [std::result](../src/std/result.ul) defines `Result[T, E]` with
  `Ok(value: T)` and `Err(error: E)`. These modules take precedence over
  local files just like [std::bool](#booleans).

## Modules and imports

[RFC 0006](../rfcs/0006-modules.md) · [Conformance cases](../tests/conformance/initial.md#modules-and-imports)

Each source file under one source root defines a module, subject to the
[standard module rules](#generic-data-types). Join its relative
path components with `::` after removing the file extension. Each component
must be a valid [identifier](#source-and-formatting). Reject duplicate
module paths.

Declarations are private to the file by default. A public type exposes all
its constructors. Public signatures and public constructor fields may refer
only to public types or the built-in `Exit`.

Imports precede declarations and select public names directly from their
defining module. Importing a type lets callers qualify its constructors
through the type name. Imports do not re-export names. Reject collisions
between imports, local declarations and the built-in type at module scope.
Reject cycles and report the module path through the cycle.

Report a missing export at the imported name even when it is unused.

## Booleans

[RFC 0007](../rfcs/0007-bool.md) · [Conformance cases](../tests/conformance/initial.md#booleans)

The standard module `std::bool` takes precedence over a source file at
`std/bool.ul`. Select its exports with ordinary explicit imports.

```text
import std::bool::{Bool, not, equal, not_equal, xor}
```

`Bool` is a closed type with constructors `Bool::False()` and `Bool::True()`.
The [usual type and match rules](#closed-types-and-matching) apply.
A separately declared type with the same constructors is distinct.

All four functions take and return only `Bool`. They follow the
[ordinary call rules](#functions-and-bindings).

- `not(value)` returns the opposite constructor.
- `equal(left, right)` returns true exactly when the constructors agree.
- `not_equal(left, right)` and `xor(left, right)` return true exactly when
  the constructors differ.

## Conditional expressions

[RFC 0008](../rfcs/0008-conditionals.md) · [Conformance cases](../tests/conformance/initial.md#conditional-expressions)

Construct [Boolean](#booleans) values with `Bool::True()` and `Bool::False()`.
The words `true` and `false` are ordinary identifiers. A conditional does
not import any names or modules.

An `if` expression evaluates its condition once. Require the exact standard
Boolean type and report a mismatch at the condition. Evaluate only the
first block for `Bool::True()` and only the alternative for `Bool::False()`. Every conditional
requires an `else`. An `else if` is a nested conditional in the alternative.

Check both branches using the [match block rules](#closed-types-and-matching).
Each block has its own local bindings and ends in a value expression.
Both results must have the same type. Report a mismatch at the alternative
result. A branch cannot contain a `return`.

## Expression transforms

[RFC 0009](../rfcs/0009-transforms.md) · [Conformance cases](../tests/conformance/initial.md#expression-transforms)

Declare a typed expression template with `transform` in place of
`function`. Apply the same signature, visibility, body, binding and
cycle checks as for functions. Only a function can be the entry point.
Import public transforms explicitly from other files. Invoke a transform
with `transform name(arguments)` or [explicit type arguments](#generic-functions-and-transforms). Reject ordinary calls to transforms
and marked calls to functions at the called name.

Check every argument against its parameter type, including unused
arguments. Check the template body in its defining module. At each use
of a parameter, substitute the caller's expression with its original
bindings. A skipped use evaluates nothing. Two uses evaluate twice.
A template can bind an argument with `let` to evaluate it once.
Locals and pattern variables introduced by the template are fresh at
each invocation. They cannot capture names in an argument.

Reject expansion cycles. The bootstrap limits expansion to 256 active
invocations and 65,536 expression visits during substitution per function.
Report `expansion_limit` at the outer invocation when a limit is exceeded.

## Short-circuit Boolean expressions

[RFC 0009](../rfcs/0009-transforms.md) · [Conformance cases](../tests/conformance/initial.md#short-circuit-boolean-expressions)

Only the bundled `std::bool` module may declare `public infix transform`,
and only for `and` and `or`. Infix syntax selects those declarations
directly. The explicit forms `transform and(a, b)` and `transform or(a, b)`
require the corresponding imports outside the module.

Both operands and the result have the standard [Boolean type](#booleans).
Check both operands. Evaluate the left operand once. For `and`, evaluate
and return the right operand only when the left is `Bool::True()`.
For `or`, do so only when the left is `Bool::False()`. Otherwise the result
equals the left operand. Both operators associate to the left. `and` binds
more tightly than `or`. Parentheses can group any expression.

## Generic functions and transforms

[RFC 0011](../rfcs/0011-generic-functions-and-transforms.md) · [Conformance cases](../tests/conformance/initial.md#generic-functions-and-transforms)

Functions and prefix transforms may declare ordered type parameters
after the name. Use the same [name and visibility rules](#generic-data-types)
as for data types. The parameters are in scope in the signature and body.
The entry function and infix transforms cannot have type parameters.

Check the body even if there are no calls. Treat each parameter as a
distinct opaque type. It may be bound, returned, passed to another
declaration or used inside a type such as `Option[T]`. A match may
inspect the known constructors of `Option[T]` and bind a payload of type
`T`. It cannot inspect an unconstrained `T` directly. Check cycles between
declarations even when a recursive call changes the type arguments.

Supply every type argument explicitly, as in `identity[Exit](value)`
and `transform unwrap_or[Exit](option, fallback)`. Substitute arguments
in declaration order throughout the signature. Check every value argument
against that signature, including skipped arguments. The resulting type
is the substituted return type. Type arguments are never runtime values.

Preserve [eager function evaluation](#functions-and-bindings) and
[hygienic transform expansion](#expression-transforms). A substituted
expression retains the caller's type bindings as well as its local names.
The bundled [std::option](../src/std/option.ul) exports
`transform unwrap_or[T](option: Option[T], fallback: T) -> T`.
It evaluates the option once and evaluates the fallback only for `None()`.
