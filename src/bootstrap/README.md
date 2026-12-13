# Bootstrap compiler

The [Go bootstrap compiler](../../adrs/0007-go-bootstrap.md) will compile
the subset of Useless needed to build the [self-hosted compiler](../compiler/).

Start with the Go standard library and keep builds working with
`CGO_ENABLED=0`. The host selected by `GOOS` and `GOARCH` runs the compiler.
Both [output targets](../../adrs/0006-initial-targets.md) share the same
[validated Core](../../adrs/0004-typed-core.md).
