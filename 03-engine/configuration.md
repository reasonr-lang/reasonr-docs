# Configuration

`engine.yaml` is the engine's configuration: which kind, which stores, which transports, who may sign in, which tenants run which model. It is the platform's, not the model's: the same model runs on a configuration for tests, one for staging and one for production. Without a file, everything is in memory, HTTP on `:8080`, one tenant `default` with the base model. RFC [§31.1](../06-specification/rfc/31-the-default-engine-implementation.md#311-engine-configuration-not-part-of-the-model).

```sh
reasonrd check --config engine.yaml src      # the configuration against the model and each extension
reasonrd --config engine.yaml --model src    # the server; it runs the same check at start
```

An unknown key is an error with its line, so a misspelled setting never passes silently. `reasonrd check` also checks the configuration against the model: a projection that can only be synchronous, a store's capabilities, an external system with no transport, a missing key store for sensitive data (C0007), a forget journal in the main database (C0009, a warning).

## A complete example

```yaml
engine: stateless                 # the engine kind; another kind reads its own section, named after it
plugins: [./plugins/oracle.so]    # binary plugins, relative to this file, loaded first

stores:
  main:   { type: postgres, dsn_env: REASONR_DSN, tenancy: rls }   # column (the default) or rls
  search: { type: postgres, dsn_env: SEARCH_DSN }

state: main                       # entities, timers, the outbox, requests, uniqueness, idempotency
projections:
  default: main                   # synchronous: in the commit's transaction
  RideBoard: search               # asynchronous: from the outbox
events: main                      # the event store; without it, events are not kept
files: /var/lib/reasonr/files     # uploaded files; without it, in memory
features: main                    # the feature flags' state and journal; state by default
contexts: [Dispatch]              # the bounded contexts this process serves; all by default
# contexts: { Billing: { main: billing, serve: true, bus: false, at: "" } }   # the map form: a context's own store and process

crypto:
  kms: { type: vault, address: "https://vault:8200", key: reasonr, token_env: VAULT_TOKEN }
  cache: { subjects: 100000, ttl: 5m }
  forget_log: audit               # a store outside the main database

bus:
  type: kafka
  brokers: [kafka:9092]
  topic: "reasonr.{kind}.{type}"
  notifications: true
integrations:
  workers: 64
  retry: { initial: 1s, multiplier: 2, max_interval: 1m, max_elapsed: 1h }
  auth: { key_env: REASONR_INTEGRATIONS_KEY, kid: "2026-10" }
  default: { type: http, url: http://integrations:8090, timeout: 10s }
notifications:
  hub: { type: postgres }
  delivery: [websocket, longpoll]

ingress:
  - type: http
    listen: ":8080"
    mcp: true
    live: { debounce: 100ms, max: 1000, poll: 5s }
    ui:
      dir: /srv/ui                # an own build of the web runtime; without it, the built-in one
      auth:
        session:
          public: https://app.example.com
          key_env: REASONR_SESSION_KEY
      map: { tiles: "https://tiles.example.com/{z}/{x}/{y}.png", attribution: "© OpenStreetMap contributors" }
auth:
  - type: oidc
    issuer: https://sso.example.com/realms/{tenant}
    actor: { type: Auth.User }
    machine: client_id
impersonation:
  roles: [admin]
tenants:
  default: {}
  acme-prod: { extension: acme }
  demo: { demo: true }
telemetry:
  logs: { format: json, level: info }
  metrics: { type: prometheus, listen: ":9100" }
limits: { retries: 16, consistency_wait: 2s, idempotency_ttl: 24h }
```

## The keys

