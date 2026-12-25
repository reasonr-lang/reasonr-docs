# Stores

A **store** keeps what the engine must not lose. `stores:` names them, each with a `type` (an adapter) and its settings; the other keys say which store keeps what. RFC [§31](../06-specification/rfc/31-the-default-engine-implementation.md#31-the-default-engine-implementation), [§31.2](../06-specification/rfc/31-the-default-engine-implementation.md#312-the-main-database-generated).

| What | Key | Default |
|---|---|---|
| Entities, synchronous projections, timers, the outbox, requests waiting to be sent, uniqueness, idempotent answers, sensitive data keys | `state` | `main` |
| Asynchronous projections | `projections` | `default: main` |
| The event store | `events` | none: events are not kept |
| The feature flags | `features` | `state` |
| The forget journal | `crypto.forget_log` | none |
| Uploaded files | `files` (a directory) | memory |

## The adapters

| `type` | For | Settings |
|---|---|---|
| `memory` | tests, local work | none |
| `postgres` | production: every role above | `dsn` or `dsn_env`, `tenancy` (`column`, the default, or `rls`), `max_conns`, `plans` |
| `mongodb` | production: every role above | `uri` or `uri_env` (a replica set), `database`, `plans` (accepted, not applied yet) |
| `clickhouse` | production: the analytics only (`reasonr-clickhouse`) | `addr` or `addr_env` (the native protocol's addresses), `user`, `password` or `password_env`; on a cluster `cluster`; `compression`: `lz4` (the default) or `zstd(1)`…`zstd(9)` — a codec by the column's kind |

The engine lays the model out and the adapter stores what it is given; a platform may add its own adapter ([plugins](plugins.md)).

## How a model is stored

On PostgreSQL an entity type is a table, a row per entity:

```sql
create table e_order (
  tenant       text   not null,
  id           uuid   not null,          -- the id's type follows its strategy
  version      bigint not null,
  state        jsonb  not null,          -- every field, the extensions' too, in canonical JSON
  k_customer   uuid,                     -- the keys of the indexes, written at commit
  k_placed_at  numeric,
  primary key (tenant, id)
);
create index i_e_order__by_customer on e_order (tenant, k_customer, k_placed_at desc nulls last, id);
```

- **The state is a document** in canonical JSON; only index keys are typed columns. So a new field, a rename with `@was`, `int` widened to `bigint` and an extension's fields need no change of the table.
- **Sensitive fields** are `null` in `state`; their ciphertexts are in `sealed`, the row's subjects in `subjects`, and an index on a sensitive field is a column of blind keys.
- **Projections** are tables like entities', without a version. **Timers**, **the outbox**, **idempotent answers**, **the keys** and **the schema's versions** are system tables (`rt_…`).
- An entity that does not exist is not stored.

On MongoDB the same layout is a collection per type, with the same keys and indexes.

**One transaction per unit of work** writes the entities with their version checks, the synchronous projections, the timers (and deletes the fired one), the forget (keys destroyed, the subject's rows erased), the outbox and the idempotent answer. A unique index's violation becomes the model's error.

## Tenancy

Every row has its `tenant`. With `tenancy: column` every query filters by it; with `tenancy: rls` PostgreSQL's row-level security shows a connection only the rows of the tenant it set (the application's role must not be a superuser). A tenant's data never mixes with another's whatever the model does.

## A tenant's own main store

A large client's tenant may keep its tables, timers, outbox, keys and sequences in a cluster of its own (compiler plan 0047). `main_stores` names the main stores beside `state:`, and `tenants.<t>.main` the one a tenant is in; every other tenant stays in `state:`. A call goes to its tenant's store, the timers are leased from each store, and each store's effect stream runs by its own positions and cursors: its asynchronous projections, its events, its bus and its analytics. The events stay in each main store (`events:` is `state:`'s store or none), and the stores of the effect stream read a tenant's keys from its main store.

```yaml
stores:
  main:      { type: postgres, dsn_env: REASONR_DSN }
  acme-main: { type: postgres, dsn_env: ACME_DSN }
state: main
main_stores: [acme-main]
events: main
tenants:
  default: {}
  acme: { main: acme-main }
```

**Moving a tenant** while it works: name the new store in `main_stores`, roll the engine (its processes run the new store's effect stream), then

```sh
reasonrd tenant move --tenant acme --main acme-main     # copied, caught up, held for its last units, switched
```

1. The tenant's keys — as they are wrapped — then its entities, synchronous projections, responses by idempotency key and history are copied while it works; its history lands in the new store's archive, as an import's does, without its sensitive values.
2. The units committed meanwhile are caught up — the entities they changed copied again, the projections made equal — round after round until few are left.
3. The store it leaves **holds** it: its commits running end, the next ones wait, then are unavailable for now — the API repeats a command with its idempotency key for 3 s, the apps repeat after that. The last units' entities, the projections that differ, the timers and counters are copied, and the store's effect stream delivers its last units.
4. The new store numbers the tenant's units above the last one — its projections, analytics and `after` keep growing — and the store it left refuses it from then on, naming the new store: every process sends its calls there at once.

On the pilot on PostgreSQL under 700 commands a second the tenant was held 0.55 s: of 52 612 commands none failed and none was repeated past the API's own repeats. Then write `tenants.acme.main: acme-main` in `engine.yaml`, roll the engine, and drop the tenant's rows from the store it left — not its fence, nor its analytics, which may be in that database: `reasonrd tenant move --tenant acme --drop-old main`. A copy that stopped leaves the tenant where it was; the next move drops what it copied and starts again. The stateless engine runs tenants' own main stores; PostgreSQL's and memory's move them.

## A bounded context's own main store

A bounded context may keep its records, timers, outbox, sequences and responses by key in a database of its own (compiler plan 0050): `contexts.<C>.main` names its store, and the other contexts stay in `state:`. A call goes to the store of its type's context; each store has its own effect stream, timers and keys, and a position names its store, so a client's `after` waits on the right stream. A unit of work changes the contexts of one store: an ACL reaction of a context in another store runs from the effect stream, in a unit of work of its own in its store — at least once delivered, applied once (`reasonr extract` lists the reactions this splits). A context with sensitive data or asynchronous projections keeps the default store for now: its subject keys stay in the tenant's main store.

```yaml
stores:
  main:    { type: postgres, dsn_env: REASONR_DSN }
  billing: { type: postgres, dsn_env: BILLING_DSN }
state: main
events: main
contexts:
  Billing: { main: billing }
```

The contexts may run in processes of their own too: `serve: false` leaves a context to another process; `bus: true` reads that process's events from the bus, when the stores are not shared (a Kafka consumer group of this process's contexts, a reaction run once per target store); `at: https://billing:8443` forwards the API's calls of that context there. The test runner waits after each step for the reactions to cross the stores and processes.

```yaml
contexts:                         # the process of every context but Billing
  Billing: { serve: false, bus: true, at: "https://billing:8443", ca: /etc/reasonr/peers-ca.pem }
ingress:
  - { type: http, listen: ":8443", tls: { cert: /etc/reasonr/tls.crt, key: /etc/reasonr/tls.key } }
```

**What crosses the network is encrypted.** An event's sensitive arguments go over the bus as their ciphertexts with an envelope of their keys, which only a process of the same deployment opens, through the KMS they share ([sensitive data](../02-language/sensitive-data.md)); what the receiving context copies is kept as its model marks it, sealed under its own store's keys where its field is `@sensitive`. The calls forwarded to another process go over HTTPS when its address is `https://`: its ingress has `tls`, its certificate is checked by the system's authorities or `ca`. A peer at plain `http://` on another machine is a warning at start; a service mesh's mTLS is the other way.

#### How to check

**Ask the agent:** "Run two processes with a context each, a sensitive field copied from one to the other by an ACL, and show that the copy arrives and that the bus and the database hold no plaintext."

**In the terminal** (reasonr-dist, with PostgreSQL and Kafka: `make pg-up kafka-up`):

```sh
REASONR_TEST_POSTGRES=postgres://reasonr:reasonr@localhost:55432/reasonr REASONR_TEST_KAFKA=localhost:19092 \
  go test -run TestContextsApartSensitive -v ./e2e/
```

The Calls process answers the phone People registered; its `ev_events` hold no phone in plaintext. A process with another `crypto.kms` key cannot open the values: its ACL consumer stops at that event with `the transport key` in the error, and goes on once the key is the deployment's.

**Moving a context** while it works: name the new store in `context_stores` in every process's `engine.yaml`, roll the engine, then

```sh
reasonrd context move --context Billing --main billing    # copied, caught up, held for its last units, switched
```

1. The context's entities, synchronous projections, responses by key and history are copied, every tenant's, while it works.
2. The units committed meanwhile are caught up round after round, and the effect stream's consumers catch up with them, until few are left.
3. The store it leaves **holds** it: a unit that changes the context's records waits for the running ones, then is unavailable for now (503, the API and the apps repeat it); the last units' entities, its timers and counters are copied, and the store's effect stream delivers their reactions.
4. The store it left refuses the context from then on, naming the new store; every process reads the stores' fences each second and sends the context's units there, its reactions with the contexts it left in units of their own.

On the pilot on PostgreSQL under 800 actions a second `Billing` was held 17 ms: of 32 845 actions none failed, four were answered 503 and repeated. Then write `contexts.Billing.main: billing`, roll the engine, and drop its rows from the store it left — its fence stays: `reasonrd context move --context Billing --drop-old main`. PostgreSQL's and memory's stores move contexts; MongoDB's moves none yet.

## Projections

```yaml
projections:
  default: main          # synchronous: in the commit's transaction
  RideReport: reports    # asynchronous: from the outbox, after commit
```

A projection in the state's store is written in the unit of work's transaction. One in another store is written by the `dispatch` role from the outbox, at least once, in any order: a row's version makes that safe ([projections](../02-language/projections.md#how-the-engine-runs-it)). A query of an asynchronous projection with `after=<position>` waits until the projection has that position. A projection with a unique index, or one whose rows a command checks, must be synchronous; `reasonrd check` says so.

## The outbox

The outbox carries the effects that leave after commit, the effect stream: asynchronous projections, the event store, requests, the bus, the reactions of other processes' contexts. Each consumer keeps its cursor; the stream is delivered at least once, idempotently by position. It is a transport, not a journal: entries older than an hour, behind every consumer's cursor, are deleted once a minute. History is the event store's, and a new projection over existing data is a fill migration.

## Analytics

`analytics:` names the store that keeps a row per event for the [reports](../02-language/reports.md) (compiler plan 0047): a `postgres` store — a schema per tenant (`an_<tenant>`), a table per type — or a `clickhouse` one — a database per tenant, one wide table of every event. A main store in memory keeps them without the key (tests). A model with such searches does not start without one: `reasonrd check` reports C0019 for an engine.yaml that has neither. The effect stream's `analytics` consumer writes them after commit, a batch applied once by its positions; a query that passes `after` sees them. A tenant's tables are made with its first rows of a type. `reasonrd analytics rebuild [--tenant t]` takes the rows and the rollups anew from the event store, `reasonrd analytics check` compares each rollup with its search over the rows, `reasonrd analytics bi --tenant t` gives a tenant's BI tool a read-only user of its own rows. The store keeps no backups of its own: a restore is a rebuild. On 100 million events (12 cores, 16 GB) a year's page by day, class and zone reads in about 1 s with LZ4; `compression: zstd(1)` gives the columns codecs by kind — T64, Gorilla, Delta and ZSTD — which inserts faster but saved no disk on such rows (a unique id is most of a row) and read 6–10 % slower, so LZ4 stays the default. A table made before keeps its columns' codecs.

```yaml
stores:
  main:      { type: postgres, dsn_env: REASONR_DSN }
  analytics: { type: clickhouse, addr_env: REASONR_CLICKHOUSE_ADDR, user: reasonr, password_env: REASONR_CLICKHOUSE_PASSWORD }
analytics: analytics
limits: { analytics_page: 10s, analytics_stream: 10m }
```

**A ClickHouse cluster.** On one server the store checks when it connects that the server keeps a table's last blocks' deduplication tokens: a batch retried after a failure is written once only if `<merge_tree><non_replicated_deduplication_window>` is set in the server's configuration (reasonr-deploy sets 10000). On a cluster of servers that each keep the whole data set, `cluster` names it in the servers' `remote_servers`: each tenant's database is made on every server with the engines of copies the server has — a `Replicated` database and `Replicated…MergeTree` tables, as `system.table_engines` and `system.database_engines` name them (`engine_prefix` sets another prefix) — so their changes go through the database's log, their rows to every server through ClickHouse Keeper, and they keep their tokens by default. The first server that answers takes the queries; a block is written when most servers have it and a read sees every such block. reasonr-deploy makes such a cluster of three servers with Keeper on each.

```yaml
  analytics: { type: clickhouse, addr_env: REASONR_CLICKHOUSE_ADDR, user: reasonr, password_env: REASONR_CLICKHOUSE_PASSWORD, cluster: reasonr }
```

**A tenant apart.** `tenants.<t>.analytics` names a store of a tenant's own — a large client's cluster — and the other tenants stay in the store of `analytics:`; the units of the effect stream go each to its tenant's store, and its searches, rebuilds, checks and BI user read it. To move a tenant's analytics: `reasonrd analytics move --tenant acme --to acme-an` builds its rows in the new store from the event store and checks its rollups there; then name the store in `engine.yaml` and restart, `reasonrd analytics rebuild --tenant acme` takes the units committed meanwhile, and `reasonrd analytics move --tenant acme --to analytics --drop-old` drops its rows from the store it left.

```yaml
stores:
  main:    { type: postgres, dsn_env: REASONR_DSN }
  acme-an: { type: clickhouse, addr_env: ACME_CLICKHOUSE_ADDR, user: reasonr, password_env: ACME_CLICKHOUSE_PASSWORD }
analytics: main
tenants:
  default: {}
  acme: { analytics: acme-an }
```

## Physical plans

Annotations of the model (`@recent`, `@append`, `@large`, a module's own) say what a type or an index is for; a store's `plans` say how to build it:

```yaml
stores:
  main:
    type: postgres
    dsn_env: REASONR_DSN
    plans:
      recent: { using: brin }               # every @recent index
      Dispatch.Unit.byCell: { using: hash } # one index
```

An ordinary PostgreSQL index is a `btree`, or `hash` (one key, not unique) or `brin` (not unique); a `@text` index is `gin`. An index's own path wins over its annotations, and those over its type's. `reasonrd check --plans` prints each index's plan.

## Schema changes

At start, and with `reasonrd migrate`, the engine compares the model with the schema it stored for the tenant's model and applies the difference ([operations](operations.md#migrations)).

## Why

- [Documents with typed keys](../07-why/engine.md#documents-with-typed-keys): no DDL for most model changes.
- [One transaction, an outbox, no distributed transactions](../07-why/engine.md#one-transactional-store-and-an-outbox).
