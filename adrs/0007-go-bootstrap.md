# ADR 0007 — Write the bootstrap compiler in Go

Status — Accepted

Date — 2026-12-13

## Context

The first compiler needs to build enough Useless to compile its successor.
We want short edit and test cycles and a simple way to build the
[`ul` executable](0002-suite-cli.md) for a different host. For example,
a developer on macOS ARM64 should be able to build a copy of `ul` that
runs on Linux AMD64.

## Options

- Go offers cross-compilation, automatic memory management and standard
  packages for binary encoding, JSON diagnostics and testing.
- Rust can express Core variants with enums and exhaustive matches. Its
  ownership rules would also shape how the bootstrap compiler stores trees.
- C and Zig give direct control over layout and allocation. Both would
  require us to choose how to manage compiler data structures up front.

## Decision

Write the [bootstrap compiler](../src/bootstrap/) in Go. Start with the
standard library and keep the compiler buildable with `CGO_ENABLED=0`.

Keep the compiler host separate from the Useless output target. Go's
`GOOS` and `GOARCH` select where the resulting `ul` executable runs.
Each build of `ul` should be able to compile validated Core to either
[WebAssembly or Linux AMD64](0006-initial-targets.md).

## Consequences

Test cross-building `ul` separately from running Useless programs. For
example, building a Linux AMD64 copy of `ul` on macOS checks the Go
toolchain. Running the macOS copy of `ul` to produce a Linux executable
and checking its exit status on Linux exercises the Useless backend.

Go manages memory inside the bootstrap compiler. Useless program memory
management, code emission and linking remain separate decisions.

Measure compiler rebuild time separately from the time `ul` spends
checking syntax and compiling programs. Keep the shared tests independent
of Go so the self-hosted compiler can run the same cases.

## References

- [Design goals](0003-language-design-goals.md)
- [Validated Core](0004-typed-core.md)
- [Shared compiler tests](../tests/README.md)
- [Self-hosting roadmap](../ROADMAP.md#3-work-toward-self-hosting)
