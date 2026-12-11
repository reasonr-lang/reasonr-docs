## 33. Tools

| Tool | Purpose |
|---|---|
| `reasonr check [--extension t]` | Compilation and all checks (human output or `--format json`); by default the base model and every extension, `--extension base` — the base model only |
| `reasonr test`, `reasonr dev` | Running the model on the project's engine (`reasonr.yaml`: `src`, `platform.image` — local or from a registry, `platform.build` — the platform sources to build the image if it is missing, or `platform.command`): acceptance tests (`reasonrd test`) and local debugging (`reasonrd dev`; with an image — the platform's debug environment `/etc/reasonr/dev/compose.yaml`: databases and the engine) |
| `reasonr mod download`, `reasonr mod verify` | Project modules (§23.3): downloading into the module cache and `reasonr.lock`, checking the cache by checksums |
| `reasonr fmt` | The canonical format |
| `reasonrd test [--driver memory,api,web,mobile] [--url address \| --config engine.yaml] [--extension t] [--affected [--base ref] \| --impact report.json] [--seed n] [--coverage] [--place place] [--navigate path] [--artifacts dir] [path[:line]]` | Acceptance tests; on UI drivers — through every place (§27.3); `--artifacts` — screenshots of failures. `--driver web` is in a binary that links the web driver, as `reasonrd` does (the browser — `reasonrd web install`) |
| `reasonrd dev [--config engine.yaml] [--integrations System=url,…] [--ui dir\|url]` | Local debugging: the engine in test mode (fakes, sign-in by choosing the caller), without `--config` — everything in memory; the named systems run on the real integration service; a change of `*.rr` rebuilds the engine without restarting the process |
| `reasonr ui eject <app>` | The layout `auto` builds — a source for your own (§22.9) |
| `reasonr run` | A local run of the API and UI on the in-memory engine |
| `reasonr build [--dump-schema] [--dump-ui] [--dump-impact] [--ui-types]` | Building the model; the schema for compatibility checks; the interface program; the test impact analysis graph (§27.4); TypeScript types for primitive implementations (§31.4) |
| `reasonr impact [--base ref] [--format json] [--allow-test-changes test]` | The tests of each model a change affects, and why; an error — a flag added while an old test changed (§27.4) |
| `reasonrd openapi --integrations` | The OpenAPI of the integration service contract (§18) |
| `reasonr-ui dev\|test\|build\|types\|typecheck` | The platform UI build (package `@tycheg/reasonr-vite`): primitive implementations, their tests, a dev server with a proxy to the engine and the primitives page `/ui/_primitives`, a build with a manifest, interfaces from the model |
| `reasonrd check [--config engine.yaml]`; `reasonr-build [-f components.yaml]` | The engine configuration against the models: the base one and with extensions (§31.1); a server with its own set of adapters, built from a manifest |
| `reasonrd migrate [--run <migration>]` | Migrations: the store schema by the model, manual migrations |
| `reasonrd sensitive rotate [--from <engine.yaml>]` | Rewrap tenant keys with a new KMS master key (`--from` — a configuration with the previous `crypto.kms`; without it — with a new key version of the same KMS) |
| `reasonrd sensitive replay --since <time>` | After restoring the main database from a backup, repeat the `forget`s from the `crypto.forget_log` journal written no earlier than the backup time |
| `reasonr feature list [--format json]`, `reasonr feature remove <flag> [--off]` | Feature flags of the sources (§23.4); removing a rolled-out flag from the code: the "on" branch stays (`--off` — the "off" one) |
| `reasonrd feature list\|on\|off [--config engine.yaml]` | Feature flags in production: the code's flags with date and rollout; switching on and off by level — actor, role in a tenant, tenant, everyone |
| `reasonr graph` | Mermaid diagrams of commands, events, calls, timers and external systems — an Event Storming board from code; `--contexts` — the context map with ACLs |
| `reasonr explain Order.Cancel` | A natural-language description of a command: who may call it, what it checks, what it changes |
| `reasonr sensitive` | The sensitive data map: which fields, whose, where they flow |
| `reasonr extract Context` | An analysis of extracting a bounded context into a separate process (§23.2) |
| `reasonrd perf smoke\|load\|capacity [--rate n/s] [--duration d] [--ramp d] [--config \| --url] [--baseline report.json] [--format json]` | Performance tests `*.perf.rr` (§27.6): an open load model, latencies, `then` checks over `stats` and `baseline` |
| `reasonrd demo list`, `reasonrd demo load "<scenario>" --tenant demo (--config \| --url) [--repeat n --parallel n --seed n]` | Demo data (§27.5): `*.demo.rr` scenarios fill a tenant with `demo: true` |
| `reasonrd mcp --stdio --as …` | The model's MCP server for an agent on a developer machine (§31.3.2) |
| `reasonr api publish\|unpublish\|release\|deprecate\|retire\|openapi\|list` | The external API contract (§31.3.1): publishing, versions, deprecation, OpenAPI |
| The LSP server | Highlighting, completion, go to definition, diagnostics |
| `AGENTS.md` and templates | Rules for AI agents; the loop: edit → `reasonr check` → `reasonrd test` |

**Work by role** (examples — the pilot repositories' READMEs). A product engineer works in the model: `reasonr check`, `reasonr test` (one test — `file:line`), `reasonr dev` — the model on the platform image with a real database, its own primitives and fakes. An integrator debugs a service on `reasonrd dev --integrations System=url`: the named systems run on the service, the rest are fakes. A UI developer — `reasonr-ui test` and `reasonr-ui dev` next to `reasonrd dev`. The pipeline — `reasonr test --driver api,web`.

`reasonr` commands are the compiler: they need no engine. Tests, configuration checks and building a server are done by the engine (`reasonrd`): a custom engine build runs the tests on the adapters the model runs on.
