# RFC 0002 — First executable program

Status — Implemented

## Motivation and examples

The first program should exercise the whole path from source to a running
command. A process exit status gives the shared test suite a result it can
observe without a printing library.

```text
function main() -> Exit {
    return Exit::Success()
}
```

Running the executable returns status 0. Changing `Success` to `Failure`
changes the status to 1. Both runs leave standard output and standard error
empty.

## Language rules

The entry file must define one function named `main` with no parameters
and result type `Exit`. The compiler supplies the name `Exit` in every file.
Its definition follows the [closed type rules](0005-closed-types.md).

```text
type Exit {
    Success()
    Failure()
}
```

The host calls `main` once and maps the returned constructor to the status
above. Returning `Exit::Failure()` is a valid execution. A build must succeed
before the test runner checks the program's status.

```text
function main() -> Exit {
    return Exit::Unknown()
}
```

Reject this program at `Unknown` because `Exit` has no such constructor.
Report a missing entry function against the entry file and an invalid
signature at its declaration.

## Bootstrap impact

Start with one input file and these two possible results. The first compiler
can recognize the built-in type before it supports user declarations. Run
both programs and the rejection case against each compiler stage using the
[shared tests](../tests/README.md).

## Alternatives and open questions

An integer status would allow more exit codes and require integer semantics
in the first program. Two outcomes suffice for the first milestone. How the
build selects an entry file belongs to the toolchain.

## Implementation

- [x] [Specify entry point](../spec/initial.md#entry-point)
- [x] [Add positive and negative conformance cases](../tests/conformance/initial.md#entry-point)
- [x] Implement and test the Wasm and Linux AMD64 backends in [PR #7](https://github.com/timo-42/useless-lang/pull/7)
- [x] Add the [example](../tests/frontend/examples/first.ul) and [build instructions](../src/bootstrap/README.md)
