# PostgreSQL

`reasonr-postgres` is the engine's adapters on PostgreSQL (on `pgx`): the main store with its timers, outbox, requests, idempotent answers and keys; asynchronous projections; the event store; the forget journal; the feature flags; the effect stream's coordination; and the notification hub on LISTEN/NOTIFY. Several `reasonrd` instances work on one database. The standard `reasonrd` links it.

```yaml
stores:
  main: { type: postgres, dsn_env: REASONR_DSN, tenancy: rls, max_conns: 20 }
  audit: { type: postgres, dsn_env: REASONR_AUDIT_DSN, max_conns: 2 }   # the forget journal, outside the main backup

state: main
events: main
notifications:
  hub: { type: postgres }        # LISTEN/NOTIFY on the main store's connections, or its own dsn
crypto:
  forget_log: audit
```

| Key | |
|---|---|
| `dsn`, `dsn_env` | the connection string, or the variable holding it |
| `tenancy` | `column` (the default): every query filters by the tenant column; `rls`: row-level security shows a connection only the tenant it set (the application's role must not be a superuser) |
| `max_conns` | the pool's size |
| `plans` | how indexes are built: an index's path (`Dispatch.Unit.byCell`) or an annotation (`recent`, `text`, `Geo.near`) to `{ using: … }`; an ordinary index is `btree`, or `hash` (one key, not unique) or `brin` (not unique); a text index is `gin` |

A store of this type may be any of the stores: main, projections, events, the forget journal, and the entity database of an engine kind that keeps entities in memory.

## The schema

The engine lays the model out and the adapter creates the tables at start or with `reasonrd migrate`: a table per entity type and projection (`e_…`, `p_…`), the document of the state in `jsonb` and typed columns for index keys; system tables for timers, the outbox, requests, idempotency, keys, flags and the schema's versions (`rt_…`). [Stores](../03-engine/stores.md) shows them. A model change rarely needs DDL: a new field is in the document.

## Checking it

Its own tests run the engine's byte-level conformance suites against a live PostgreSQL (`REASONR_TEST_POSTGRES`); the distribution's tests run the example models on it through the whole engine.
