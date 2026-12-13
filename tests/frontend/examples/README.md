# Runnable examples

[Build the compiler](../../../src/bootstrap/README.md#build-and-run), then try
the smallest program on WebAssembly.

```sh
"$out/ul" compiler --target wasm tests/frontend/examples/first.ul -o "$out/first.wasm"
node tools/run-wasm.mjs "$out/first.wasm"
echo "$?"
```

All examples currently exit with status 0 and produce no output.

| Example                                          | What to look for                                                       |
| ------------------------------------------------ | ---------------------------------------------------------------------- |
| [First program](first.ul)                        | Return a successful process status.                                    |
| [Modules](modules.case/main.ul)                  | Import a function from a [helper file](modules.case/checks/result.ul). |
| [Booleans](bool.ul)                              | Construct a Boolean and call standard library functions.               |
| [Integers](integers.ul)                          | Check an index and increment an immutable counter.                     |
| [Variables](variables.ul)                        | Bind intermediate results with `let`.                                  |
| [Conditionals](conditional.ul)                   | Select one branch with `if` and `else`.                                |
| [Option](option.ul)                              | Read an optional Boolean setting.                                      |
| [Result](result.ul)                              | Distinguish an error from a successful but missing value.              |
| [Eager and lazy defaults](defaults.ul)           | Compare a generic function with the standard `unwrap_or` transform.    |
| [Recover from an error](recover_result.ul)       | Write a transform with two independent type parameters.                |
| [Transforms](transforms.ul)                      | Combine an explicit transform with `and` and `or`.                     |
| [Functions and transforms](transforms/README.md) | Compare five programs using `ul expand`.                               |

See [example coverage](../../README.md#test-every-example) for how to add a program.
