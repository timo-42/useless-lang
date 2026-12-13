# ADR 0001 — Name the language Useless Language (ul)

Status — Accepted

Date — 2026-12-12

## Context

In _A Taste of Haskell_, Simon Peyton Jones uses “Useful” and “Useless” as
opposite ends of a scale when discussing how programming languages handle
effects.

The name borrows that joke for a different reason. The creator of this
experiment has no particular expertise in language design. What kind of
language is likely to come out of it? A useless language.

## Options

- **Useless** matches the name already used in the roadmap.
- **Useless Language** spells out the punchline and gives us the initials
  **ul**.

## Decision

Call the language **Useless Language**, abbreviated **ul** in lowercase.
Use **Useless** for short in prose.

## Consequences

Existing references to Useless still work. The repository keeps the name
`useless-lang`. [ADR 0002](0002-suite-cli.md) defines the compiler command.
[ADR 0008](0008-entry-artifacts.md) selects the `.ul` source extension.

## References

- Simon Peyton Jones, [_A Taste of Haskell_, part 1, slide 110](https://simon.peytonjones.org/assets/pdfs/taste-of-haskell-pt1.pdf#page=110)
- [Project roadmap](../ROADMAP.md)
