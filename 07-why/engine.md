# Why: the engine

The decisions behind the engine's abstraction, its stores, its kinds, its plugins and its repositories.

## A pure interpreter behind a narrow interface

**Chosen:** the interpreter runs a unit of work purely and returns its effects or errors; the engine supplies loads, searches, `now` and new identifiers through a narrow interface. The language runtime (the VM, the bytecode, decimals, the canonical JSON) is the compiler's; the engine implements the environment. **Instead of** an interpreter that knows storage. **Because** one model runs on many engines, and an engine is a comparatively small thing to watch. (RFC [§30](../06-specification/rfc/30-engine-abstraction.md#30-engine-abstraction); plan 0007, decision 1.)

## The model as an object

**Chosen:** the compiler has one public package; the model is an object with methods (`Execute`, `Query`, `Migrate`, `Screen`, `OpenAPI`, `Tools`…); everything that understands the language lives in the compiler; only the engine calls it. **Instead of** the engine walking the syntax tree. **Because** the language changes behind a stable surface. (Plan 0021, decisions 1–4.)

## The arena shared by the interpreter and the engine

**Chosen:** the engine writes the records it loads into the unit of work's arena; results are valid until `Release`. **Instead of** copying records between two memory models. One register file per frame, copy-on-write collections in the arena first, a HAMT only if benchmarks ask. (Plan 0002, decisions 6–8.)

## One transactional store and an outbox

**Chosen:** one main store per deployment holds entities, timers, the outbox, synchronous projections, uniqueness and keys, in one transaction per unit of work; everything else (asynchronous projections, the event store, the bus, requests) gets its data from the outbox after commit. **Instead of** two-phase commit between stores, complex and slow, and unavailable in many databases. (Plan 0003, decision 2.)

## Domain-level ports, then byte-level ones

**Chosen first:** domain-level store ports ("commit a unit of work", "find by spec") over each database's native features, with a conformance suite and memory as the reference, instead of a key-value store with the kernel doing search. **Refined:** store adapters work with bytes and plain Go values; the kernel encodes the state, computes the key columns, encrypts and builds the outbox; the stored layout did not change. **Because** an adapter that knows nothing of the compiler is simple to write and test. (Plan 0003, decision 1; plan 0021, decision 5.)

## Documents with typed keys

**Chosen:** a row per entity with its state as canonical JSON and typed columns only for index keys. **Instead of** a column per field. **Because** a new field, a rename and a widening need no DDL, and the layout maps onto document databases too. (Plan 0003, decision 7.)

## Which projections may be asynchronous

**Chosen:** any, except one with a unique index or one whose rows a command checks; that is a configuration error found before start. **Because** uniqueness of an asynchronous projection cannot be ensured. (Plan 0003, decision 3.)

## Idempotency keys and positions

**Chosen:** a command's answer is kept by its idempotency key, in the same transaction; a command's answer carries its position, and a query with `after` waits for asynchronous projections to reach it. **Instead of** protection in the model only, and of reading whatever is there. **Because** safe retries and reading one's own writes, without distributed transactions; tests stop being flaky. (Plan 0003, decisions 4 and 9.)

## Ephemeral tenants for tests

**Chosen:** a test server opens a test API that makes a tenant per test, with its own model and virtual clock. **Instead of** a database per test, slow, or a shared tenant with cleanup, serial. (Plan 0003, decision 11.)

## Timers as rows with leases

**Chosen:** a timer is a row written with its command's transaction; an instance leases it, and commits the timer's unit of work with the row's deletion; a fault retries with growing pauses, then the timer is dead with a retry command. **Instead of** deleting the timer before running it, which loses it if the process dies. (Plan 0003, decision 12.)

## The effect stream's guarantees

**Chosen:** requests at least once with an idempotency key; events to the bus at least once, ordered within an entity; asynchronous projections idempotent by position. **Instead of** exactly once through bus transactions, which not every bus has. (Plan 0003, decision 13.)

## One binary with roles, leases in the store

**Chosen:** one `reasonrd` with roles `api`, `timers`, `dispatch`, sharing work by leases in the main store. **Instead of** a binary per role. **Because** small projects deploy one thing, and large ones split by flag. (Plan 0003, decision 14.)

## Dependencies and telemetry

**Chosen:** a kernel without external dependencies (its own WebSocket, the Prometheus format, `slog`); adapters with drivers as separate modules; telemetry through minimal ports. **Instead of** one module with every driver, or the OpenTelemetry API in the kernel. (Plan 0003, decisions 6 and 15.)

## Metrics for incidents, not for analytics

