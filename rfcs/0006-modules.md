# RFC 0006 — File modules and explicit imports

Status — Implemented

## Motivation and examples

A reader should be able to find a helper's definition from the importing
file. This two-file [program](0002-first-program.md) returns status 0
without output. Paths below omit the [source extension](../adrs/0008-entry-artifacts.md).

The module at `checks/result` exports one function.

```text
public function passed() -> Exit {
    return Exit::Success()
}
```

The entry file at `main` selects that function by name.

```text
import checks::result::{passed}

function main() -> Exit {
    return passed()
}
```

## Language rules

Each source file under one source root defines a module. Join its relative
path components with `::` after removing the file extension. Each component
must be a valid [identifier](0003-source-and-formatting.md). Reject duplicate
module paths.

Declarations are private to the file by default. A public type exposes all
its constructors. Public signatures and public constructor fields may refer
only to public types or the built-in `Exit`.

Imports precede declarations and select public names directly from their
defining module. Importing a type lets callers qualify its constructors
through the type name. Imports do not re-export names. Reject collisions
between imports, local declarations and the built-in type at module scope.
Reject cycles and report the module path through the cycle.

With the same helper file, this entry file is invalid.

```text
import checks::result::{failed}

function main() -> Exit {
    return Exit::Success()
}
```

Report the missing export at `failed` even though the body never uses it.

## Bootstrap impact

The first executable can use a single file. Splitting a compiler into a
lexer and parser will require a stable way to identify declarations across
files. Resolve imports after parsing so syntax checks can run on one file.

## Alternatives and open questions

Repeating a module path in a declaration would make it visible inside a
standalone snippet but require a second edit when moving a file. The build
still needs a convention for selecting the source root.

## Implementation

- [x] [Specify modules and imports](../spec/initial.md#modules-and-imports)
- [x] [Add positive and negative conformance cases](../tests/conformance/initial.md#modules-and-imports)
- [x] [Implement and test the bootstrap frontend](../src/bootstrap/README.md#tests)
- [x] [Document and demonstrate imports](../src/bootstrap/README.md#compile-a-program-with-imports)
