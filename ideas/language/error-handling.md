# Recoverable errors and cleanup

Status — Idea

Which exits should run deferred actions?

Consider two different outcomes when a compiler reads a file. Missing input is recoverable. An internal invariant failure may make continued execution unreliable. The [first program](../../rfcs/0002-first-program.md) only models the final process status.

## Propagating a failure

A library could represent success and failure with a [generic](generics.md) closed type. An explicit match can translate the error or return it unchanged.

```text
type Result[Value, Error] {
    Success(value: Value)
    Failure(error: Error)
}

function load(path: Path) -> Result[Bytes, FileError] {
    let file = open(path)?
    defer close(file)
    read_all(file)
}
```

In this sketch the question mark evaluates its input once. On success it binds the payload. On failure it returns the same error in the enclosing function’s result type. Require an explicit mapping when the error types differ. Compare this with spelling out both branches, particularly when a reviewer needs to locate every early exit.

## Ordering and failure

Register cleanup only after its declaration executes. Run registered actions in reverse order when leaving a scope normally, returning early, propagating failure or transferring control out of a loop body. A process-aborting trap would skip them. This distinction matters for files that must be flushed.

Try failing open, read and close independently with [fault injection](../libraries/testing.md). An open failure should never close a handle. A failed read should close it exactly once. If close can fail too, silently discarding that error could lose data. Compare restricting deferred actions to infallible operations with an explicit close that can return a second error. Decide which error the caller sees before proposing shorthand.
