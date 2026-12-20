# The engine's commands

`reasonrd` runs a model: in tests, on a developer's machine, in production. Its first argument is a command; every command and flag is in the [reference](reference/reasonrd.md).

## On a developer's machine

```sh
reasonrd dev src                                    # test mode, in memory, reloads on change; the apps at /ui/
reasonrd dev --config engine.dev.yaml src           # the same on the platform's real database
reasonrd dev --integrations Payments=http://localhost:8090 src   # one system on its service, the rest on fakes
reasonrd dev --ui http://localhost:5173 src         # the apps from a UI build's dev server
reasonrd mcp --stdio --as actor=Customer:<id> src   # the model's MCP server for an agent
reasonrd openapi src                                # the API's OpenAPI
reasonrd openapi --integrations src                 # the integration service's OpenAPI
```

`reasonrd dev` has a tenant per extension, the fakes of external systems, the sign-in portal and the `Test` scheme; a change of a `*.rr` file rebuilds the program without restarting (an error keeps the previous program and goes to the log).

## Tests, demos, load

```sh
reasonrd test [--driver memory,api,web,mcp,manual] [--coverage ui,transitions,model] [--affected] src
reasonrd test --serve --listen :7070 src            # a coordinator for workers
reasonrd test-worker --coordinator http://ci:7070   # a worker
reasonrd demo list src
reasonrd demo load "A week of rides" --tenant demo --config engine.yaml src
reasonrd perf smoke|load|capacity|stress|spike|soak|scalability src
reasonrd web install --with-deps                    # Chromium for --driver web
reasonrd mobile install --platform all              # Appium with its Android and iOS drivers for --driver mobile
```

See [tests](../02-language/tests.md), [demos and load tests](../02-language/demos-and-load-tests.md) and [testing in CI](testing.md).

## In production

```sh
reasonrd check --config engine.yaml src             # the configuration against the model
reasonrd check --config engine.yaml --plans src     # the indexes' physical plans
reasonrd migrate --config engine.yaml --model src [--run migration]
reasonrd migrate --plan --config engine.yaml --model src   # what it would do, how long, what it blocks: on a copy
reasonrd migrate --plan --refuse-rows 100000 …             # exit 1 when it would block writes to a bigger table
reasonrd migrate --finish --config engine.yaml --model src # after a rollout: the key columns the previous release did not write
reasonrd --config engine.yaml --model src [--roles api,timers,dispatch]
```

`reasonrd` without a command is `serve`: the server. `--roles` chooses the process's roles ([engine kinds](../03-engine/kinds.md#stateless)), `--listen` overrides the ingress's address, `--ui` serves an own build.

## Operations

| Command | Does |
|---|---|
| `reasonrd timers retry` | brings back the dead timers |
| `reasonrd dispatch retry` | delivers the dead letters again |
| `reasonrd feature list\|on\|off\|log` | the feature flags' rollout |
| `reasonrd sensitive replay --since <time>` | repeats the forgets after a restore |
| `reasonrd sensitive rotate [--from old.yaml]` | rewraps the tenant keys with a new master key |
| `reasonrd topics [--format json]` | the bus's topics, for Terraform or GitOps |
| `reasonrd api usage --url …` | who calls which API version |
| `reasonrd export --tenant t [--out file]` | a tenant's logical backup: its state in the canonical format (NDJSON: a header, the entities, the files they refer to, the history, the timers, the counters) |
| `reasonrd import --tenant t [--in file]` | loads an export into an empty tenant, in any store and engine kind |
| `reasonrd verify --tenant t` | checks a store's state against the model: each entity, the uniqueness, the timers, the files the entities refer to |
| `reasonrd tenant move --tenant t --main store` | moves a tenant to another main store while it works, its commits held for its last units; `--drop-old store` then drops its rows from the store it left ([stores](../03-engine/stores.md#a-tenants-own-main-store)) |
| `reasonrd context move --context C --main store` | moves a bounded context to another main store while it works, its units held for its last ones; `--drop-old store` then drops its rows from the store it left ([stores](../03-engine/stores.md#a-bounded-contexts-own-main-store)) |
| `reasonrd replay --entity Type:id --event e` or `--position p` | a unit of work's call run again on its entities' state before it, its events compared with the ones kept; `--no-keys` stops at the first sealed value ([debugging](debugging.md#replay)) |
| `reasonrd entity correct Type id --set f=v --reason "…"` | a record corrected by its `_corrected` event, the operator and the reason in its history ([debugging](debugging.md#the-operators-tools)) |
| `reasonrd query '[Type].where(…).limit(n)'` | an operator's search, read-only |
| `reasonrd call --as Type:id \| --role r Type:id.Command '{…}'` | a command or a query sent as someone, the operator named |
| `reasonrd debug` | the model's debugger over the Debug Adapter Protocol, as an editor starts it ([debugging](debugging.md#the-debugger)) |
| `reasonrd usage report [--window 30d]` | the parts of the program that never ran in the window ([debugging](debugging.md#what-production-never-used)) |
| `reasonrd push keys` | a VAPID key pair for Web Push: the private half for the integrations' `push`, the public one for `ui.push_key` ([push](../03-engine/interface.md#push-notifications)) |
| `reasonrd analytics rebuild\|check\|bi\|move` | the reports' rows taken anew from the event store, the rollups compared with their searches, a tenant's BI user, a tenant's analytics built in another store ([stores](../03-engine/stores.md#analytics)) |

They take the production configuration (`--config engine.yaml --model src`). An export holds sensitive values in the clear, so it is kept encrypted; after an import, `reasonrd sensitive replay` forgets again the subjects forgotten since the export, before any traffic comes in. See [operations](../03-engine/operations.md).

## Building an engine

`reasonr-build` (from `reasonr-engine`) builds a binary or a binary plugin from a manifest of plugins ([plugins](../03-engine/plugins.md)).