A metric counts what the application and the engine do, by the model's names and the outcome, and every one is read by an alert, a runbook or a dashboard; a business value or dimension (an amount, a city) is a report of the analytics store. Two answers to one question would disagree, and a label from the business's values would grow without bound. Logs are at `critical` and `fatal` by default and traces off, because the first occurrence of a problem is counted by its code and named by an alert, and a switch turns detail on for that tenant or method within seconds, kept in the main store so that every process and a restart see it, and expiring by itself so that a forgotten `debug` does not fill the log store. Plan [0048](https://github.com/reasonr-lang/reasonr-compiler/blob/main/docs/plans/0048-observability.md).

## The engine assembled at compile time

**Chosen:** adapters register by `type`, like `database/sql` drivers, and a binary links a set from a manifest (`reasonr-build`, as xcaddy and the OpenTelemetry Collector Builder). **Instead of** Go plugins from the start (fragile) or adapters over RPC (a network hop on every call). (Plan 0003, decision 5; plan 0022, decisions 1, 7.)

## A narrow contract for plugins

**Chosen:** the contract of plugins is a module of its own with no dependencies (`reasonr-engine/port`), versioned apart from the engine; the contract of engine kinds stays in the engine (`kind`); transports get ready requests; adapter tests are byte-level conformance suites; the distribution is a leaf repository nothing requires. **Because** an engine release does not rebuild plugins while the contract holds. (Plan 0022, decisions 2–6; plan 0021, decisions 6–9, 11–12, 14–15.)

## Binary plugins

**Chosen:** Go plugins (`.so`) built for a host binary, loaded by `plugins:`; the loader compares build information and names each difference; official builds with pinned Go and cgo for linux and macOS, and an image; a plugin released per host release and platform. **Instead of** out-of-process plugins or WebAssembly, not done at all. **Because** a closed plugin (the replicated kind) ships without rebuilding `reasonrd`. (Plan 0024, decisions 1–7; plan 0022, decision 8.)

## Engine kinds

**Chosen:** a kind is a module registered like any plugin; the stateless kind is its own repository like any other. **Because** a kind with a command journal and one with database transactions run the same model. (Plan 0021, decisions 7–8.)

## The replicated kind

**Chosen:** the LMAX design: stateless gateways that number commands, a leader's sequencer that sets their time, smart batching without waiting, a business logic processor that is the engine's own kernel over an in-memory store, a working set of entities hydrated on a miss, uniqueness checked over it with the database as a safety net, idempotency keys in a bounded ring, timers in a wheel, optional storage, projections only in databases, queries at the gateway, the shard table in the cluster's metadata, rollouts by a journal message, dragonboat for the journal, the archive in S3 from the start. **Because** linearizable commands with no conflicts, on the same model. (Plan 0019, decisions 1–14.)

## The replicated kind is private

**Chosen:** every framework repository is open source except `reasonr-replicated`; no public repository names it or its design; it links like any plugin and ships as a binary plugin; nothing public requires it. (Plan 0023, decisions 1–5.)

## Repositories, versions, documentation

**Chosen:** a repository per part, each starting with a clean history; the interface outside the engine, a repository per UI technology; a module is one repository and one version; the pilot split by access, as a real team works; documentation and plans in the repository they describe; restructuring in one repository and then copying verbatim; one version for every repository. (Plan 0020, decisions 2.1.1–2.1.10 and 2.2.1–2.2.9.)

## Commands that need the engine are the engine's

**Chosen:** `reasonrd test`, `reasonrd check`, `reasonrd openapi --integrations`; building a program from a model is the compiler's; the platform ships artifacts (an image), not code. (Plan 0007, decisions 2–12; plan 0008, decisions 2–6.)

## Migrations from the model's difference

**Chosen:** the engine keeps each model's schema and applies the difference itself; manual migrations are written in the language, each command call a unit of work. (RFC [§32](../06-specification/rfc/32-schema-and-migrations.md#32-schema-and-migrations), §37.1.)

## Scale

**Chosen:** a synthetic model generator, budgets for ten million lines, measurements by phase on a schedule with profiles, and the work the measurements ask for: parallel phases first, incremental compilation next. (Plan 0015, decisions 1–5.)

## Guarantees that keep a model fast

**Chosen:** the language rules out the scan, the unbounded read and the read of another record in a command; the engine does the rest. **Because** an agent's model is as fast as an expert's when the slow forms do not compile. (RFC [§34](../06-specification/rfc/34-safety-guarantees-for-vibe-coding.md#34-safety-guarantees-for-vibe-coding).)
