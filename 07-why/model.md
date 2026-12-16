# Why: the model

The decisions behind aggregates, commands, events, queries and the rest of the model.

## Aggregates as the boundary of consistency

**Chosen:** an `aggregate` is a real thing's model and the unit that changes consistently; it reaches others by their commands. A command may change several aggregates of its context in one unit of work (`Driver.Accept` takes the driver and assigns the trip atomically). There is no top-level `entity` (E1419). **Instead of** one aggregate per transaction, which would turn every two-record rule into a saga. **Because** a bounded context's rules often span a few records, and the engine commits them together cheaply. (Plan 0011, §3.4–3.5.)

## Inner entities, not small aggregates

**Chosen:** `entity Trip.Offer` lives in its aggregate's document, reached only by it, with no public methods or indexes. **Because** a thing and its parts form one consistency boundary, and the aggregate's file stays readable. (Plan 0011, §3.5; RFC [§10.7](../06-specification/rfc/10-aggregates-and-entities.md#107-inner-entities).)

## Existence by events, no delete

**Chosen:** an entity exists once an event happened to it; calling a command on a new identifier creates it; there is no deletion of aggregates (a flag, or `forget` for sensitive data). **Instead of** explicit create and delete. **Because** creation is just the first command with its rules, and history is never lost. (RFC [§10.3](../06-specification/rfc/10-aggregates-and-entities.md#103-existence-and-entity-access), §37.1.)

## Commands return nothing

**Chosen:** a command's result is its events, notifications, errors and deferred effects; only queries read. **Instead of** commands that return data. **Because** CQRS by construction: a command decides, a query shows, and each can be reasoned about alone. A create command returns only the engine's new identifier. (RFC §4, principle 2.)

## Only events change state

**Chosen:** fields change only in events, whose bodies are assignments only. **Because** the decision and the change are apart, replay is deterministic, and the history comes free. (RFC §4, principle 3.)

## Expressions in events

**Chosen:** an event may assign pure expressions of its arguments and the current fields (`declinedBy.with(driverId)`). **Instead of** arguments only. **Because** otherwise every event would carry whole collections. (RFC [§12](../06-specification/rfc/12-events.md#12-events), the decision there.)

## Errors are collected, never caught

**Chosen:** an error adds to the call's list and does not stop the command; any error at the end cancels every effect; errors cannot be caught. **Instead of** exceptions. **Because** one call reports every broken rule at once, and "all or nothing" needs no `try`. When an entity must react to another's situation, it is called, not thrown at. (RFC §4, principle 4, [§11.4](../06-specification/rfc/11-commands.md#114-errors).)

## No reads of other entities in a command

**Chosen:** a command reads only its arguments and its own entity; what it needs from others comes as arguments, a copy kept by events or an ACL, or a typed `prepare`. **Instead of** loading anything a command names. **Because** a unit of work that reads nothing it was not given runs in microseconds, never waits, and records exactly what the decision used. (Plan 0026, decisions 1–3; RFC [§15.5](../06-specification/rfc/15-timers.md#155-prepare).)

## prepare's values are journaled

**Chosen:** `prepare` runs before the unit of work; its values go to the command as `_prepared`, so a retry and a replay never call out again; another context is read only through one's own ACL's queries. (Plan 0026, decisions 1–3.)

## Queries return values, not entities

**Chosen:** a query returns a value, a list or a page of values; fields stay private. **Because** the internal state can change without breaking a client, and a query decides what to show. (RFC [§17](../06-specification/rfc/17-queries.md#17-queries), §37.1.)

## Every search through an index, every search bounded

**Chosen:** a search runs on a declared index, ends in `.page` or `.limit ≤ 100`, and has no `||` or `!=`; the database's planner picks the index, and the compiler warns (W1240) when none covers the search. **Instead of** arbitrary queries. **Because** a scan or a million rows never reaches production, whoever wrote the model. Indexes are a schema, the plan is the database's, the model's annotations carry meaning only. (Plan 0026, decisions 4–5; RFC [§34](../06-specification/rfc/34-safety-guarantees-for-vibe-coding.md#34-safety-guarantees-for-vibe-coding).)

## Optional conditions written value?

**Chosen:** an optional condition is a comparison in `.where` whose value is written `value?`: dropped before the search when the value is `none`, with any operator; a value that may be `none` without `?` is an error with no automatic fix; `.filter(field: value)` is gone. **Instead of** "or none" (`x == none || field == x`), which no index serves; of `.filter`, which had equalities only and a syntax of its own; and of dropping every empty condition silently. **Because** one method reads simpler, a range may be optional too, and a condition is dropped only where its author wrote so: a missing value that must be there never widens a search to every record. (Plan 0041.)

## Projections written whole by one entity

**Chosen:** a row is written whole by the entity that has its data, versioned by the unit of work's position; a write applies only over an older version, a delete leaves a versioned mark. **Instead of** partial updates. **Because** rows converge whatever the order of writes, so a projection may be asynchronous. No bulk updates. (Plan 0005 revision, decisions 21–22; RFC [§16](../06-specification/rfc/16-projections.md#16-projections).)

## Timers instead of jobs

**Chosen:** `schedule` runs a command of the entity later; its id is kept in a field; `cancel` deletes it. **Instead of** scheduled jobs. **Because** deferred work is a command with its rules and its unit of work, stored with the call that set it. (RFC [§15](../06-specification/rfc/15-timers.md#15-timers), §37.1.)

## State machines as declarations

**Chosen:** transitions are data, a map literal, with several machines per type; a wrong guard is the business error `wrongState`, a wrong transition `wrongTransition`; `timeout` owns its timer; machines lower to commands, events, timers and reactions, so the engine needs nothing new. (Plan 0031, decisions 1–4.)

## Counters inferred, not declared

**Chosen:** a counter is an ordinary aggregate; commutative events and blind writes are inferred by the compiler; sharding a hot row is configuration. **Instead of** a construct for counting in the unit of work. **Because** the speed of an increment with nothing new to learn. (Plan 0032, decisions 1–3.) A number kept only for a report is a [report over the events](#reports-read-events) instead.

## Reports read events

**Chosen:** a report is an aggregate search over the records' events, their rows kept in an analytics store (PostgreSQL or ClickHouse) after commit; a dashboard read at once is a `rollup`, kept as the events come. **Instead of** counters kept for each report in the unit of work of each fact. **Because** any period and any grouping is one query and the past counts too, with no write per fact; the price is that an event carries what its reports read, decided when it is designed, and a report sees the rows a moment after commit. (Plan 0047, decisions 1–3 and 9.)

## Fan-out, not bulk updates

**Chosen:** a fan-out is a set of units of work after commit, one per row of a query, partitioned and resumable, each with its key. **Because** each record changes by its own rules, a failed row does not stop the rest, and a crash resumes. (Plan 0027, decision 4.)

## Live queries by rerun

**Chosen:** live updates are reruns of queries matched by the types they read, not messages written by commands; the change feed is the engine's own committed effect stream, with no broker; gateways stay stateless and a reconnect gets the current result. **Because** the model needs nothing for live screens. (Plan 0027, decisions 1–3.)

## History from events, zones in the engine, files as values

**Chosen:** history is a built-in search over the event store, not a projection the model writes; time zones use the zone database built into the engine, a zone value being an IANA name; a file is a value commands carry, its content in the engine's files port, a command taking an upload token, never bytes. (Plan 0028, decisions 1–3.)

## Traits, not inheritance

**Chosen:** traits expand at compile time and the runtime never sees them; the standard traits are a module, not language. **Instead of** inheritance or interfaces. **Because** shared shape without a hierarchy of types. (Plan 0030, decisions 3–4.)

## Native modules, not a richer language

**Chosen:** specific capabilities (H3, geometry) come as native modules: ReasonR declarations with Go bodies, pure, linked like adapters; a search by native values is an ordinary `in` over an index, the hash plan being configuration's. `reasonr-h3` wrapped Uber's H3 with cgo, as `reasonrd` is built with cgo anyway. **Because** geometry and math belong in Go, and the model stays small. (Plan 0030, decisions 1, 2 and 5.)

## Access in the model

**Chosen:** access is written once, on the method; the API, the apps and MCP follow it; the interpreter checks it at the start of a call, with the entity loaded, and the engine only authenticates. **Instead of** the engine loading the entity and checking before the call. **Because** access by field needs the state, and one check in one place cannot diverge. (Plan 0002, decision 5.)

## Scopes as filters, configurable roles as data

**Chosen:** a scope is a declaration of an actor and a type that reads by identifier only and returns a filter; defaults join with `&&`, granted scopes with `||` then the defaults by `&&`; bodies run at admission and are cached, the unit of work evaluates only the filter. Configurable roles are data built on standard traits, and permissions are generated from the model and part of the contract. **Because** row-level security the database runs, and an organization's roles without code. (Plan 0029, decisions 1–4.)

## Notifications are not storage

**Chosen:** notifications to the caller come in the answer; to others over a WebSocket by default, long polling as an option, no SSE; never stored. **Because** a notification is a nudge, and a client reads the truth with a query. (Plan 0003, decision 10; RFC [§13](../06-specification/rfc/13-notifications.md#13-notifications).)

## Reentrancy, recursion, limits

**Chosen:** reentrant calls are allowed and see the current state; recursion of one command is a compile error; the engine sets execution limits, and going over one is a fault. **Instead of** limits in the model. **Because** infrastructure is the engine's. (Plan 0002, decision 3; RFC [§24.3](../06-specification/rfc/24-execution-semantics.md#243-execution-rules).)
