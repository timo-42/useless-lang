# Compiler inspection and command design

Status — Idea

How can tools inspect syntax trees, expanded code, typed Core and build graphs?

[ADR 0002](../../adrs/0002-suite-cli.md) establishes the single ul executable. The additional commands, flags, schemas and stability levels here are design sketches.

## General Form

```text
ul [global options] <command> [command options]
```

Global options:

```text
--manifest PATH
--package NAME
--registry NAME_OR_URL
--target TRIPLE
--profile dev|release
-j, --jobs NUMBER
--offline
--locked
--cache auto|off|local-only
--diagnostics human|jsonl
--color auto|always|never
-q, --quiet
-v, --verbose
--help
--version
```

Only options meaningful to a command are accepted. For example, `--target`
does not affect source formatting.

## Input, Output, and Stability

- An input path may name a source file, manifest, project directory, or `-` for
  standard input where supported.
- Primary command output goes to standard output. Diagnostics and progress go
  to standard error and never corrupt structured standard output.
- `-o -` selects standard output; otherwise `-o PATH` selects an output file.
- Consumable inspection commands support `--format text|json|binary` where
  appropriate.
- JSON and binary documents contain a schema identity and version. Consumers
  must reject unsupported semantic versions rather than guess.
- Canonical text, JSON, and binary output is deterministic and independent of
  hash-map order, worker scheduling, and irrelevant workspace paths.
- A file input may use format detection. Standard input requires an explicit
  `--input-format` whenever more than one representation is accepted.
- Human diagnostics use standard error. `--diagnostics jsonl` emits one
  versioned diagnostic object per line on standard error.

Stable exit codes:

```text
0  success
1  invalid program, failed test, or requested check failed
2  invalid command invocation
3  package, registry, filesystem, toolchain, or environment failure
4  internal compiler failure
```

## Library-First Implementation

The CLI is a thin frontend over reusable toolchain libraries. Command handlers
must not contain the only implementation of parsing, formatting, expansion,
Core inspection, compilation, package resolution, or artifact validation.

The frontend is responsible only for:

- parsing command-line arguments and locating configuration;
- constructing explicit library option and capability values;
- selecting files, standard input, and standard output;
- rendering structured results and diagnostics for a terminal;
- translating library outcomes into the documented process exit codes.

The reusable libraries return typed values and structured diagnostics. They do
not call process exit, parse terminal arguments, write progress directly to a
terminal, inspect ambient environment variables, or use global mutable compiler
state. Filesystem, registry, clock, process, and network access is supplied
through explicit capability interfaces. This makes the same operations usable
from the CLI, language servers, tests, build services, and user programs.

Conceptually, the public library surface is divided into small packages:

```text
syntax       parse source; represent, validate, read, and write public Syntax
format       apply the canonical formatter to Syntax and source text
expand       perform bounded transformations with explicit expansion context
core         read, write, validate, query, and compare public typed Core
interface    read, validate, query, and compare compiled module interfaces
compiler     check and compile through a configurable, observable pipeline
package      resolve manifests and lockfiles and fetch package content
artifact     identify, validate, reproduce, and inspect compiled artifacts
registry     access registries through the public client protocol
diagnostic   shared diagnostic, source-map, provenance, and rendering types
```

These names describe responsibilities and are not final registry package names.
The packages must not all depend on the complete compiler. For example, a tool
that reads Core or formats parsed Syntax should not need the native backend,
linker, package resolver, or macro executor.

The CLI commands and public libraries use the same option types, schema
encoders, validators, and semantic operations. JSON is an interchange format,
not the in-process API: library users work with typed values and explicitly
encode JSON only at a process or storage boundary.

After the language can build and publish its own libraries, supported toolchain
libraries should be distributed through the registry so users can build tools
such as:

- custom source renderers and formatters;
- AST and Core query, visualization, and auditing tools;
- Core equivalence and optimization-analysis tools;
- editor, refactoring, and documentation tools;
- package, artifact, and dependency inspectors.

