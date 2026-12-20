# Runbooks

What to do when an alert of the engine fires. Each alert's `runbook_url` points at its section here; each section says what the alert means, where to look, the switch that shows the cause, and what usually fixes it. The alerts, the metrics they read and the dashboards are on the [observability](observability.md) page.

A switch turns on detail for one tenant or one method, for a while, in every process within seconds, without a restart:

```sh
reasonrd telemetry set logs.level=info traces.sample=100% --tenant <tenant> --method <Context.Type.Method> --for 30m --model src --config engine.yaml
reasonrd telemetry show --model src --config engine.yaml
reasonrd telemetry reset --tenant <tenant> --method <Context.Type.Method> --model src --config engine.yaml
```

The same switches are the operator API's (`/_operator/telemetry`) and its MCP tools (`operator.telemetry_set`), under the role `operator`. Logs and traces then appear in OpenSearch, beside the metrics in Grafana.

## Error budget

**ReasonrErrorBudgetBurn**: calls fail (`failed`, `unavailable`, `conflict`) faster than the availability objective (`slo.availability`, 99.9% by default) allows. The critical one burns the month's budget in two days, the warning in five.

- **Look:** the *Environment* dashboard's *Calls that fail* and *Errors by code*; the context's dashboard for the methods.
- **Switch:** `logs.level=error` for the environment shows each failed call with its code; then `info` and traces for the method that fails most.
- **Usual causes:** a dependency unavailable (see [Dependency](#dependency)), contention on one record (conflicts), a fault of the engine (see [Internal errors](#internal-errors)), a release that broke a call.
- **Do:** fix the cause; roll back a release that brought it.

## Availability

**ReasonrAvailability**: more than 1% of the HTTP requests answer 5xx.

- **Look:** *HTTP by route and code*. A 503 is a store unavailable for now (the apps repeat it), a 500 a fault with an incident id in the log.
- **Switch:** none needed: a 500 is logged at `critical` with its incident id.
- **Do:** as for the [error budget](#error-budget).

## Internal errors

**ReasonrInternalErrors**: the engine failed a call by its own fault (`reasonr_errors_total{code=~"internal.*"}`).

- **Look:** the log at `critical`, `execution fault`, its `incident` and `method`.
- **Do:** report it with the incident's log line; the call's trace (switch traces on for the method) shows the step.

## Errors

The *Errors by code* panels: the model's errors by `Type.name` with the method that raised them, the engine's (`conflict`, `forbidden`, `invalidArgument`, `unavailable`, `timeout`) and the internal ones. A rise of one model error after a release is usually a changed rule; a rise of `forbidden` a changed access or a sign-in problem (see [Access](#access)).

## Command slow

**ReasonrCommandSlow**: a command's percentile is over its objective — its `@slo`, else the environment's `slo.command`.

- **Look:** the context's dashboard: the command's p50–p99, its `prepare` apart, its version conflicts; *Dependencies p99*.
- **Switch:** `traces.sample=100%` for the method: each slow call's trace is kept anyway once tracing is on, and shows whether the time goes to `prepare`, the run or the commit.
- **Usual causes:** contention on one record (conflicts rise: spread the writes, a counter by increments); a slow store (see [Dependency](#dependency)); a `prepare` waiting on an external query.

## Query slow

**ReasonrQuerySlow**: a query's percentile is over its objective (`@slo`, else `slo.query`).

- **Look:** the query's p50–p99; `reasonrd check --plans` for the index it uses.
- **Switch:** traces for the method.
- **Usual causes:** a search no index covers (W1240), a page too large, an analytics store behind (see [Lag](#lag)).

## Lag

**ReasonrLag**: the oldest item a queue has not handled is older than its limit — the effect stream's consumers (60 s), asynchronous projections (30 s), the analytics (5 min), timers (60 s), external requests (5 min), notifications (30 s). **ReasonrConsumerFailing**: a consumer keeps failing its deliveries.

- **Look:** *Lags*, by queue and consumer; the consumer's failures; the log at `warn` (`dispatcher: delivery fault`).
- **Switch:** `logs.level=warn` for the environment.
- **Usual causes:** a consumer failing on one unit (then it becomes a dead letter), the `dispatch` role not running, a slow projection store.

## Dead letters

**ReasonrDeadLetters**: a consumer buried a unit of work it could not deliver.

- **Look:** the log line `dispatcher: dead letter` (consumer, position, reason).
- **Do:** fix the cause, then deliver them again: `reasonrd dispatch retry --config engine.yaml --model src [--consumer c]` ([operations](operations.md#timers-and-dead-letters)).

## Outbox growing

The outbox is trimmed once every consumer has processed a unit (`reasonr_outbox_trimmed_total`). Nothing trimmed while units commit means a consumer is stuck: see [Lag](#lag).

## Timers

**ReasonrTimersFailing**: a timer's command failed, died after its attempts, or was dropped because the subject of its personal argument was forgotten. **ReasonrTimersLate**: timers fire more than a minute late (p99).

- **Look:** *Timers by outcome*; the log at `error` (`timer dead`).
- **Usual causes:** the `timers` role not running or overloaded (late), a command that fails on its data (dead).

## External system

**ReasonrRequestsFailing**: more than 10% of the attempts to an external system are retried or dropped.

- **Look:** *External requests by outcome* and *p99*; the integration service's own logs.
- **Switch:** `logs.level=info` for the request's method (`System.request`): each attempt with its status and duration; traces follow the request into the service and its answer.
- **Do:** the system or the integration service is down or refuses the engine's token; requests wait and are retried (`integrations.retry`).

## Notifications

**ReasonrNotificationsFailing**: notifications fail to reach their subscribers on a channel. In the app a failure is a closed connection; a rise after an update is the apps reconnecting.

## Bus

**ReasonrBusFailing**: the bus fails or drops messages of a topic. Events are retried until published; notifications on the bus are best effort and dropped. Check the broker, the topics (`reasonrd topics`) and the engine's credentials.

## Dependency

**ReasonrDependencyFailing**: a store, the analytics store or the file store fails its calls (conflicts and missing rows are not failures).

- **Look:** *Dependency errors* and *Dependencies p99* by dependency and operation; the store's own monitoring.
- **Usual causes:** a failover in progress (seconds), the store full or out of connections, credentials expired.

## Access

**ReasonrSignInsFailing**: more than half of the sign-ins of a method fail (the identity provider's, phone codes, tokens, machines' keys). A surge of `refused` sessions after an update is a changed access rule.

- **Look:** *Sign-ins by outcome*; the identity provider.
- **Usual causes:** the provider down, its keys rotated, a clock skew, an SMS provider failing.

## Files

**ReasonrFilesFailing**: uploads or downloads fail. Check the file store (S3) and its credentials; a surge of large uploads shows in *reasonr_file_bytes*.

## Screens

**ReasonrAppCrashes**: an app crashed on a screen. **ReasonrScreenSlow**: a screen takes over 3 s to its first data (p95). The apps count them themselves and send them in batches, never with a value a user entered.

- **Look:** *Screens* panels by app and screen; the screen's queries' p99.
- **Do:** a crash after a release of the app is the app's; a slow screen is usually one of its queries (see [Query slow](#query-slow)).

## Live queries

`reasonr_query_live_subscribers`: a surge of live screens multiplies the reruns on every change. The engine caps them per tenant (`ingress[].live.max`) and moves the rest to polling.

## Process

**ReasonrDown**, **ReasonrNotReady**: a process is down or not ready (its kind not caught up, its store unreachable). **ReasonrMemoryHigh**: the Go heap over 80% of its limit. **ReasonrCPUSaturated**: a whole CPU for 15 minutes.

- **Look:** *Processes*; the log at `critical` and `fatal` (on by default).
- **Do:** restart a stuck process; give memory or CPU; a leak of goroutines shows in *Goroutines*.

## Memory

The engine kind that keeps the state in memory. **ReasonrStateMemoryHigh**: the state takes over 80% of the memory limit. **ReasonrMemoryForecast**: at the last day's growth the memory runs out within 7 days (warning) or 24 hours (critical). **ReasonrMemoryFloor**: what stays after each eviction (the hot set) reaches the limit within 7 days — eviction no longer helps: grow or split the shard (a tenant's move, a bounded context's move). **ReasonrMemoryPeak**: before an eviction the memory is over 95% of the limit. **ReasonrEvictionInterval**: `evict.every` is longer than the interval that keeps the peak under 80% of the limit: shorten it or set `evict.memory`. **ReasonrEvictionPause**: an eviction stops the commands longer than their objective (p99): lower `evict.budget`, so that it goes in batches. **ReasonrRehydrations**: over 10% of the evicted rows come back before the next eviction — it evicts too often. **ReasonrEvictionFailed**: an eviction was not written. **ReasonrMemoryDrift**: the Go heap drifted from the accounted bytes by over half — the forecasts are off.

- **Look:** the *Memory* dashboard: the state by bounded context and aggregate, the accounted bytes and the limit with the forecast, the floor and the peak, the intervals, the pauses, the misses and rehydrations, the bytes per row.

## Disk

**ReasonrDiskFull**: a file system has under 10% of its space or inodes (from the node exporter). The stores', the logs' and the monitoring's own volumes fill first: shorten a retention (`dependencies.monitoring.retention`) or grow the disk.

## Certificates

**ReasonrCertificateExpiring**: a certificate expires in under 14 days (from the blackbox exporter). Renew it; cert-manager renews the operators' own.

## Retire API version

`reasonr_api_calls_total` by method and client version: a version no client calls any more can be removed from the contract ([the API contract](api-contract.md)).
