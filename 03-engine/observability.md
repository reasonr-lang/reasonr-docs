# Observability

An environment says how it is doing and why, before its users do. The engine serves **metrics** for detecting and investigating incidents, writes **logs** at `critical` and `fatal` by default, makes **traces** when they are switched on, and ships the **rules** — percentiles and alerts with their [runbooks](runbooks.md) — and the **dashboards** made from the model. The monitoring stack (Prometheus, Alertmanager, Grafana, OpenSearch, the OpenTelemetry collector) is a dependency `reasonr-deploy` places beside an environment. Plan [0048](https://github.com/reasonr-lang/reasonr-compiler/blob/main/docs/plans/0048-observability.md).

```yaml
telemetry:
  logs: { format: json }                                   # level: critical by default
  metrics: { type: prometheus, listen: ":9100", tenants: false }
  traces: { type: otlp, endpoint: "http://monitoring:4318", sample: "0" }
slo: { command: 10ms, query: 100ms, availability: 99.9 }   # the defaults; a call's @slo wins
```

## Metrics

A metric counts **what the application and the engine do — how many times, how it ended, how long it took** — labelled only by the model's names (a method, an error, a screen, a timer, an external system) and the outcome (`ok`, `rejected`, `conflict`, `forbidden`, `unavailable`, `failed`). It never carries a business value or dimension: those are the [analytics](../02-language/reports.md)' questions. Every metric names what reads it: an alert, a runbook or a dashboard. `tenants: true` adds the label `tenant` to the per-tenant ones — fine with a hundred tenants, not with ten thousand. The catalog (`reasonrd telemetry metrics`):

| Area | Metric | Type | Labels | What it counts | Read by |
|---|---|---|---|---|---|
| Commands | `reasonr_commands_total` | counter | method, outcome, (tenant) | Commands by method and outcome: ok, rejected, conflict, forbidden, unavailable, failed. | alert ReasonrErrorBudgetBurn (the share not ok and not rejected); dashboard Commands |
| Commands | `reasonr_command_seconds` | histogram, p50–p99 | method, (tenant) | The whole call of a command: its checks, prepare, unit of work and commit. | alert ReasonrCommandSlow (p99 over the objective); dashboard Commands |
| Commands | `reasonr_command_prepare_seconds` | histogram, p50–p99 | method, (tenant) | The prepare block of a command, apart. | runbook command-slow (is prepare the slow part); dashboard Commands |
| Commands | `reasonr_command_conflicts_total` | counter | method, (tenant) | Repeats of a command on a version conflict. | runbook command-slow (contention on one record); dashboard Commands |
| Queries | `reasonr_queries_total` | counter | method, outcome, (tenant) | Queries by method and outcome: ok, rejected, forbidden, unavailable, failed. | alert ReasonrErrorBudgetBurn; dashboard Queries |
| Queries | `reasonr_query_seconds` | histogram, p50–p99 | method, (tenant) | The duration of a query. | alert ReasonrQuerySlow (p99 over the objective); dashboard Queries |
| Queries | `reasonr_query_live_subscribers` | gauge | method | Subscribers of live queries in the process. | runbook live-queries (a surge of reruns); dashboard Queries |
| Errors | `reasonr_errors_total` | counter | code, method, (tenant) | Errors by code and the method that raised them: the model's by Type.name, the engine's (conflict, forbidden, invalidArgument, unavailable, timeout) and the internal ones by kind. | alert ReasonrInternalErrors (code internal.*); runbook errors (which method, which code); dashboard Errors |
| Screens | `reasonr_ui_receipts_total` | counter | app, kind, name | What reached the users of the apps, counted by the runtimes: screens opened, errors and notifications shown, failed loads and commands, crashes. | alert ReasonrAppCrashes (kind crash); runbook screens; dashboard Apps |
| Screens | `reasonr_ui_first_data_seconds` | histogram, p50–p99 | app, name | A screen's time from opening to its first data, measured by the runtime. | alert ReasonrScreenSlow; dashboard Apps |
| Notifications | `reasonr_notifications_total` | counter | notification, channel, outcome, (tenant) | Notifications by notification, channel (app, push, bus) and outcome: sent, delivered, failed, dropped. | alert ReasonrNotificationsFailing; dashboard Notifications |
| Notifications | `reasonr_notification_delivery_seconds` | histogram, p50–p99 | channel | From the unit of work's commit to a notification's delivery. | runbook notifications; dashboard Notifications |
| Timers | `reasonr_timers_total` | counter | timer, outcome, (tenant) | Fired timers by timer and outcome: ok, rejected, failed, dead, forgotten. | alert ReasonrTimersFailing (failed and dead); dashboard Timers |
| Timers | `reasonr_timer_late_seconds` | histogram, p50–p99 | timer, (tenant) | How late a timer fired against its due time. | alert ReasonrTimersLate; dashboard Timers |
| External requests | `reasonr_requests_total` | counter | system, method, outcome, (tenant) | External request attempts by system, method and outcome: delivered, retry, expired, forgotten, dropped. | alert ReasonrRequestsFailing (retry and dropped); runbook external-system; dashboard Integrations |
| External requests | `reasonr_request_seconds` | histogram, p50–p99 | system, method, (tenant) | The duration of an external request's attempt, the transport's call. | runbook external-system (is the system slow); dashboard Integrations |
| Reactions and projections | `reasonr_effects_handled_total` | counter | consumer, outcome | Units of work the effect stream's consumers handled, by consumer and outcome: ok, failed (retried). | alert ReasonrConsumerFailing; dashboard Effects |
| Reactions and projections | `reasonr_effects_dead_total` | counter | consumer | Dead letters by consumer. | alert ReasonrDeadLetters; runbook dead-letters |
| Reactions and projections | `reasonr_outbox_trimmed_total` | counter |  | Outbox entries deleted after every consumer processed them. | runbook outbox-growing (nothing trimmed while units commit) |
| The bus | `reasonr_bus_messages_total` | counter | topic, outcome | Bus messages by topic and outcome: published, consumed, failed (retried), dropped. | alert ReasonrBusFailing; dashboard Effects |
| The bus | `reasonr_bus_publish_seconds` | histogram, p50–p99 | kind | Time to publish a batch to the bus, by kind: event, notification. | runbook bus (is the broker slow); dashboard Effects |
| Sign-in and sessions | `reasonr_signins_total` | counter | method, outcome, (tenant) | Sign-ins by method (password, phone, token, machine) and outcome: ok, failed. | alert ReasonrSignInsFailing; dashboard Access |
| Sign-in and sessions | `reasonr_sessions_total` | counter | event, (tenant) | Sessions by event: refreshed, revoked, expired; calls refused for a missing permission (refused). | runbook access (a surge of refusals after an update); dashboard Access |
| Files | `reasonr_files_total` | counter | op, outcome, (tenant) | Uploads and downloads by outcome: ok, failed, refused. | alert ReasonrFilesFailing; dashboard Files |
| Files | `reasonr_file_bytes` | histogram | op | The size of uploaded and downloaded files. | runbook files (a surge of large uploads); dashboard Files |
| Lags | `reasonr_lag_seconds` | gauge | queue, consumer | The age in seconds of the oldest item not yet handled, by queue (effects, timers, requests, notifications, projections, analytics) and consumer. | alert ReasonrLag (over the queue's limit); runbook lag; dashboard Lags |
| Dependencies | `reasonr_dependency_seconds` | histogram, p50–p99 | dependency, op | Calls of the stores, the bus, the KMS and the file store by dependency and operation. | runbook dependency (which store is slow); dashboard Dependencies |
| Dependencies | `reasonr_dependency_errors_total` | counter | dependency, op | Failed calls of the dependencies by dependency and operation (conflicts and missing rows are not failures). | alert ReasonrDependencyFailing; runbook dependency |
| Ingress | `reasonr_http_requests_total` | counter | route, code | HTTP requests by route and response code. | alert ReasonrAvailability (the share of 5xx); dashboard Environment |
| Ingress | `reasonr_http_request_seconds` | histogram, p50–p99 | route | HTTP response time by route. | dashboard Environment |
| Ingress | `reasonr_api_calls_total` | counter | method, version | External API calls by method and client version (RFC §31.3.1). | runbook retire-api-version (no client of the version calls any more) |
| Processes | `reasonr_up` | gauge | role | 1 — the process runs, by role. | alert ReasonrDown; dashboard Environment |
| Processes | `reasonr_ready` | gauge |  | 1 — the process is ready to serve (its kind caught up). | alert ReasonrNotReady; dashboard Environment |
| Processes | `go_goroutines` | gauge |  | Goroutines of the process. | runbook process (a leak of goroutines); dashboard Processes |
| Processes | `go_memory_heap_bytes` | gauge |  | Bytes of the Go heap in use. | alert ReasonrMemoryHigh (with the limit); dashboard Processes |
| Processes | `go_memory_limit_bytes` | gauge |  | The Go memory limit (GOMEMLIMIT); 0 — none. | alert ReasonrMemoryHigh; dashboard Processes |
| Processes | `go_gc_pause_seconds_total` | counter |  | The collector's stop-the-world pauses, in seconds. | runbook process (latency from the collector); dashboard Processes |
| Processes | `process_cpu_seconds_total` | counter |  | CPU time of the process, user and system, in seconds. | alert ReasonrCPUSaturated; dashboard Processes |
| Processes | `process_resident_memory_bytes` | gauge |  | The process's resident memory, in bytes. | dashboard Processes |

The durations are histograms: the shipped recording rules give **p50, p80, p95 and p99** of each by its labels (`reasonr:command_seconds:p99{method="Booking.Ride.Book"}`), over the sum of every process's and tenant's buckets. A process's own metrics (goroutines, the Go heap and its limit, the collector's pauses, CPU, resident memory) are read at each scrape.

## Logs

One JSON line per event, each naming its process, at six levels: `debug`, `info`, `warn`, `error`, `critical`, `fatal`. **By default only `critical` and `fatal` are written**: a process that cannot serve, a fault of the engine (`execution fault` with its incident id), a stop. A test mode engine (`reasonrd dev`) logs from `info`.

| Level | Adds |
|---|---|
| `error` | every rejected or failed call with its codes |
| `warn` | repeats on a version conflict, calls over their objective (`slow call`), retries |
| `info` | every incoming call (HTTP, MCP, WebSocket), every command and query with its outcome and duration, every external request's attempt (status and duration, never its body), the start with the roles and the configuration's hash |
| `debug` | what each unit of work does, by name: the events, timers, notifications and requests |

A log line carries names, outcomes and durations, never a value: a value marked `@sensitive`, a token or a secret never reaches it — the conformance suites of every store fail if a sensitive value of their test model appears in any line at any level. With a trace, a line carries its `trace` and `span`.

## Traces

OpenTelemetry's, exported by OTLP over HTTP. **Off by default** (`sample: 0`). When a call's share is above zero it is recorded: a span per call (the method, the tenant, the app and the screen it came from, the outcome), its `prepare`, its run and its commit; after the commit each consumer's delivery of its unit and each attempt of its external requests, children of the commit. The apps' runtimes send a `traceparent` with every call, so the trace starts in the app; the HTTP transport sends it to the integration service, which sends it back with the system's answer, and a transport over a bus as the CloudEvents attribute `traceparent`. A trace is kept by the head's draw, and always when the call failed or ran over its objective.

## Switching logs and traces at run time

An operator turns detail on where an incident is, without a restart:

```sh
reasonrd telemetry set logs.level=info --tenant lonestar --method Booking.Ride.Book --for 2h --model src --config engine.yaml
reasonrd telemetry set traces.sample=100% --tenant lonestar --for 30m --model src --config engine.yaml
reasonrd telemetry show --model src --config engine.yaml      # the switches and the values in effect
reasonrd telemetry reset --tenant lonestar --model src --config engine.yaml
reasonrd telemetry log --model src --config engine.yaml       # who changed what, when
```

- A switch has a **scope** — the environment, a tenant, a bounded context, a method, or their combinations — and the narrowest wins: a method over a context over a tenant over the environment.
- It is kept in the environment's **main store** and overrides `engine.yaml` for its scope; every process rereads the switches every two seconds, and a restart keeps them.
- A switch that adds detail (a level below `critical`, traces on) set without `--for` **expires in 24 hours**; `--for 0` never.
- The same switches are the **operator API**'s (`GET`, `POST`, `DELETE /_operator/telemetry`) and its MCP tools (`operator.telemetry_show`, `_set`, `_reset`), under the role `operator`; each change is journaled with its author.

## Service levels, alerts and dashboards

A command or a query may declare its objective, `@slo(p99: 10ms)` (p50, p80, p95, p99); the others take `slo.command` and `slo.query`, and `reasonr check --slo` lists them. `slo.availability` is the share of calls that do not fail.

```sh
reasonrd telemetry rules --model src --config engine.yaml > rules.yaml          # the percentiles and the alerts
reasonrd telemetry dashboards --model src --config engine.yaml --out dashboards  # Grafana's
```

The **alerts**: the error budget burning (fast and slow windows), the commands' and queries' percentiles over their objectives, the lags over their limits in seconds, dead letters, failing and late timers, failing external systems, notifications and the bus, failing dependencies and sign-ins, files, the apps' crashes and slow screens, processes down or not ready, memory, CPU, disks and certificates; for the engine kind that keeps the state in memory, its memory limit, its exhaustion forecast over 7 days and 24 hours, the floor after evictions, the eviction interval it needs, the eviction's pause, rehydrations. Each names its [runbook](runbooks.md), which names the switch for its investigation. Routing them is the operator's (Alertmanager's receivers): the framework ships the rules, not a notification service.

