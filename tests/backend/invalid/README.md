# Invalid Core inputs

Each [Core program](../../../docs/core/representation.md) here has a
matching JSON file containing `{"reject": true}`. The [backend tests](../../../src/bootstrap/integration/core_test.go)
require both targets to reject it without producing bytes. The adapter
checks fixture shape first. A malformed tree fails the test.

Examples include an [incompatible generic argument](generic-argument.core), a [dangling call](unknown-call.core), an
[incomplete match](missing-branch.core) and a [recursive call in an
unselected branch](recursive-call.core). See the [validation rules](../../../docs/core/validation.md)
and [test guide](../../README.md).