| Key | What | Page |
|---|---|---|
| `engine` | the kind: `stateless` by default; the kind reads the section of its name (`stateless:`, `replicated:`) | [engine kinds](kinds.md) |
| `plugins` | binary plugins loaded before the rest | [plugins](plugins.md) |
| `stores` | the stores by name, each with a `type` and its adapter's settings, and `plans` | [stores](stores.md) |
| `state` | the store of the state (`main` by default) | [stores](stores.md) |
| `projections` | a store per projection, `default` for the rest | [stores](stores.md#projections) |
| `events` | the event store | [the bus and events](bus.md) |
| `analytics` | the store of the reports' rows: a row per event; a model with an aggregate search of events does not start without it unless the main store is in memory | [stores](stores.md#analytics) |
| `main_stores` | the main stores of tenants placed apart, beside `state:`: a tenant moves to one | [stores](stores.md#a-tenants-own-main-store) |
| `files` | the directory of uploaded files, or a bucket: `{type: s3, endpoint, bucket, region, access_key_env, secret_key_env, path_style}` | [files](#files-on-s3) |
| `features` | the store of the flags | [operations](operations.md#feature-flags) |
| `contexts` | the bounded contexts of this process: a list, or a map `{C: {main, serve, bus, at, ca}}` — a context's own main store, served elsewhere, its events from the bus, the address of its process (`https://` with `ca`, the authority of its certificate) | [stores](stores.md#a-bounded-contexts-own-main-store) |
| `context_stores` | the main stores a bounded context moves to, beside those `contexts.<C>.main` names: every process names them | [stores](stores.md#a-bounded-contexts-own-main-store) |
| `crypto` | `kms`, `cache` (`subjects`, `ttl`), `forget_log` | [sensitive data](sensitive-data.md) |
| `bus` | `type`, the adapter's settings, `topic`, `notifications`, `codec`, `create_topics` | [the bus and events](bus.md) |
| `integrations` | `workers`, `retry`, `auth`, `default` and a transport per system | [integrations](integrations.md) |
| `notifications` | `hub` (between instances: `postgres`, `kafka`), `delivery` (`websocket`, `longpoll`) | [the HTTP API](http-api.md#notifications), [scale](scale.md#gateways) |
| `gateway` | `api`: the address of the api role a gateway process forwards its writes to (or `REASONR_GATEWAY_API`) | [scale](scale.md#gateways) |
| `fanout` | `rate`: the rows a second each tenant's fan-outs run at | [fan-out](../02-language/fanout.md) |
| `ingress` | the incoming transports: `http` with `listen`, `tls` (`cert`, `key`: HTTPS), `codec`, `codecs`, `log`, `mcp`, `live`, `ui` | [the HTTP API](http-api.md), [MCP](mcp.md), [the interface](interface.md) |
| `auth` | the authenticators, tried in order: `oidc`, `jwt`, `keys` | [sign-in](sign-in.md) |
| `impersonation` | `roles` that may act as an actor | [sign-in](sign-in.md#acting-as-someone) |
| `egress` | what goes to external models: `mode`, `kinds`, `threshold`, `recognizer` (Presidio's analyzer) | [sensitive data](sensitive-data.md#external-models) |
| `framework` | `flags`: the framework's run-time flags by name (or `REASONR_FLAGS`) | [framework flags](framework-flags.md) |
| `tenants` | each tenant's `extension`, `demo`, `main` and `analytics` (stores of its own), `theme` (its apps' brand), `execution` (`interpreted`, `compiled`, `differential`) | [operations](operations.md#tenants), [stores](stores.md#a-tenants-own-main-store), [brands](interface.md#brands), [compiled programs](compiled.md#choosing-per-tenant) |
| `training` | the tours' training tenants outside test mode: `reset` (the time of day each starts again, `04:00`), `zone` (UTC by default) | [operations](operations.md#training-tenants), [tours](../02-language/tours-and-hints.md#how-the-runtime-plays-them) |
| `telemetry` | `logs` (`format`, `level`), `metrics` (`type: prometheus`, `listen`, `tenants`), `traces` (`type: otlp`, `endpoint` or `endpoint_env`, `sample`, `service`), `calls` (`retention`, or `off`), `usage` (`window`, or `off`; off in test mode unless written) | [operations](operations.md#telemetry), [observability](observability.md), [debugging](../04-tools/debugging.md) |
| `limits` | `retries` (conflict reruns), `consistency_wait` (`after`), `idempotency_ttl`, `analytics_page` and `analytics_stream` (a report's time: 10 s, 10 min), `call_timeout` (each attempt of a store's or a broker's call: 15 s, then 503 `unavailable`) | [the HTTP API](http-api.md#commands) |

A setting that is a secret has a `…_env` twin naming an environment variable (`dsn_env`, `token_env`, `key_env`): keep secrets out of the file.

## Configurations by purpose

| Purpose | What it has |
|---|---|
| tests (`reasonrd test`) | nothing: memory, test mode, an ephemeral tenant per test |
| local work (`reasonrd dev`) | nothing, or the platform's debug configuration with its real database (`engine.dev.yaml`) |
| production | real stores, a key store, sign-in, the published API, the tenants |

The pilot's `pilot-platform` has all three ([pilot-docs](https://github.com/reasonr-lang/pilot-docs)).

## Files on S3

Uploaded files go to a bucket of an S3-compatible store instead of a directory: RustFS on premises, S3 itself, a cloud's or a customer's own. The engine makes the bucket at start if it is not there; every request is signed (AWS Signature Version 4).

```yaml
files:
  type: s3
  endpoint: "http://s3:9000"          # the store's address
  bucket: files
  region: us-east-1                   # the default
  access_key_env: REASONR_S3_ACCESS_KEY   # the defaults: the variables of the credentials
  secret_key_env: REASONR_S3_SECRET_KEY
  path_style: true                    # endpoint/bucket/key, as stores on premises want (the default); false: bucket.endpoint/key
```

A file is the object `<tenant>/<id>` with its metadata beside it; the uploads no command took are swept as from a directory. The bucket's versioning and its copy to another site are the store's: the delivery plan's backups rely on them.

