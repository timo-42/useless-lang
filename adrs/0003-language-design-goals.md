# ADR 0003 — Design Useless for AI agents and human readers

Status — Accepted

Date — 2026-12-12

## Context

AI agents are the primary authors of Useless programs. They repeatedly
read existing code, make changes and check the result. In this workflow,
waiting for CI and tests is already a bottleneck. People reviewing a change
need to understand what the resulting program does.

We cannot assume that a model has seen Useless in its training data.
Providing the full language definition at the start of a task gives the
model the rules it needs to read and change code.

## Options

- Optimize for writing code by hand. Abbreviations and compact expressions
  save keystrokes, but readers may have to mentally expand them.
- Optimize for fast feedback, easy edits by agents and clear code for human
  readers. This can take more words to express the same operation.

## Decision

Design Useless around three goals.

1. **Make syntax checks and compilation fast.** Minimize the time from an
   edit to syntax feedback and the time spent compiling before tests can run.
2. **Make code easy for AI agents to read and modify.** Favor consistent
   forms that help an agent identify what needs to change and make a
   focused edit.
3. **Make code easy for humans to understand.** Favor explicit wording over
   abbreviations and terse syntax. For example, prefer a conditional that
   names its branches over C’s `condition ? a : b` shorthand.

Ease of writing code by hand is a non-goal. Saving keystrokes alone does
not justify adding a shorthand form.

**Stretch goal.** Keep the complete language definition, including syntax
and observable behavior, compact enough to fit at the beginning of a
model’s context window, leaving ample room for the task, source code and
tool output.

## Consequences

When evaluating a feature, consider how an agent would change an existing
example and how a person would read the resulting diff. A longer spelling
is worthwhile when it makes the meaning clearer.

When comparing designs, consider how many rules and exceptions each adds
to the [language specification](../spec/README.md).

Measure syntax-check time and compilation time separately for both the
bootstrap and self-hosted compilers. This decision sets no numerical
targets. Specific syntax choices remain open for language RFCs.

## References

- [Roadmap — Define the language](../ROADMAP.md#1-define-the-language)
- [RFC guide](../rfcs/README.md)