The standard `format` command remains the sole canonical formatter even when
users publish alternative formatters. A custom formatter must not change what
the compiler accepts or redefine the canonical registry source identity.

Published toolchain libraries are versioned public APIs. They operate on the
same versioned public Syntax, Core, interface, artifact, and diagnostic schemas
documented by the CLI. They must accept explicit resource limits when decoding
or validating untrusted data.

Compiler-private types and passes are not exposed merely because the CLI uses
them. Operations below `internal` may use unpublished implementation libraries
or explicitly internal modules with no compatibility promise. A public package
may never require consumers to import an `internal` API to perform a documented
stable operation.

## Compilation and Execution

### Compile

```text
ul compiler [PATH]
    [-o PATH]
    [--backend native|wasm]
    [--host native|browser|node|bun]
    [--emit executable|object|assembly|wasm|javascript|typescript]
    [--no-link]
    [--feature NAME]...
    [--all-features]
    [--no-default-features]
    [--source-only]
    [--timings]
    [--explain-rebuild]
```

`compile` compiles a source file or project. A project manifest determines
whether the default result is an executable or library. `--source-only`
disables optional precompiled registry artifacts so the canonical source build
path can be tested.

`--backend`, `--target`, and `--host` form one validated target tuple. Native
builds emit machine code and use the native host profile. Wasm builds emit a
module and the required versioned JavaScript helpers; TypeScript declarations
are generated from the same validated ABI description when requested. Browser
output is not directly runnable from a terminal without an explicit browser
harness. Node and Bun may provide CLI host runners.

`--timings` reports phase time and peak resource information.
`--explain-rebuild` reports why each compiled node was invalidated or why a
cached artifact could not be used.

### Check

```text
ul check [PATH]
    [--through parse|expand|resolve|type|core]
    [--all-targets]
    [--backend native|wasm]
    [--host native|browser|node|bun]
    [--include-tests]
    [--keep-going]
    [--deny-warnings]
    [--source-only]
    [--timings]
```

The default checks through validated initial Core without native code
generation. `--through` stops after the named stage.

### Run

```text
ul run [PATH]
    [--binary NAME]
    [compile options]
    [-- PROGRAM_ARGUMENTS...]
```

Arguments following `--` are passed unchanged to the program.

### Test

```text
ul test [PATH] [FILTER]
    [--list]
    [--exact]
    [--no-run]
    [--threads NUMBER]
    [--report human|jsonl]
    [-- TEST_ARGUMENTS...]
```

`--no-run` compiles tests without executing them. `--exact` treats `FILTER` as
a complete test identity rather than a substring or pattern.

## Formatting

```text
ul format [PATH...]
    [--write | --check | --stdout]
    [--stdin-name PATH]
```

The language has one canonical format and no configurable formatting style.
The default is `--write` for file inputs and `--stdout` for standard input.
`--check` changes no files and exits with status 1 when formatting is required.
`--stdin-name` supplies module and diagnostic context for standard input.

## Public Source AST

```text
ul ast print INPUT
    [--input-format source|json|binary]
    [--format text|json|binary]
    [--locations none|offset|line-column]
    [--trivia include|exclude]
    [-o PATH]

ul ast check INPUT
    [--input-format source|json|binary]
    [--canonical]
```

The public AST is the small, documented `Syntax` representation used by tools
and transformations. It is not the compiler's private parser data structure.

`ast check` validates parsing, schema structure, limits, and canonical form when
requested. It does not perform name resolution or type checking; use the
top-level `check` command for semantic validation.

The following pipeline must work:

```text
ul ast print program.lang --format json |
    ul ast check - --input-format json
```

### Editing a syntax tree

Try renaming a local binding in a file with CRLF line endings and a multibyte
comment. Round-trip through JSON and compare all untouched bytes. Carry the
source version alongside byte spans so tools can reject stale edits. A
structurally valid tree may still rename the wrong binding. Compare the
resolved identities before and after the edit.

