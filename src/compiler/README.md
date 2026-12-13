# Self-hosted compiler

Reserved for the compiler written in Useless. Development depends on an
accepted language subset and a working [bootstrap compiler](../bootstrap/).
See the [roadmap](../../ROADMAP.md) for the planned build sequence.

The [proposed testing plan](../../adrs/0009-shared-core-tests.md) calls for
a private typed IR with independent validation before code generation.
When implementing the validator, run the [shared Core cases](../../tests/ir/README.md)
through a local test adapter.
