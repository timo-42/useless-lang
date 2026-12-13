# Compile-time selection in generic transforms

Status — Idea

Could a generic collection choose its storage and operations from its
element type while keeping a single public API?

[Expression transforms](../../spec/initial.md#expression-transforms)
substitute checked expressions. [RFC 0009](../../rfcs/0009-transforms.md)
does not give them access to types as values. This experiment assumes
[generics](generics.md) and adds a separate `comptime` operation. All
syntax below is provisional.

## Select an implementation

A `function` receives evaluated values. A `transform` controls where
argument expressions appear. A `comptime match` could choose which
expression to emit once its type argument is known.

```text
public transform contains[T: Equal](items: List[T], value: T) -> Bool {
    return comptime match T {
        case Bool {
            contains_bool(items, value)
        }
        case Int {
            contains_int(items, value)
        }
        default {
            contains_generic[T](items, value)
        }
    }
}
```

For `transform contains[Bool](read_flags(), wanted)`, the compiler would
emit `contains_bool(read_flags(), wanted)`. The type determines the choice.
The generated program still reads the flags when it executes. Only the
selected call reaches the concrete Core body.

Try checking every branch once at definition time. Inside `case Bool`,
the checker can assume `T` is the standard Boolean type. In the default
branch it can rely on the declared `Equal` constraint. A different type
with the same constructors would take the default path.

## Select storage

Could a transform also return a type for use in a field declaration?

```text
transform Storage[T]() -> Type {
    return comptime match T {
        case Bool {
            BitSet
        }
        default {
            Array[T]
        }
    }
}

type List[T] {
    List(storage: transform Storage[T]())
}
```

Here `List[Bool]` packs bits and `List[Int]` stores an array. A caller
that can construct or destructure `List` directly can observe this choice.
Would the library need opaque storage to change the layout later?

A further experiment could use `comptime if size_of[T]() <= 8` to choose
inline or heap storage. Other candidate queries include `alignment_of[T]()`,
`has_interface[T, Equal]()` and `target()`. Layout and target queries
must describe the compilation target, even during a cross-build. Reject
queries that depend on the layout currently being computed.

## What to compare

The [generics experiment](generics.md) excludes user-defined specialization
from its initial design and keeps compiler specialization optional. Here
the choice can affect observable behavior or layout, so disabling optimizer
specialization must preserve it.

- Compare a restricted type match with first-class compile-time `Type`
  values. Which examples actually need arbitrary computation over types?
- When a separately compiled caller still has an abstract `T`, compare
  deferring selection until instantiation with passing an explicit
  [implementation witness](interfaces.md). Can both keep compilation bounded?
- Compare a shared generic implementation with selected implementations
  for compile time, generated code size and runtime. Track which type,
  interface and target facts invalidate cached results.
- Use [shared fixtures](../../tests/README.md) to compare a concrete
  transform invocation with its handwritten expansion. Include a lookalike
  Boolean type, a runtime-only selector and a cyclic layout query.