Compare a public, versioned schema with a smaller API that returns only
the ranges affected by a rename. The former supports independent editors
and more kinds of transformations. The latter exposes fewer parser choices
and can avoid serializing the entire file.

## Macro Expansion

```text
ul expand print INPUT
    [--mode one|full]
    [--at FILE:LINE:COLUMN]
    [--format source|json]
    [--provenance none|summary|full]
    [-o PATH]
```

`--mode one` expands one invocation selected by `--at`. `--mode full` produces
the canonical fully expanded surface module. Expansion output retains enough
provenance to connect generated syntax to invocations and definitions.

## Typed Core

```text
ul core print INPUT
    [--input-format source|text|json|binary]
    [--stage elaborated|optimized]
    [--format text|json|binary]
    [--module NAME]
    [--symbol NAME]
    [--provenance none|summary|full]
    [-o PATH]

ul core check INPUT
    [--input-format source|text|json|binary]
    [--stage elaborated|optimized]

ul core diff LEFT RIGHT
    [--format text|json]
    [--ignore-locations]
    [--ignore-provenance]
```

`core print` emits resolved global identities, explicit types, fixed ordering,
and canonical formatting. The `elaborated` and `optimized` boundaries are
public contracts; individual optimization passes are compiler internals.

`core print --format json` is the supported Core AST dump. A separate
`core dump ast` command would duplicate this operation. Core text, JSON, and
binary representations are versioned public formats; compiler memory layouts
remain private.

`core check` validates scope, types, constructors, primitives, ownership, and
trusted-operation provenance independently of surface checking.

The following pipeline must work:

```text
ul core print program.lang --format json |
    ul core check - --input-format json
```

## Internal Compiler Commands

Everything without a compatibility guarantee lives below the `internal`
command. This keeps implementation details out of the stable top-level
namespace and makes accidental dependencies on them conspicuous.

`internal` commands may change or disappear with any compiler release. Their
structured output records the exact compiler build but has no cross-version
schema compatibility promise. It remains deterministic within one compiler
build so compiler tests can use snapshots.

Use `internal`, rather than `unstable`, for compiler-private facilities.
`unstable` is for experimental public features that may later graduate into a
supported interface; the Core experiment is one possible profile.

### Pass-by-Pass Core

```text
ul internal core print INPUT
    --after-pass NAME
    [--format text|json]
    [--module NAME]
    [--symbol NAME]
    [-o PATH]

ul internal core check INPUT
    [--after-pass NAME | --after-each-pass]

ul internal core passes
    [--format text|json]
```

The stable `core` command exposes only elaborated and optimized Core. These
internal variants expose the compiler's current transformation pipeline.

### Lower Compiler IR

```text
ul internal ir print INPUT
    --stage lower|machine|assembly
    [--after-pass NAME]
    [--target TRIPLE]
    [--format text|json]
    [-o PATH]

ul internal ir check INPUT
    --stage lower|machine
    [--target TRIPLE]
```

Lower and machine IR are compiler-version-specific debugging representations,
not stable language interchange formats. Machine and assembly output is target
dependent. Additional private dumps must be added below `internal` rather than
weakening the AST or Core contracts.

## Compiled Module Interfaces

```text
ul interface print INPUT
    [--module NAME]
    [--format text|json|binary]
    [-o PATH]

ul interface check INPUT

ul interface diff OLD NEW
    [--compatibility source|abi]
    [--format text|json]
```

`interface diff` reports semantic public-interface changes separately from ABI
changes. Private implementation changes do not appear as interface changes.

## Dependency and Build Graphs

```text
ul graph print [PATH]
    [--kind package|module|compile|syntax|build-task]
    [--format text|json|dot]
    [-o PATH]

ul graph why FROM TO
    [--format text|json]
```

