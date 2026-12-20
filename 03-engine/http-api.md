# The HTTP API

The engine serves every model with an HTTP API generated from it: a public command is a `POST`, a public query a `GET`, and notifications come over a WebSocket. It needs no code, and its OpenAPI description is generated too. Outside test mode only the [published](api-contract.md) methods are open. RFC [§31.3](../06-specification/rfc/31-the-default-engine-implementation.md#313-http-api-generated).

| Method | Path | What |
|---|---|---|
| `POST` | `/api/{Type}/{id}/{Command}` | a public command on an entity; `/api/{Type}/{Command}` for a [create command](../02-language/aggregates.md#identifiers) |
| `GET` | `/api/{Type}/{Query}?…` | a public query |
| `GET` | `/api/ws` | a WebSocket: the caller's notifications from others |
| `GET` | `/api/poll?cursor=…&wait=30s` | the same by long polling, when enabled |
| `POST` | `/api/files?name=…` | uploads a file |
| `GET` | `/openapi.json` | the OpenAPI description, for the caller's tenant's model |
| `GET` | `/healthz`, `/readyz`, `/metrics` | health, readiness, metrics |

A type in a bounded context is named in full: `/api/Ordering.Order/{id}/Cancel`. The tenant comes from the caller's credentials ([sign-in](sign-in.md)).

## Commands

```http
POST /api/Order/0192b6c1-…/Cancel
Authorization: Bearer <token>
Idempotency-Key: 7f1c…
Content-Type: application/json

{ "reason": "changed my mind" }
```

| Outcome | Code | Body |
|---|---|---|
| accepted | 200 | `{"status": "accepted", "position": "1043", "id": "…", "notifications": [ … ]}` |
| business errors | 422 | `{"status": "rejected", "errors": [ {"name": "cannotCancel", "args": {"currentStatus": "paid"}} ]}` |
| `forbidden` | 403 | the same, the error `forbidden` |
| `invalidArgument` | 400 | the same; `args.path` names the argument |
| no credentials | 401 | |
| no type, method or route | 404 | |
| an asynchronous projection has not caught up with `after` | 503 and `Retry-After` | the error `notReady` |
| a store or a broker does not answer within `limits.call_timeout` (15 s an attempt) or is down | 503 and `Retry-After` | the error `unavailable`: the apps repeat it |
| a fault | 500 | `{"status": "failed", "error": "internalError", "incident": "<id>"}` |

A command returns no data. Its answer carries the notifications to its initiator, and `id` for a create command.

**Retries.** A command with an `Idempotency-Key` keeps its answer for a day (`limits.idempotency_ttl`): a retry with the same key gets the same answer, and the command does not run again. A client retries a timed-out command with its key, safely.

## Queries

`GET /api/Ride/Board?withStatus=booked&size=20` answers the query's value as JSON. Arguments are query parameters; a value argument is its JSON. A page request is `size` and `cursor` (or `number`).

**Reading your own writes.** A command's answer has its `position`. A query with `after=<position>` answers once the asynchronous projections it reads have applied that position, waiting up to `limits.consistency_wait` (2 s), then 503 `notReady`. Entities and synchronous projections need no `after`: they are current at commit.

**Reports.** A query of an [aggregate search](../02-language/reports.md) answers as any query, its page computed over the rows of the events. One that returns `stream<V>` answers every group as the store reads them: NDJSON by default, CSV or XLSX with `?format=csv|xlsx` or the `Accept` header, a chunk at a time — a slow client slows the store's reading, the engine's memory stays flat. A report past `limits.analytics_page` (a stream: `analytics_stream`) answers 422 `tooHeavy`. The device's zone comes in the `Reasonr-Zone` header: the queries' `callerZone`, UTC without it.

**Live queries.** `GET` with `Accept: text/event-stream` streams the query's result as server-sent events, `event: result` and `event: error`. The engine reruns the query when a committed change, on any instance, touches a type it reads, and sends the result when it differs. Subscribers of one query with the same arguments and caller share a rerun, gathered for `ingress[].live.debounce` (100 ms); beyond `live.max` shared queries a tenant (1000), a subscription reruns every `live.poll` (5 s). Delivery is at most once, and a reconnecting client gets the current result. With `?diffs=rows`, a query of a page or a list of rows sends its first result whole and then `event: patch` — `{"key":"rideId","upsert":[…],"remove":[…],"order":[…],"next":…}`: the rows that are new or changed, the ids of those that left, the order only when a row moved, a page's next cursor only when it changed. The web client's `api.live` applies them.

## Notifications

Notifications to a command's initiator come in its answer. Those to other actors or to a role come over `/api/ws`, or `/api/poll` with `notifications.delivery: [longpoll]`, as `{"name": …, "args": {…}}`. Long polling keeps an actor's last hundred notifications for a minute. Between instances they travel over the notification hub (`notifications.hub`: `postgres` LISTEN/NOTIFY, `kafka` — one topic every instance reads, or `memory` for one process). A browser's WebSocket carries its credentials in the subprotocol (`reasonr`, `bearer.<token>`).

## Canonical JSON

One format in the API, in the stored state, the outbox, the bus and the logs:

| Type | JSON | Example |
|---|---|---|
| `int`, `float` | a number | `42`, `55.75` |
| `bigint`, a `sequence` id | a string (JavaScript's numbers stop at 2⁵³); a number is accepted on input | `"9007199254740993"` |
| `decimal` | a string | `"190.50"` |
| `string`, `bool`, `uuid` | as is | |
| `bytes` | base64 | |
| `date`, `time`, `timestamp` | a date, a time of day, RFC 3339 in UTC | `"2026-10-04"`, `"15:04:05"`, `"2026-10-04T12:00:00Z"` |
| `duration` | the largest whole unit; a composite is accepted on input | `"90s"`, `"90m"`; `"1h30m"` |
| an enumeration | the value's name | `"searching"` |
| a value, a composite id | an object | |
| `none` | `null`; a missing argument is `none` or the default | |
| `list`, `set` | an array | |
| `map` | an object with string, enumeration or string-id keys, else an array of pairs | |
| `page<T>` | `{"items": […], "next": "cursor"}` | |
| `file` | `{"id", "name", "media", "size", "url"}` | |

`ingress[].codecs` adds other formats (a codec plugin, such as MessagePack): arguments by `Content-Type`, answers by `Accept`; JSON is always there.

## Acting as someone

A caller with a role of `impersonation.roles` adds `X-Reasonr-Act-As: Type:id` to a request, and it runs as that actor, in the caller's tenant and **without the caller's roles**, so acting never gives more than that person has. The engine logs every command made this way with who made it. See [sign-in](sign-in.md#acting-as-someone).

## The ingress's settings

| `ingress[]` (`type: http`) | |
|---|---|
| `listen` | the address, `:8080` by default |
| `drain` | how long a stopping process answers `/readyz` with 503 while it still serves, so that a balancer takes it out first: `5s` by default, none in test mode |
| `codec`, `codecs` | the default codec and the others accepted |
| `log` | `requests: true` logs every request |
| `mcp` | the [MCP](mcp.md) server at `/mcp` |
| `assistant` | the apps' assistant at `/assistant`: `model`, `url`, `keyEnv`, `instructions`, `instructionsURL`, `lang`, `monthlyTokens` ([training](../04-tools/training.md#the-assistant)) |
| `live` | `debounce`, `max`, `poll` of live queries |
| `ui` | the apps ([the interface](interface.md)) |

## OpenAPI

`/openapi.json` describes what the caller's tenant's model publishes, with the `##` comments as descriptions. `reasonr api openapi` prints the same from the sources, for a released version too.

## Why

- [Commands answer only accepted or rejected](../07-why/model.md#commands-return-nothing): reading is queries'.
- [Idempotency keys and positions](../07-why/engine.md#idempotency-keys-and-positions): safe retries and read-your-writes without distributed transactions.
