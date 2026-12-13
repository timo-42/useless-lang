# useless-lang

[Useless Language (ul)](adrs/0001-language-name.md) is an experiment in
language design. The [initial specification](spec/index.md) covers the first
executable program. The [first compilation targets](adrs/0006-initial-targets.md)
are WebAssembly and Linux AMD64. Both backends consume validated typed Core.

The [Go bootstrap compiler](src/bootstrap/README.md) builds the
[first program](tests/frontend/examples/first.ul) for both targets. The longer-term goal
is to write the compiler in Useless itself.

Browse the [HTML documentation](https://timo-42.github.io/useless-lang/)
or try the [tested examples](tests/frontend/examples/README.md).

## Repository map

| Path                                                 | Purpose                                            |
| ---------------------------------------------------- | -------------------------------------------------- |
| [ideas/](ideas/index.md)                             | Exploratory notes and competing designs            |
| [rfcs/](rfcs/index.md)                               | Proposals for language changes and their rationale |
| [adrs/](adrs/index.md)                               | Records of engineering decisions                   |
| [spec/](spec/index.md)                               | Accepted language rules                            |
| [src/bootstrap/](src/bootstrap/)                     | First compiler, written in Go                      |
| [src/compiler/](src/compiler/)                       | Future compiler written in Useless                 |
| [src/runtime/](src/runtime/)                         | Runtime support, if needed                         |
| [src/std/](src/std/)                                 | Standard library                                   |
| [tests/](tests/)                                     | Shared tests for compiler implementations          |
| [tests/frontend/examples/](tests/frontend/examples/) | Example programs                                   |
| [docs/](docs/)                                       | Guides for language users and contributors         |
| [docs/core/](docs/core/README.md)                    | Typed Core, JSON S-expressions and lowering        |
| [tools/](tools/)                                     | Development and build utilities                    |

Start with the [roadmap](ROADMAP.md) and [contribution workflow](CONTRIBUTING.md).