`graph why` reports the dependency path and dependency kind connecting two
nodes. Graph identities are stable enough for AI tooling to correlate with
compiler diagnostics and rebuild explanations.

## Package Client

### Project and Dependency Management

```text
ul package init [DIRECTORY]
    --name NAME
    [--kind executable|library]

ul package add NAME[@VERSION]
    [--dev | --build]
    [--feature NAME]...
    [--path PATH | --git URL --revision REVISION]

ul package remove NAME
    [--dev | --build]

ul package resolve
    [--update NAME]
    [--dry-run]

ul package fetch
    [--source-only]

ul package verify
    [--source-only]
    [--rebuild-artifacts]
    [--audit-claims]
    [--audit-attestations]
    [--downloads]

ul package info [NAME]
    [--presentation publisher|ai|all]
    [--audits]
    [--downloads]
    [--format text|json]
```

Dependency resolution writes a deterministic lockfile. `--locked` forbids
changes to it, while `--offline` forbids network access.

`package info` keeps publisher-authored and AI-generated descriptions separate
and can show audit provenance and verified download locations. `package verify`
validates self-claims, locally available attestations, and download records
under explicit trust policy. A publisher claim is never treated as registry
verification, and a download URL is never accepted without its expected hash
and size.

### Publishing

```text
ul package publish
    [--registry NAME_OR_URL]
    [--artifact source|interface|core|native]...
    [--dry-run]
```

Source and a complete manifest remain canonical. Interfaces, typed Core, and
native objects are optional accelerators. Publishing credentials must not be
accepted as literal command-line arguments that may leak through process lists
or shell history.

## Artifact Inspection

```text
ul artifact print PATH_OR_ID
    [--format text|json]
    [--include-provenance]

ul artifact check PATH_OR_ID
    [--verify hash|signature|schema|content|all]

ul artifact reproduce PACKAGE
    --kind interface|core|native
    [--compare PATH_OR_ID]
```

`artifact reproduce` rebuilds an accelerator from canonical inputs and can
compare its content identity with a published artifact.

## Audit Profiles

```text
ul audit [PATH]
    --profile NAME[@VERSION]
    [--profile NAME[@VERSION]]...
    [--target TRIPLE]
    [--scope package|application]
    [--format human|json|sarif]
    [--evidence none|summary|full]
    [--evidence-source package|registry|local|all]
    [--deny conditional|unknown|not-applicable]...
    [-o PATH]

ul audit profile list
    [--format human|json]

ul audit profile show NAME[@VERSION]
    [--resolved]
    [--format human|json]
```

An audit profile is a versioned ordered list of requirement identities,
parameters, and accepted result states. Requirements report `pass`, `fail`,
`conditional`, `unknown`, or `not-applicable`; an unproven state never silently
becomes a pass. Package scope may retain machine-checkable obligations on its
callers. Application scope resolves the locked graph, generic arguments,
providers, runtime helpers, target backend, and foreign boundaries before
attempting to discharge those obligations.

Profiles are resolved from declared and locked inputs without ambient network
access. Multiple `--profile` options compose their requirements and apply the
strictest compatible result policy. Conflicting requirement parameters are a
profile-resolution error rather than an order-dependent choice.

The official Power-of-Ten profile, if admitted, is an evidence-producing Useless
interpretation of the original C rules. Its result is not presented as NASA/JPL
certification. Project profiles may extend it with requirements such as a
static memory profile, bounded collection capacity, or an FFI allowlist. The
exploratory design is recorded in
[Audit Commands and Requirement Profiles](auditing.md).

## Cache and Build Output Management

```text
ul cache status
    [--format text|json]

ul cache gc
    [--max-size SIZE]
    [--max-age DURATION]
    [--dry-run]

ul cache clear
    [--kind ast|interface|core|native|all]
    [--yes]

ul clean [PATH]
    [--target TRIPLE]
    [--profile dev|release]
```

