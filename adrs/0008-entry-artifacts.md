# ADR 0008 — Emit the first program directly as Wasm and ELF

Status — Accepted

Date — 2026-12-13

## Context

The [first program](../rfcs/0002-first-program.md) constructs one of two
nullary values. We want to run the same entry cases on [both targets](0006-initial-targets.md)
from a bootstrap build that needs only the Go toolchain.

## Options

- Let a host C toolchain handle instruction selection and linking. This
  requires configuring a cross-toolchain for each output target.
- Encode the two small artifacts directly. The compiler then owns their
  binary layout and needs execution tests for each target.

## Decision

Use `.ul` for source files. Pass the entry file, target and output path to
[`ul compiler`](../src/bootstrap/README.md). The bootstrap compiler uses the
entry file's directory as the source root for [imports](../spec/initial.md#modules-and-imports).

Map the validated Core constructor to status 0 for success or 1 for failure.
Emit the artifact in memory, without an external assembler or linker.

- WebAssembly exports a single `main` function with no parameters and one
  `i32` result. There are no imports. The [Node host](../tools/run-wasm.mjs)
  calls it once and sets the process status. Host errors report a diagnostic
  and exit with 2.
- Linux AMD64 uses a statically linked ELF64 executable with a single
  readable, executable load segment. Its entry code passes the status to
  the Linux exit system call.

## Consequences

The [Go compiler](0007-go-bootstrap.md) can generate either artifact on
both development and CI hosts. Running the outputs requires Node or a
compatible WebAssembly host, and Linux AMD64 for the native executable.
The first program needs no general calling convention or runtime library.
Revisit these choices when lowering calls, data or host services.

## References

- [Entry conformance tests](../tests/conformance/initial.md#entry-point)
- [Structured diagnostics](0005-diagnostics.md)
