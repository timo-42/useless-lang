# ADR 0006 — Target WebAssembly and Linux AMD64 first

Status — Accepted

Date — 2026-12-13

## Context

[ADR 0004](0004-typed-core.md) establishes a private typed Core and requires
validation before code generation. The first targets should exercise that
boundary with both a portable module and a native executable.

## Options

- Compile first to WebAssembly and run that module on Linux. This would
  require a WebAssembly runtime for Linux programs.
- Generate WebAssembly and native Linux AMD64 code independently from
  validated Core. This requires two backends and gives us two ways to
  check the same program's behavior.

## Decision

Use one frontend and two independent backends.

```text
Useless source
    |
    v
Validated typed Core
    |
    +--> WebAssembly backend --> Wasm module
    |
    +--> Linux AMD64 backend --> native x86-64 Linux executable
```

The frontend parses source, resolves names, checks types and lowers the
program to Core. Validate Core before passing it to either backend. Each
backend handles its own target representation and entry code. Neither
target depends on output from the other.

## Consequences

Both targets must implement the [same entry behavior](../spec/initial.md#entry-point).
On Linux AMD64, the executable reports the process status. For WebAssembly,
a command host must run the module and report the corresponding status.
Keep that mapping outside Core.

Run the [entry cases](../tests/conformance/initial.md#entry-point) through
both backends. Check that success exits with 0 and failure exits with 1,
with no output in either case. A build or host failure must be distinguishable
from a program returning `Exit::Failure()`.

[ADR 0008](0008-entry-artifacts.md) defines the first WebAssembly host,
entry ABI and native artifact layout. [ADR 0007](0007-go-bootstrap.md) covers building the compiler
itself for different hosts.

## References

- [First executable program](../rfcs/0002-first-program.md)
- [Backend and host alternatives](../ideas/compiler/backends.md)
- [Bootstrap roadmap](../ROADMAP.md#2-build-the-bootstrap-compiler)