`clean` removes project build outputs. Cache deletion remains explicit under
`cache`. Deleting any cache may affect performance but not correctness or
available language behavior.

## Tool Integration

```text
ul lsp --stdio

ul target list
    [--format text|json]

ul target print TRIPLE
    [--format text|json]

ul doctor
    [--format text|json]

ul version
    [--verbose]
    [--format text|json]

ul help [COMMAND...]
```

`doctor` inspects the compiler, target tools, registry configuration, cache,
and environment without changing them. `lsp --stdio` runs the language server
over the standard Language Server Protocol transport.

## Future Registry Server: V2 or Later

V1 includes the registry client but does not need to host a registry. The
top-level `registry` name is reserved for a later self-hosted registry and
verified local-cache server implemented by the same binary.

### Initialize Storage

```text
ul registry init DIRECTORY
    --name NAME
    [--public-url URL]
```

This creates registry storage metadata without starting a service.

### Run a Verified Local Cache

```text
ul registry serve DIRECTORY
    --mode cache
    --upstream URL
    [--listen ADDRESS]
    [--max-size SIZE]
    [--offline]
    [--read-only]
    [--config PATH]
```

Cache mode is a read-through proxy for an upstream registry. It validates
package hashes, signatures, schemas, and artifact compatibility before storing
or serving content. It can serve already verified content while offline. A
missing item is an ordinary cache miss, and an unavailable binary accelerator
falls back to a compatible lower-level artifact or canonical source.

The default listen address is loopback. Non-loopback service requires explicit
security configuration.

### Run an Authoritative Registry

```text
ul registry serve DIRECTORY
    --mode origin
    [--listen ADDRESS]
    [--public-url URL]
    [--read-only]
    [--config PATH]
```

Origin mode stores and serves independently published packages. Publishing
requires configured authentication; public downloads may be anonymous.
Authentication, TLS, publisher identity, signing, and transparency protocols
remain v2 design decisions and must not be accidentally fixed by the v1 client.

### Registry Administration

```text
ul registry status DIRECTORY
    [--format text|json]

ul registry verify DIRECTORY
    [--package NAME[@VERSION]]
    [--format text|json]

ul registry sync DIRECTORY
    --upstream URL
    [--package NAME[@VERSION]]...
    [--artifact source|interface|core|native]...
    [--dry-run]

ul registry gc DIRECTORY
    [--max-size SIZE]
    [--max-age DURATION]
    [--dry-run]
```

The v1 package client accepts registry aliases or URLs so it can use these
future services without compiler changes.

## Conformance Requirements

The eventual supported CLI conformance suite must verify:

- AST JSON round-trips through `ast print` and `ast check`;
- Core JSON round-trips through `core print` and `core check`;
- AST, expansion, Core, interface, graph, and diagnostic output is
  deterministic across worker counts and workspace paths;
- structured primary output is never mixed with human diagnostics;
- exit codes retain their documented meanings;
- malformed and incompatible structured inputs fail within resource limits;
- public schemas do not expose private compiler representations;
- compiler-private passes and lower IR are reachable only through `internal`;
- no command below `internal` is presented as a cross-version contract;
- CLI commands and direct library calls produce semantically identical results
  and structured diagnostics for the same explicit inputs;
- public toolchain libraries perform no undeclared ambient I/O and never exit
  the hosting process;
- the syntax, formatting, and Core libraries can be used without linking the
  native backend or package manager;
- source-only compilation succeeds without registry accelerators or populated
  caches;
- cache and registry failures cannot change program meaning;
- future registry cache mode rejects corrupt artifacts and safely falls back to
  canonical source.

## Deferred Decisions

- The language and executable name.
- Exact JSON and binary schemas.
- Package manifest, lockfile, and configuration-file syntax.
- Authentication, signing, and transparency mechanisms.
- Whether any lower IR becomes a supported public interchange format.
- Shell-completion and documentation-generation commands.
- The implementation schedule for v2 registry hosting.
