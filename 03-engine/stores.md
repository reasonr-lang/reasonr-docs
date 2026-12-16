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
| `clickhouse` | production: the analytics only (`reasonr-clickhouse`) | `addr` or `addr_env` (the native protocol's addresses), `user`, `password` or `password_env` |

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

`analytics:` names the store that keeps a row per event for the [reports](../02-language/reports.md) (compiler plan 0047): a `postgres` store — a schema per tenant (`an_<tenant>`), a table per type — or a `clickhouse` one — a database per tenant, one wide table of every event. A main store in memory keeps them without the key (tests). The effect stream's `analytics` consumer writes them after commit, a batch applied once by its positions; a query that passes `after` sees them. A tenant's tables are made with its first rows of a type. `reasonrd analytics rebuild [--tenant t]` takes the rows and the rollups anew from the event store, `reasonrd analytics check` compares each rollup with its search over the rows, `reasonrd analytics bi --tenant t` gives a tenant's BI tool a read-only user of its own rows. The store keeps no backups of its own: a restore is a rebuild.

```yaml
stores:
  main:      { type: postgres, dsn_env: REASONR_DSN }
  analytics: { type: clickhouse, addr_env: REASONR_CLICKHOUSE_ADDR, user: reasonr, password_env: REASONR_CLICKHOUSE_PASSWORD }
analytics: analytics
limits: { analytics_page: 10s, analytics_stream: 10m }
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
