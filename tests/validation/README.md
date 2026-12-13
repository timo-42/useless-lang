# Core validation cases

Each [Core program](../../docs/core/representation.md) lives in a `.core`
file. Its matching `.json` file contains a single boolean field named
`valid`. The [bootstrap test adapter](../../src/bootstrap/integration/core_test.go)
decodes the tree, calls the validator directly and compares its decision
with that field.

| Input                                                  | Reason for rejection                  |
| ------------------------------------------------------ | ------------------------------------- |
| [wrong-name.core](wrong-name.core)                     | The entry function is called `start`. |
| [unexpected-parameter.core](unexpected-parameter.core) | The entry function takes a parameter. |
| [unknown-result.core](unknown-result.core)             | The result type has no declaration.   |
| [unknown-constructor.core](unknown-constructor.core)   | The constructor has no declaration.   |

The bootstrap adapter recognizes `Exit`, `Exit::Success` and `Exit::Failure`.
Use the explicit label `unknown` for a dangling result or constructor
reference. An unsupported label, malformed tree or missing expectation
fails the test even when the expected decision is rejection.

The [backend suite](../backend/) exercises both valid entry constructors
through validation and emission. See the [test guide](../README.md) for
commands and the [validation rules](../../docs/core/validation.md) for
cases to add as the compiler grows.
