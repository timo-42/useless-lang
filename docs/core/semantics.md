# Evaluation semantics

[Core guide](README.md) · [Validation](validation.md)

Start by calling the entry function once with no arguments. A function
evaluates its body in a fresh environment containing its parameter values.
The body's value is the function result.

| Form        | Evaluation                                                                                                                                  |
| ----------- | ------------------------------------------------------------------------------------------------------------------------------------------- |
| `Int`       | Read the exact mathematical integer.                                                                                                        |
| `Prim`      | Evaluate both operands once from left to right. Compute an exact sum, difference, product, equality or less-than result.                    |
| `Variable`  | Read the value already bound to this local identity.                                                                                        |
| `Call`      | Evaluate every argument once from left to right in the caller. Bind the values to the callee's parameters in order, then evaluate its body. |
| `Let`       | Evaluate the initializer once in the current environment. Extend that environment with the immutable binding and evaluate the body.         |
| `Construct` | Evaluate every field once from left to right. Produce a value carrying the constructor identity and those values in order.                  |
| `Match`     | Evaluate the input once. Select the branch for its constructor, bind its fields in order and evaluate only that branch's body.              |

For example, consider the following expression with a function `first`
that returns its first parameter.

```json
["Call", "first", [
  ["Construct", "Exit::Success", []],
  ["Construct", "Exit::Failure", []]
]]
```

Both constructors run before the call. The result is `Exit::Success`.
A result-only test cannot tell whether the second argument ran. A compiler
can check this ordering with an evaluation trace, as discussed in
[RFC 0004](../../rfcs/0004-functions.md).

At the host boundary, the [target adapter](../../adrs/0008-entry-artifacts.md)
maps `Exit::Success` to status 0 and `Exit::Failure` to status 1. Both are
ordinary Core values. See the source rules for
[functions](../../spec/initial.md#functions-and-bindings) and
[matching](../../spec/initial.md#closed-types-and-matching).
