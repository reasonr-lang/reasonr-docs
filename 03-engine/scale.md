# Performance and scale

What makes a model fast is mostly decided by the language: every search goes through an index and is bounded, a command reads nothing it was not given, a unit of work touches only the records it names. What remains is the engine's: how many units of work a second it commits, how many instances serve the API, how large a model its tools handle.

## How a deployment scales

| Load | What scales it |
|---|---|
| Reads and the API | more `api` instances of the stateless kind; queries read the database's replicas through indexes |
| Live screens | a shared rerun per query and arguments (`ingress[].live`), a poll beyond `live.max`; row diffs (`?diffs=rows`); `gateway` processes apart from those that run commands |
| Timers and effects | `timers` and `dispatch` instances, sharing the work by leases; `fanout.rate` paces each tenant's fan-outs |
| One bounded context's load | a process for that context (`contexts:`), its reactions moved to the effect stream |
| Writes to hot records | [counters](../02-language/counters.md) without version checks, on PostgreSQL and MongoDB too; `@sharded(n)` counters spread over rows; the replicated kind's ordered execution, with no conflicts |
| Searches across entities | asynchronous projections in a store of their own |

## Gateways

A process with the `gateway` role (`reasonrd serve --roles gateway`) holds the WebSockets and the live queries and serves the reads, the queries and the screens' data; it forwards the requests that write — commands, uploads, sign-ins — to the `api` role at `gateway.api` (or `REASONR_GATEWAY_API`). So thousands of watchers of a live board are the gateways' load, not the processes that commit. A gateway learns of changes from the notification hub: `notifications.hub: {type: postgres}` on the main store, or `{type: kafka, brokers, topic}` — one topic every instance writes and reads from its end, with no hub of the main store. `reasonr-deploy` runs gateways apart (`engine.roles: {gateway: 2}`), with their own Service in Kubernetes; point the clients' ingress at them.

A live query with `?diffs=rows` sends a page's or a list's rows as patches after its first result: the rows that are new or changed, by their first identifier field, the ids that left, their order when it moved ([the HTTP API](http-api.md#queries)). A thousand watchers of one board share one rerun per change.

## The model's size

The tools are measured on generated models of up to ten million lines (about 2,000 bounded contexts): the compiler's phases run in parallel — the bodies by chunks, each checked by a fork of the checker, the analyzers each after those it requires — and the quadratic spots the measurements found are gone. `reasonrd test` runs tests in parallel (`--parallel`, the number of cores by default, each test on its own engine), and workers spread a large suite over machines ([tests](../02-language/tests.md#drivers)).

**A built program.** `reasonr build -o model.rrm` builds the model once and in parts: what the file says about the sources, the interface program, the schema and the IR come from the checked sources, each declaration's bodies go once their functions are made, the sources go before the bytecode, and the program is written after the file's header without a copy. The engine starts from the file without compiling (`reasonrd --model model.rrm`), and `reasonr-deploy image` puts it in an environment's image instead of the sources when all its tenants use one model. Without `GOMEMLIMIT`, `reasonr` keeps a soft limit at 60 % of the machine's memory, so that a large model's build collects more often instead of swapping.

| Lines | A repeated check | `build -o` | Its memory |
|---|---|---|---|
| 1 million | 0.51 s | | |
| 3 million | 2.0 s | 7 s | 4.4–5.6 GB at the peak |
| 10 million | about 7 s (a budget of 3 s: the cache by bounded context is to come) | 53 s, a program of 980 MB | 7.0 GB at the peak: a 16 GB machine builds it |

The engine starts from the 10-million-line program in 8 s, with 4.0 GB resident.

The compiler's plans 0015 and 0052 have the measurements.

### How to check

**Ask the agent:** "Build the model's program and start the engine from it."

**In the terminal:**

```sh
/usr/bin/time -l reasonr build -o model.rrm src    # the time and the peak memory (-v on Linux)
reasonrd serve --config engine.yaml --model model.rrm
```

## Measuring a model

A model measures itself with its [load tests](../02-language/demos-and-load-tests.md#load-tests): `reasonrd perf smoke` on every change, `perf load` before a release, `perf capacity` to find the limit, each with a baseline to compare against. The pilot's platform also measures its live dispatch board: a hundred subscribers while rides are booked five a second.

## Why

- [Guarantees that keep a model fast](../07-why/engine.md#guarantees-that-keep-a-model-fast): an agent cannot write a scan or an unbounded read.
