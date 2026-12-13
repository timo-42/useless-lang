# Roadmap

## 1. Define the language

- Discuss the intended users, goals and non-goals in a language philosophy RFC.
- Propose a small first program and specify its observable behavior.
- Identify the capabilities a compiler written in Useless would need.
  Use these to prioritize feature proposals.

## 2. Build the bootstrap compiler

- Build the [bootstrap compiler in Go](adrs/0007-go-bootstrap.md) and verify
  that it cross-compiles for Linux AMD64.
- Lower Useless source to [validated typed Core](adrs/0004-typed-core.md).
- Implement the [WebAssembly and Linux AMD64 backends](adrs/0006-initial-targets.md)
  from that same Core. Run the [first program](rfcs/0002-first-program.md)
  on both targets and verify both exit statuses.
- Grow the compiler alongside the specification and shared tests.

## 3. Work toward self-hosting

- Once the language can express a compiler, implement one in Useless.
- Build it with the bootstrap compiler, then use that build to compile the
  same source again.
- Run the shared tests against successive builds and check that their output
  stabilizes. Document a reproducible build from the original toolchain
  before switching the default compiler.