The **dashboards**: the environment (failing calls, outcomes, errors, HTTP, lags, dependencies, external requests, timers, notifications, screens, sign-ins, processes), and one per bounded context with its commands', their `prepare`'s and its queries' p50, p80, p95 and p99, outcomes, errors and conflicts, by method; with tenant labels, by tenant too; for the engine kind that keeps the state in memory, the memory.

## The monitoring stack

`reasonr-deploy` places it as the dependency `monitoring` beside an environment whose engine serves metrics or exports traces:

```yaml
dependencies:
  monitoring: {placement: compose, version: "1", hosts: [app1], rules: .deploy/monitoring/rules.yaml,
    dashboards: .deploy/monitoring/dashboards, alerts: deploy/alertmanager.yaml, retention: {metrics: 15d, logs: 7d, traces: 3d}}
```

Prometheus scrapes the engine's processes (in Compose it finds them by their containers' labels), evaluates the rules and sends the alerts to Alertmanager; Grafana shows the dashboards over Prometheus and OpenSearch; the OpenTelemetry collector takes the traces by OTLP (`${connections.monitoring}`) and the processes' logs, and writes both into OpenSearch, an index a day, deleted past their retention. `alerts` is Alertmanager's configuration with the operator's receivers; without it the alerts are only shown.

**On Linux services** each engine process of a host listens for its metrics at the configured port plus its number (`reasonrd serve --metrics-listen`), and Prometheus scrapes each. Every engine host gets an **agent**, an OpenTelemetry collector that reads the engine's units from its own journald and sends them by OTLP to the monitoring's collector: a host's journal is its own. On a PostgreSQL host by autobase, whose overcommit is strict, the monitoring raises `vm.overcommit_ratio` to 80 so its programs start.

### How to check

```sh
curl -s http://<monitoring host>:9090/api/v1/targets | jq '.data.activeTargets[] | {instance: .labels.instance, health}'   # each engine process, up
curl -s 'http://<monitoring host>:9200/_cat/indices/reasonr-*'                                                              # reasonr-logs-*, reasonr-traces-*
systemctl is-active reasonr-monitoring-agent                                                                               # on an engine host
```

A call with `traceparent: 00-<trace id>-<span id>-01` is sampled whatever `sample` says: its spans are in `reasonr-traces-*` under that trace id. Stopping the main store fires `ReasonrNotReady` for every process in Alertmanager.

## Why

- [Metrics for incidents, not for analytics](../07-why/engine.md#metrics-for-incidents-not-for-analytics): one answer to each question.
