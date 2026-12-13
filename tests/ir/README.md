# Typed Core validation cases

These cases exercise [Core validation](../../adrs/0004-typed-core.md)
directly. The [sharing proposal](../../adrs/0009-shared-core-tests.md)
lets each compiler translate symbolic references into its own identities.
Run the [Go adapter](../../src/bootstrap/internal/core/core_test.go) from
the repository root with the following command.

```sh
(cd src/bootstrap && CGO_ENABLED=0 go test -count=1 -v ./internal/core)
```

## Entry functions

The [Core guide](../../docs/core/representation.md) shows full programs
as JSON S-expressions. The entry suite flattens the single function into
one object and adds the expected validation outcome.

[entry.jsonl](entry.jsonl) contains one JSON object per line. Each object
describes a single function whose body constructs a value with no fields.

```json
{"case":"failure","name":"main","parameters":[],"result":"Exit","construct":"Exit::Failure","valid":true}
```

All six fields are required. Give each case a unique nonempty `case` label
and a nonempty function `name`. Use an ordered array of type labels for
`parameters`, a type label for `result` and a constructor label for
`construct`. The boolean `valid` gives the expected validator outcome.

The only known type is `Exit`. Its constructors are `Exit::Success` and
`Exit::Failure`. In either kind of reference, `unknown` represents an
identity absent from the declaration table. Pass that identity through to
the validator. Treat any other unrecognized label as a fixture error.

Accept exactly a parameterless `main` returning `Exit` with either known
constructor. Both outcomes are well typed. The [source suite](../entry/)
checks their different process statuses.

## Extending coverage

Add cases alongside support for the remaining [Core forms](../../adrs/0004-typed-core.md).
Exercise variable scope and let initializers, call argument types and cycles,
constructor field types and cycles, and match coverage and branch result
types. Include invalid expressions in unselected branches. Follow the
[function](../../spec/initial.md#functions-and-bindings) and
[closed type](../../spec/initial.md#closed-types-and-matching) rules.
