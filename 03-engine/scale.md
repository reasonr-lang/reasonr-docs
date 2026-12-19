# Performance and scale

What makes a model fast is mostly decided by the language: every search goes through an index and is bounded, a command reads nothing it was not given, a unit of work touches only the records it names. What remains is the engine's: how many units of work a second it commits, how many instances serve the API, how large a model its tools handle.

## How a deployment scales

| Load | What scales it |
|---|---|
| Reads and the API | more `api` instances of the stateless kind; queries read the database's replicas through indexes |
| Live screens | a shared rerun per query and arguments (`ingress[].live`), a poll beyond `live.max`; row diffs (`?diffs=rows`); `gateway` processes apart from those that run commands |
| Timers and effects | `timers` and `dispatch` instances, sharing the work by leases; `fanout.rate` paces each tenant's fan-outs |
| One bounded context's load | a process for that context (`contexts:`), its reactions moved to the effect stream |
| Writes to hot records | [counters](../02-language/counters.md) without version checks, on PostgreSQL and MongoDB too; `@sharded(n)` counters spread over rows; the replicated kind's single-threaded processor |
| Searches across entities | asynchronous projections in a store of their own |

## Gateways

A process with the `gateway` role (`reasonrd serve --roles gateway`) holds the WebSockets and the live queries and serves the reads, the queries and the screens' data; it forwards the requests that write — commands, uploads, sign-ins — to the `api` role at `gateway.api` (or `REASONR_GATEWAY_API`). So thousands of watchers of a live board are the gateways' load, not the processes that commit. A gateway learns of changes from the notification hub: `notifications.hub: {type: postgres}` on the main store, or `{type: kafka, brokers, topic}` — one topic every instance writes and reads from its end, with no hub of the main store. `reasonr-deploy` runs gateways apart (`engine.roles: {gateway: 2}`), with their own Service in Kubernetes; point the clients' ingress at them.

A live query with `?diffs=rows` sends a page's or a list's rows as patches after its first result: the rows that are new or changed, by their first identifier field, the ids that left, their order when it moved ([the HTTP API](http-api.md#queries)). A thousand watchers of one board share one rerun per change.

## The model's size

The tools are measured on generated models of up to ten million lines (about 2,000 bounded contexts): the compiler's phases run in parallel, and the quadratic spots the measurements found are gone. `reasonrd test` runs tests in parallel (`--parallel`, the number of cores by default, each test on its own engine), and workers spread a large suite over machines ([tests](../02-language/tests.md#drivers)). The engine's own budgets for such a model (loading a built program, memory) are partly met; the compiler's plan 0015 has the numbers.

## Measuring a model

A model measures itself with its [load tests](../02-language/demos-and-load-tests.md#load-tests): `reasonrd perf smoke` on every change, `perf load` before a release, `perf capacity` to find the limit, each with a baseline to compare against. The pilot's platform also measures its live dispatch board: a hundred subscribers while rides are booked five a second.

## Why

- [Guarantees that keep a model fast](../07-why/engine.md#guarantees-that-keep-a-model-fast): an agent cannot write a scan or an unbounded read.
