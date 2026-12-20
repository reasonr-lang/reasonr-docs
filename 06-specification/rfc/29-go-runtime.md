## 29. Go runtime

### 29.1. Requirements

- The language and engine runtime (the backend) is written in Go.
- Interpreted, but high-performance.
- **Garbage-free on the hot path:** 0 allocations per typical command in steady state. The metric is `testing.AllocsPerRun` in CI benchmarks.
- Later — compilation to Go code and a plugin.

### 29.2. Interpreter architecture

| Decision | How it helps |
|---|---|
| **Register bytecode** with typed instructions (`ADD_I64`, `ADD_DEC`, `CMP_ENUM`) | Strong typing removes runtime checks and dispatch on type |
| **Fixed-size frames**; the number of a command's slots is known at compile time | Frames come from a pool, the stack does not grow |
| **`Value` without `interface{}`** (see [§30.1](30-engine-abstraction.md#301-values)) | No boxing or allocation on assignment |
| **An arena per unit of work.** Strings, collections and records live in a bump allocator and are reset as a whole | The garbage collector sees no intermediate objects |
| **`Dec128`** — fixed-point decimal on two `uint64`s | No `math/big` |
| **Flat record layout.** The compiler computes field offsets, codecs are generated | Loading and storing without reflection |
| **Immutable collections:** small ones are copied in the arena, large ones are stored as a HAMT in the arena | `with`/`without` without a full copy |
| **A program per extension** — the base bytecode is shared, extensions are linked on top | Customization without copies of the base model |

The main loop is a `switch` on the opcode in one function, which gives predictable Go performance without a JIT.

### 29.3. Compiling to Go (future)

The same IR is translated to Go code. It can be built as `-buildmode=plugin` (Linux and macOS, one Go version, no unloading) or linked into the engine binary. The interpreter stays the reference: tests run in both modes, and the UoWs must match. Measured before it is built (compiler plan 0055, 2026-12-20): the interpreter's own time is about 2 % of a command's CPU on PostgreSQL and 6 % in an engine kind whose state is in memory, and about half of it is the dispatch a compiled program would remove — so it is not built until a model shows otherwise.
