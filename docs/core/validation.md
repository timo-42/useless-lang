# Validation

[Core guide](README.md) · [Shared test cases](../../tests/backend/invalid/README.md)

Given declarations, signatures and bodies, recompute types independently
of the source checker. [ADR 0004](../../adrs/0004-typed-core.md) calls for
validation before code generation and after each transformation in
compiler tests. A rejection after successful source checking indicates a
compiler bug.

## Declarations

Resolve each identity to one declaration of the expected kind. Collect
function signatures before checking bodies so forward calls work. Check
that parameter, result and field types exist. Types are nominal, so two
declarations with identical fields still define different types.

Each closed type has at least one constructor. Constructors are unique
within their type and fields within their constructor. Check that the
selected [entry](../../spec/initial.md#entry-point) is `main` with no
parameters and result `Exit`.

## Expression types

Start each body with its parameters in scope. Require its computed type
to equal the declared result type.

| Form        | Checks                                                                                                                          | Computed type             |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------- | ------------------------- |
| `Int`       | Require a canonical signed decimal string.                                                                                      | Built-in `Int`            |
| `Prim`      | Require two `Int` operands and a listed operation.                                                                              | See below                 |
| `Variable`  | The binder is in scope.                                                                                                         | Binder's type             |
| `Call`      | The function exists. Argument count and types agree with the signature in order.                                                | Declared result           |
| `Let`       | Check the initializer before introducing the binder. Check the body in the extended scope.                                      | Body type                 |
| `Construct` | The constructor exists. Field count and types agree with the declaration in order.                                              | Owning type               |
| `Match`     | Cover each constructor of the input type exactly once. Bind one local per field in order inside its branch. Check every branch. | Common branch result type |

`int.add`, `int.sub` and `int.mul` return `Int`. The comparisons `int.eq`
and `int.lt` require and return `std::bool::Bool` with exactly its two
nullary constructors. Reject attempts to redeclare, construct or match
the built-in `Int`.

Reject repeated parameters and local bindings that hide a visible local.
For the initial subset, reject cycles in the graph from each type to its
field types and in the graph from each function to its callees. Include
calls in every branch, even when the input is a known constructor.
[Evaluation](semantics.md) selects one branch only after validation.

## Bootstrap coverage

The [backend](../../src/bootstrap/internal/backend/backend.go) runs the
[validator](../../src/bootstrap/internal/core/validate.go) on the complete
program before evaluating the entry. The [negative backend cases](../../tests/backend/invalid/README.md)
exercise rejection even for errors in unselected branches.
