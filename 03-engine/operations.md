# Operations

Running a model in production: changing its schema, bringing back what failed, rolling out its flags, filling demo tenants, watching it. RFC [§32](../06-specification/rfc/32-schema-and-migrations.md#32-schema-and-migrations), [§33](../06-specification/rfc/33-tools.md#33-tools).

## Migrations

The engine keeps the schema of each tenant's model in the database. At start, and with `reasonrd migrate`, it compares the model with it and applies the difference:

| A change of the model | What happens |
|---|---|
| a new entity, projection, query, command, event, rule, app, screen or primitive | automatic |
| a new field | automatic, with its default |
| a rename with `@was` | automatic |
| a new index | automatic; a unique one is checked first, and the migration stops with the duplicates listed |
| a new event argument with a default | automatic: old events read it as the default |
| widening `int` to `bigint` | automatic |
| a field becomes, or stops being, `@sensitive` | automatic: encrypted or decrypted in rows ([sensitive data](sensitive-data.md#when-the-marking-changes)) |
| removing an event's argument or changing its type | forbidden: a new event instead |
| changing a field's type | a manual migration |
| removing a command that scheduled timers name | a manual migration |
| a new projection over existing data | a manual fill migration |

`reasonr check --against old-schema.json` says before a release whether the new model reads the stored data (E11xx); `reasonr build --dump-schema` gives a release's schema.

**A manual migration** is written in the language, in the model: `all <Entity>` enumerates the records, and each command it calls is a unit of work of its own.

```rr skip
migration fillRideBoard
  for rideId in all Ride
    [rideId].writeBoard()
```

```sh
reasonrd migrate --config engine.yaml --model src                     # the schema
reasonrd migrate --config engine.yaml --model src --run fillRideBoard # a manual migration
```

**Moving between engines** is an export and an import of a canonical format: NDJSON of the entities' snapshots, the timers, the schema's version, the wrapped subject keys and the events if kept. Projections are recomputed by migrations.

## Timers and dead letters

A timer that failed every attempt is **dead**, and an effect (a request, an asynchronous projection, a reaction across processes) that failed its retries is a **dead letter**. Both are kept, not lost:

```sh
reasonrd timers retry --config engine.yaml --model src [--tenant t]      # the dead timers back to work
reasonrd dispatch retry --config engine.yaml --model src [--consumer c]  # the dead letters, once the recipient is fixed
```

## Feature flags

```sh
reasonrd feature list --config engine.yaml --model src
reasonrd feature on Ordering.tips --config engine.yaml --model src --role support --tenant acme-prod
reasonrd feature on Ordering.tips --url http://localhost:8080 --all       # an engine in test mode
reasonrd feature off Ordering.tips --config engine.yaml --model src
reasonrd feature log --config engine.yaml --model src                     # who, when, what
```

Levels are an actor, a role in a tenant, a tenant and everyone ([feature flags](../02-language/feature-flags.md#rollout)). The state lives in the `features` store, and instances learn of a change through the notification hub, without a restart.

## Tenants

```yaml
tenants:
  default: {}
  acme-prod: { extension: acme }
  acme-staging: { extension: acme }
  demo: { demo: true }
```

A tenant names its model (`extension`, the base without one), and may keep its data in stores of its own (`main`, `analytics`): `reasonrd tenant move` moves it there while it works ([stores](stores.md#a-tenants-own-main-store)). A **demo** tenant accepts a scenario's time offset, runs the fakes of external systems and opens the sign-in portal to anyone, so `reasonrd demo load` can fill it ([demos](../02-language/demos-and-load-tests.md#demos)).

## Telemetry

```yaml
telemetry:
  logs: { format: json, level: info }               # text or json; debug, info, warn, error
  metrics: { type: prometheus, listen: ":9100" }
```

- **Logs** are `slog`, to standard output. Arguments marked `@sensitive` never reach them.
- **Metrics** are Prometheus, on their own listener or at `/metrics`:

  | Metric | What |
  |---|---|
  | `reasonr_http_requests_total`, `reasonr_http_request_seconds` | HTTP requests and their latency |
  | `reasonr_commands_total`, `reasonr_command_seconds`, `reasonr_conflicts_total` | units of work, their time, version conflicts that reran a call |
  | `reasonr_timers_total` | timers run |
  | `reasonr_dispatch_delivered_total`, `reasonr_dispatch_failures_total`, `reasonr_dispatch_dead_total`, `reasonr_lag` | the effect stream: delivered, failed, dead letters, each consumer's lag |
  | `reasonr_outbox_trimmed_total` | outbox entries deleted |
  | `reasonr_requests_total`, `reasonr_request_delivery_seconds` | external requests by outcome, from commit to delivery |
  | `reasonr_bus_published_total`, `reasonr_bus_failures_total`, `reasonr_bus_dropped_total`, `reasonr_bus_publish_seconds` | the bus |
  | `reasonr_api_calls_total` | calls by method and API version |
  | `reasonr_ui_receipts_total` | what the interface showed its users |

- **Health:** `/healthz` (the process is alive) and `/readyz` (it serves).
- Tracing (`telemetry.traces`, the key `traces`) is reserved and not implemented yet.

## Checking a configuration

`reasonrd check --config engine.yaml src` before a deploy, and `reasonrd check --plans` for the indexes' physical plans ([configuration](configuration.md)).

## Why

- [Migrations from the model's difference](../07-why/engine.md#migrations-from-the-models-difference): most changes need none written.
