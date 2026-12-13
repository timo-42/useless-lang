# Specification index

Find accepted language rules by topic. See the [specification guide](README.md)
for the scope of each section.

| Section                                                                           | Topics                                   | Accepted RFCs                                     | Conformance tests                                                                     |
| --------------------------------------------------------------------------------- | ---------------------------------------- | ------------------------------------------------- | ------------------------------------------------------------------------------------- |
| [Entry point](initial.md#entry-point)                                             | main, Exit, process status               | [RFC 0002](../rfcs/0002-first-program.md)         | [Cases](../tests/conformance/initial.md#entry-point) · [Fixtures](../tests/frontend/) |
| [Source and formatting](initial.md#source-and-formatting)                         | UTF-8, grammar, comments, formatter      | [RFC 0003](../rfcs/0003-source-and-formatting.md) | [Cases](../tests/conformance/initial.md#source-and-formatting)                        |
| [Functions and bindings](initial.md#functions-and-bindings)                       | Arguments, evaluation order, let, return | [RFC 0004](../rfcs/0004-functions.md)             | [Cases](../tests/conformance/initial.md#functions-and-bindings)                       |
| [Closed types and matching](initial.md#closed-types-and-matching)                 | Constructors, records, exhaustive match  | [RFC 0005](../rfcs/0005-closed-types.md)          | [Cases](../tests/conformance/initial.md#closed-types-and-matching)                    |
| [Modules and imports](initial.md#modules-and-imports)                             | File paths, visibility, import cycles    | [RFC 0006](../rfcs/0006-modules.md)               | [Cases](../tests/conformance/initial.md#modules-and-imports)                          |
| [Booleans](initial.md#booleans)                                                   | Bool, standard module, Boolean functions | [RFC 0007](../rfcs/0007-bool.md)                  | [Cases](../tests/conformance/initial.md#booleans)                                     |
| [Boolean literals and conditionals](initial.md#boolean-literals-and-conditionals) | true, false, if, else, branch scope      | [RFC 0008](../rfcs/0008-conditionals.md)          | [Cases](../tests/conformance/initial.md#boolean-literals-and-conditionals)            |
