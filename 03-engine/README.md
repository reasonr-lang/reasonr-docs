# 3. The engine

The engine runs a model: it stores its state, runs its calls as units of work, serves its API and its apps, talks to its external systems, encrypts its sensitive data and keeps its tenants apart. The model says nothing about any of it, so the same model runs in memory for tests, on PostgreSQL in one region, or on a replicated cluster. This part is for architects, engine developers and operators.

1. [Engine kinds](kinds.md): stateless and replicated, the process roles, choosing.
2. [Configuration](configuration.md): `engine.yaml` key by key, and checking it.
3. [Stores](stores.md): the main store, projections, the event store, tenancy, the physical plans.
4. [The HTTP API](http-api.md): commands, queries, notifications, canonical JSON, idempotency, consistency, live queries, acting as an actor.
5. [The API contract](api-contract.md): publishing, versions, renames, deprecation.
6. [MCP](mcp.md): the interface for AI agents.
7. [Integrations](integrations.md): requests and queries to the integration service, retries, the engine's tokens, the systems' answers.
8. [The bus and events](bus.md): the event store, publishing to Kafka, codecs.
9. [Sign-in](sign-in.md): people, machines and agents; sessions; the portal; impersonation; test mode.
10. [The interface](interface.md): the app API, the web runtime, catalogs, receipts.
11. [Sensitive data](sensitive-data.md): keys, the KMS, forgetting, backups, rotation.
12. [Operations](operations.md): migrations, timers and dead letters, feature flags, demo tenants, telemetry, health.
13. [Observability](observability.md): metrics, logs, traces, the run-time switches, service levels, alerts, dashboards, the monitoring stack; the [runbooks](runbooks.md).
14. [Plugins and distributions](plugins.md): ports and adapters, `reasonr-build`, binary plugins, the standard `reasonrd`.
15. [Performance and scale](scale.md): what the engine was measured at, and how it scales.
16. [Framework flags](framework-flags.md): a breaking change shipped switched off, the flags at run and build time, the API checks of the repositories and the release.
17. [Compiled programs](compiled.md): a model's program compiled to Go and linked into the engine, the stripped model file, the differential run.

The exact behavior is the RFC's [§29–§32](../06-specification/rfc/29-go-runtime.md#29-go-runtime) and [§31](../06-specification/rfc/31-the-default-engine-implementation.md#31-the-default-engine-implementation).
