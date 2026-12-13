# Ideas

These notes preserve competing designs and the reasoning behind them.
Each describes a hypothetical experiment. Requirements, commands, version
numbers and snippets apply only within that experiment. They do not
describe a shipped compiler or commit Useless to a release plan.

Start with the [language goals](../adrs/0003-language-design-goals.md),
[RFCs](../rfcs/index.md) or [accepted rules](../spec/index.md)
when checking the project's position. [Add an idea](../CONTRIBUTING.md#capture-an-idea)
without numbering it. Link a later RFC or ADR back to the research.

## Where the designs differ

- The [first program](../rfcs/0002-first-program.md) returns a process status.
  The [source experiment](language/source-experiment.md) prints a selected data value.
- The [private Core](../adrs/0004-typed-core.md) uses five forms.
  The [larger Core](compiler/typed-core.md) explores public serialization and generics.
- The [grammar](../rfcs/0003-source-and-formatting.md) allows parsing a file in isolation.
  [Imported syntax](language/macros.md) tests the cost of relaxing that property.

## Language

| Idea                                                             | Question                                                                                                |
| ---------------------------------------------------------------- | ------------------------------------------------------------------------------------------------------- |
| [Integers and overflow](language/integers.md)                    | When should arithmetic grow, wrap, trap, saturate or return an error?                                   |
| [Floating point and bounded values](language/floating-point.md)  | How do precision, rounding and range checks interact?                                                   |
| [Constructors and standard data types](language/data-types.md)   | Can records, booleans, tuples and optional values share a representation?                               |
| [Generics and compilation cost](language/generics.md)            | Beyond [generic data types](../rfcs/0010-generic-data-types.md), how should generic bodies be compiled? |
| [Compile-time selection](language/comptime.md)                   | Can generic transforms select implementations and storage layouts?                                      |
| [Functions, patterns and control flow](language/functions.md)    | How do closures, partial calls, recursion and loops fit together?                                       |
| [Recoverable errors and cleanup](language/error-handling.md)     | Which exits should run deferred actions?                                                                |
| [Interfaces and type witnesses](language/interfaces.md)          | Who may supply an implementation for a type?                                                            |
| [Memory management](language/memory-management.md)               | Do call-scoped borrows work for compiler data structures?                                               |
| [Purity and function effects](language/effects.md)               | Which effects should appear in public signatures?                                                       |
| [Caller-controlled asynchronous calls](language/async.md)        | Can callers choose when to suspend or spawn work?                                                       |
| [Tasks, threads and processes](language/concurrency.md)          | How should work, parallel execution and isolation differ?                                               |
| [Macros and syntax expansion](language/macros.md)                | Can expansion stay predictable and preserve source locations?                                           |
| [Custom operators](language/custom-operators.md)                 | Can readers determine grouping without tracing imports?                                                 |
| [Language editions and versioned Core](language/editions.md)     | How can old packages coexist with corrected language rules?                                             |
| [A first-order source experiment](language/source-experiment.md) | How small could a fully annotated source language be?                                                   |

## Compiler

| Idea                                                                       | Question                                                                                   |
| -------------------------------------------------------------------------- | ------------------------------------------------------------------------------------------ |
| [A larger typed Core](compiler/typed-core.md)                              | When should the compiler add primitives or type abstractions?                              |
| [A reference evaluator for Core](compiler/core-experiment.md)              | Can a small canonical format make evaluation independently testable?                       |
| [Reachability-driven compilation](compiler/reachability.md)                | What can a local build skip while CI still checks every declaration?                       |
| [Incremental builds and artifact identity](compiler/incremental-builds.md) | When can module interfaces and cached work be reused?                                      |
| [Native and WebAssembly backends](compiler/backends.md)                    | How could we infer compatibility for the [first targets](../adrs/0006-initial-targets.md)? |
| [A first-order C11 backend](compiler/c-backend.md)                         | What can a portable C bridge test before native code generation?                           |
| [Reproducible source bootstrap](compiler/bootstrap.md)                     | Can a small seed rebuild the compiler to a fixed point?                                    |
| [Compiler benchmarks and regression tests](compiler/benchmarking.md)       | How can we compare cold, incremental and concurrent builds?                                |
| [Shared conformance tests](compiler/conformance.md)                        | How can we isolate the first disagreement between compiler stages?                         |

## Tooling

| Idea                                                              | Question                                                                        |
| ----------------------------------------------------------------- | ------------------------------------------------------------------------------- |
| [Compiler inspection and command design](tooling/inspection.md)   | How can tools inspect syntax trees, expanded code, typed Core and build graphs? |
| [Audit profiles and evidence](tooling/auditing.md)                | How should a report distinguish verified, unknown and inapplicable checks?      |
| [Package metadata and search paths](tooling/packages.md)          | How should the compiler resolve bundled and local packages?                     |
| [Registry metadata and package distribution](tooling/registry.md) | Can registry metadata and release storage evolve independently?                 |
| [Restricted package build tasks](tooling/build-tasks.md)          | Which resources can a dependency build use?                                     |

## Libraries

| Idea                                                                  | Question                                                             |
| --------------------------------------------------------------------- | -------------------------------------------------------------------- |
| [A layered standard library](libraries/standard-library.md)           | Which packages should share the compiler release cycle?              |
| [Collection interfaces and storage choices](libraries/collections.md) | Can one interface support bounded, dynamic and arena storage?        |
| [Testing and fault injection](libraries/testing.md)                   | How could tests reproduce failures without global mocks?             |
| [Tracing, metrics and structured logging](libraries/observability.md) | How should instrumentation propagate across tasks?                   |
| [Foreign functions and host boundaries](libraries/interop.md)         | How can libraries expose native code through typed interfaces?       |
| [Portable descriptor I/O](libraries/posix.md)                         | How can a library handle short writes and platform differences?      |
| [Target selection and CPU capabilities](libraries/cpu.md)             | Which facts are known at compile time and which need runtime checks? |

## Research

| Idea                                                            | Question                                                            |
| --------------------------------------------------------------- | ------------------------------------------------------------------- |
| [A small extensible language for agents](research/synthesis.md) | Which extension mechanisms fit a compact language definition?       |
| [Haskell and GHC Core](research/ghc-core.md)                    | Where does complexity accumulate in a small intermediate language?  |
| [Extensible languages](research/extensibility.md)               | How do existing languages constrain expansion and preserve tooling? |
| [Lisp and Forth](research/lisp-forth.md)                        | What do programmable readers and compile-time words cost?           |
