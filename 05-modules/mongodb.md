# MongoDB

`reasonr-mongodb` is the engine's stores on MongoDB: the main store with its timers, outbox and requests, the event store, the forget journal and the feature flags. A unit of work is a MongoDB transaction, so the database must be a replica set. The standard `reasonrd` links it.

```yaml
stores:
  main: { type: mongodb, uri_env: REASONR_MONGODB_URI, database: reasonr }

state: main
events: main
notifications:
  hub: { type: postgres, dsn_env: REASONR_HUB_DSN }   # see below
```

| Key | |
|---|---|
| `uri`, `uri_env` | the connection string (with `replicaSet`), or the variable holding it |
| `database` | the database, `reasonr` by default |
| `plans` | accepted and not applied yet: every index is a B-tree, and `reasonrd check --plans` lists them |

A collection per entity type and projection, with the same documents and key fields as the PostgreSQL layout. A `@text` index keeps its field's words as an array with a multikey index, and a search by words is an anchored expression per word.

**The hub.** MongoDB has no notification hub: the `memory` hub reaches only one process. With several instances serving clients, use the `postgres` hub with its own `dsn`, so notifications and flag changes reach every instance.

## Checking it

Its tests run the engine's byte-level suites against a live replica set (`REASONR_TEST_MONGODB`); the distribution's tests run the example models on it.
