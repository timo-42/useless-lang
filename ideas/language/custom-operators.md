# Custom operators

Status — Idea

[RFC 0009](../../rfcs/0009-transforms.md) adopts explicit expression
transforms and two fixed standard infix operators. The broader alternatives
below remain exploratory.

How would a reviewer group this expression after a one-line edit?

```text
left <+> middle <*> right
```

With library-defined precedence, the reader may have to inspect two
declarations. Named calls such as `combine(left, scale(middle, right))`
show the intended grouping and can use existing name resolution.

## Options to compare

- Keep a fixed set of operators and use named calls for library operations.
- Give all custom symbols the same precedence and require parentheses when
  mixing them. This keeps grouping independent of imports.
- Let a declaration select precedence and associativity. A parser could
  retain a flat sequence until resolution, but formatting an isolated file
  would then have less information.

For the last two options, try explicit, non-transitive
[imports](../../rfcs/0006-modules.md). Reject competing definitions of a
symbol. Treat each operator as a binary call evaluated left to right.
Selective evaluation raises the separate question of [macros](macros.md).

Change a dependency's precedence and compare the parsed expressions before
and after. Can the compiler identify every affected call site? Try the
same edit with parentheses and with named functions.
