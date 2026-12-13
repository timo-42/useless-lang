# Working on useless-lang

Start with the index for the task. Search by topic, read the matching documents
and follow their cross-references before proposing or implementing a change.

| Question                                   | Where to look                                           |
| ------------------------------------------ | ------------------------------------------------------- |
| What behavior does the language guarantee? | [Specification index](spec/index.md)                    |
| What alternatives have we explored?        | [Ideas index](ideas/index.md)                           |
| Has someone proposed this feature? Why?    | [RFC index](rfcs/index.md)                              |
| Which engineering decisions apply?         | [ADR index](adrs/index.md)                              |
| Where does implementation code belong?     | [Repository map](README.md#repository-map) under `src/` |
| Where does this fit in the bootstrap plan? | [Roadmap](ROADMAP.md)                                   |
| How should this change be verified?        | [Test guide](tests/README.md)                           |

## Testing compiler changes

Follow [ADR 0009](adrs/0009-shared-core-tests.md) and the [test guide](tests/README.md#choose-the-test-suite).
Write implementation-independent fixtures for features and regressions.
For valid programs, test source → Core and Core → binary independently.
Keep inputs, variants and expectations in `tests/`. Reserve compiler-specific
tests for implementation details such as the fixture adapter itself.

Follow [ADR 0010](adrs/0010-tested-examples.md) for all runnable examples.
Put programs in [the frontend examples suite](tests/frontend/examples/) and verify that
the [example tests](tests/README.md#test-every-example) cover every source.

## Using the records

- Ideas are exploratory. Use them for context, never as accepted rules.
- Check status before relying on a record. A merged draft is still a draft.
  Follow superseded decisions to their replacements.
- If the specification is silent, check accepted RFCs. Flag gaps or conflicts
  explicitly instead of inventing language rules.
- Follow the [contribution workflow](CONTRIBUTING.md). Update the relevant
  index in the same change as the document and verify its links.
