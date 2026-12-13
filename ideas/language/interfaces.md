# Interfaces and type witnesses

Status — Idea

Who may supply an implementation for a type?

A [generic](generics.md) container can store an arbitrary value without knowing how to compare it. Searching the container requires a comparison. Compare two ways of providing it.

```text
contains(items, target, equal_by_name)
contains[User](items, target)
```

The first call names its comparison explicitly. The second could select a declared implementation of an equality interface for User. It is shorter but harder to interpret if the same user has several reasonable identities.

## A unique implementation

Allow a declaration only in the package defining the interface or the type. Check for at most one implementation per pair across the resolved dependencies. The package restriction alone cannot prevent both owners supplying conflicting declarations. Report both locations, regardless of import order. A wrapper type could request a different comparison.

## Passing evidence to the compiler

Resolve the constraint once and pass an ordinary record of functions, sometimes called a witness, to the [typed Core](../compiler/typed-core.md). A shared generic body could call its fields indirectly. Specializing for a known record can remove indirect calls but risks duplicating code. Measure the number of generated bodies, compilation time and code size as more packages use the same pair.

Try a library upgrade that introduces a competing implementation. Can an unused dependency change an existing call? Compare rejecting the conflict with retaining explicit comparison arguments everywhere. Check the same question for [operators](custom-operators.md).
