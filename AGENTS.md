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

## Using the records

- Ideas are exploratory. Use them for context, never as accepted rules.
- Check status before relying on a record. A merged draft is still a draft.
  Follow superseded decisions to their replacements.
- If the specification is silent, check accepted RFCs. Flag gaps or conflicts
  explicitly instead of inventing language rules.
- Follow the [contribution workflow](CONTRIBUTING.md). Update the relevant
  index in the same change as the document and verify its links.
