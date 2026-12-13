# useless-lang

[Useless Language (ul)](adrs/0001-language-name.md) is an experiment in
language design. The project is at the design stage.
No language features, implementation language or compilation target have been
chosen yet.

The goal is to build a bootstrap compiler first and eventually write the
compiler in Useless itself.

## Repository map

| Path                             | Purpose                                            |
| -------------------------------- | -------------------------------------------------- |
| [ideas/](ideas/index.md)         | Exploratory notes and competing designs            |
| [rfcs/](rfcs/index.md)           | Proposals for language changes and their rationale |
| [adrs/](adrs/index.md)           | Records of engineering decisions                   |
| [spec/](spec/index.md)           | Accepted language rules                            |
| [src/bootstrap/](src/bootstrap/) | First compiler, built with an existing toolchain   |
| [src/compiler/](src/compiler/)   | Future compiler written in Useless                 |
| [src/runtime/](src/runtime/)     | Runtime support, if needed                         |
| [src/std/](src/std/)             | Standard library                                   |
| [tests/](tests/)                 | Shared tests for compiler implementations          |
| [examples/](examples/)           | Example programs                                   |
| [docs/](docs/)                   | Guides for language users                          |
| [tools/](tools/)                 | Development and build utilities                    |

Start with the [roadmap](ROADMAP.md) and [contribution workflow](CONTRIBUTING.md).
