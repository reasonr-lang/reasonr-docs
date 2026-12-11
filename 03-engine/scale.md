# Performance and scale

What makes a model fast is mostly decided by the language: every search goes through an index and is bounded, a command reads nothing it was not given, a unit of work touches only the records it names. What remains is the engine's: how many units of work a second it commits, how many instances serve the API, how large a model its tools handle.

## How a deployment scales

| Load | What scales it |
|---|---|
| Reads and the API | more `api` instances of the stateless kind; queries read the database's replicas through indexes |
| Live screens | a shared rerun per query and arguments (`ingress[].live`), a poll beyond `live.max` |
| Timers and effects | `timers` and `dispatch` instances, sharing the work by leases |
| One bounded context's load | a process for that context (`contexts:`), its reactions moved to the effect stream |
| Writes to hot records | [counters](../02-language/counters.md) without version checks; the replicated kind's single-threaded processor |
| Searches across entities | asynchronous projections in a store of their own |

## The model's size

The tools are measured on generated models of up to ten million lines (about 2,000 bounded contexts): the compiler's phases run in parallel, and the quadratic spots the measurements found are gone. `reasonrd test` runs tests in parallel (`--parallel`, the number of cores by default, each test on its own engine), and workers spread a large suite over machines ([tests](../02-language/tests.md#drivers)). The engine's own budgets for such a model (loading a built program, memory) are partly met; the compiler's plan 0015 has the numbers.

## Measuring a model

A model measures itself with its [load tests](../02-language/demos-and-load-tests.md#load-tests): `reasonrd perf smoke` on every change, `perf load` before a release, `perf capacity` to find the limit, each with a baseline to compare against. The pilot's platform also measures its live dispatch board: a hundred subscribers while rides are booked five a second.

## Why

- [Guarantees that keep a model fast](../07-why/engine.md#guarantees-that-keep-a-model-fast): an agent cannot write a scan or an unbounded read.
