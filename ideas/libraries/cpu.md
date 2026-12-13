# Target selection and CPU capabilities

Status — Idea

Which facts are known at compile time and which need runtime checks?

Consider using an architecture condition on a module.

```text
module cpu::amd64 when compiler::target::arch is arch::amd64;

public fn avx512() -> Bool
```

`avx512()` could return false on unknown hardware. A runtime query would still be needed to enable optional instructions on supported machines. An ARM module could expose a different query.

`compiler::target::arch` controls module availability at compile time. It does
not claim that optional instructions are present at runtime. Code using an
architecture-specific CPU module must itself be architecture-specific or use
a conditional import.

## Selecting a platform library

A compiler could supply the virtual, compile-time-only `compiler::target`
namespace. Its `platform` value has type `(OS, Arch)` and its `arch` value has
type `Arch`. Typed target constants use the lowercase `os` and `arch`
namespaces. The initial constants are `os::linux`, `os::darwin`,
`arch::amd64`, and `arch::arm64`. They may select imports before name and type
resolution using ordinary tuple-pattern structure:

```text
import case compiler::target::platform {
  (os::linux, arch::amd64) => syscall::posix::linux::amd64::{native_write_once};
  (os::darwin, arch::arm64) => syscall::posix::darwin::arm64::{native_write_once};
}
```

Exactly one branch must match. A module may constrain its own availability,
for example `module cpu::amd64 when compiler::target::arch is arch::amd64;`.
Importing an unavailable module is an error. Compiler target values are
build-graph inputs, not runtime values and not a mechanism for detecting
optional CPU instructions on the executing machine.

Compare this with [portable descriptor I/O](posix.md). Include the target in [cache identity](../compiler/incremental-builds.md) so switching platforms cannot reuse the wrong imports.
