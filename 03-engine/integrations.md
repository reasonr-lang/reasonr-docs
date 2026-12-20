# Integrations

The model declares its [external systems](../02-language/external-systems.md); the **integration service** implements them, usually one service the integrators write for all the systems of a model. The engine sends it the model's requests after commit and asks it the model's queries; the service answers requests with API commands. RFC [§18](../06-specification/rfc/18-external-systems.md#18-external-systems).

```yaml
integrations:
  workers: 64                       # concurrent sends, shared by every tenant and system
  retry: { initial: 1s, multiplier: 2, max_interval: 1m, max_elapsed: 1h }
  auth: { key_env: REASONR_INTEGRATIONS_KEY, kid: "2026-10" }   # the engine's signing key: EC P-256, PKCS #8 PEM
  default: { type: http, url: http://integrations:8090, timeout: 10s }
  Payments: { type: kafka, brokers: [kafka:9092], topic: "reasonr.request.{system}" }
```

`auth` signs the engine's tokens: `key_env` or `key_file`, its `kid`, the `issuer` (`reasonr` by default), and `also`, the previous keys still published in the engine's JWKS while a new one rolls out (`also: [{ key_file: old.pem, kid: "2026-04" }]`). `default` is the transport of every system without its own; a system may have its own (`http`, `kafka`, or `push`: the request as a [push notification](interface.md#push-notifications) to a browser or a phone). In test mode `{ type: fake }` runs the model's fakes ([below](#fakes-on-a-test-server)).

## The contract

`reasonrd openapi --integrations src` prints the service's OpenAPI description, and the engine serves it at `/openapi/integrations.json`. It lists each request and query with its arguments, and the commands each system's role may answer with.

### Requests

`POST {url}/requests/{System}/{request}`: the body is the arguments in canonical JSON (or the transport's `codec`), without `timeout`. The headers:

| Header | Value |
|---|---|
| `Authorization` | `Bearer` and the engine's JWT: ES256; `iss` `reasonr` (or `auth.issuer`); `aud` the system; `tenant`; `jti` the idempotency key; five minutes' life. The keys: the engine's `GET /.well-known/jwks.json` |
| `Idempotency-Key` | the same on every attempt: the service drops repeats by it |
| `X-Reasonr-Tenant` | the tenant |
| `X-Reasonr-Deadline` | the time of the request's `timeout` timer; absent without one |
| `X-Reasonr-Attempt` | the attempt's number, from 1 |

**Delivery.** The engine writes a request in the unit of work's transaction, and the `dispatch` role sends the requests in parallel, each with its own attempts:

- a 2xx answer delivers it, and the service then does the work on its own;
- any other answer, or a network error, is retried with the same key by `retry`: while the request's `timeout` timer lives, or, without one, until `max_elapsed` after commit, when it is dropped with a warning;
- the order of requests is not kept, and after a fault a delivered request may come again.

**The service must answer fast:** accept (2xx) and work on its own. A transport's `timeout` bounds one attempt, and the sends are shared by every system: a service that hangs holds a send for the whole timeout, and with enough traffic takes every worker. A quick refusal (503, a refused connection) disturbs no one.

### Queries

`POST {url}/queries/{System}/{query}` with the arguments, answered at once with the result. The deadline is two seconds; a timeout, a non-2xx answer or a result of the wrong type is the model's `unavailable(system)` error. `@cache(duration)` keeps answers per tenant and arguments in the engine's process.

### Answers

The system answers a request by calling an API command as its role, `command(payments) Paid()`, with its own credentials:

- **with the authentication module,** the service signs in as the service account `system-<role>` of each tenant's realm (client credentials), and the engine takes it as a machine with that role ([sign-in](sign-in.md#machines));
- **with a token the identity provider issues for every tenant** (`auth: jwt`, `tenant: { claim: tid, any: "*" }`), the tenant comes from `X-Reasonr-Tenant`, and such a token may carry only roles of the model's external systems.

If the answering command fails, the service gets its errors, as any client.

## Metrics

`reasonr_requests_total{system, outcome}` (`delivered`, `retry`, `expired`, `forgotten`, `dropped`) and `reasonr_request_delivery_seconds{system}`, from commit to delivery.

## Developing a service

- `reasonrd dev --integrations Payments=http://localhost:8090 src` runs the model in test mode with that system on the service and the others on their fakes, so a service is debugged against the real model.
- A service's tests start `reasonrd` on the model with the service, as the pilot's integrations do: a scenario books a ride, the service's stub of the map answers, the test checks the fare.
- The model's fake is the service's specification: what it answers when, written by the product engineer.

## Fakes on a test server

In test mode `integrations: { default: { type: fake } }` runs the model's fakes in ordinary tenants too (C0010 elsewhere), to try scenarios by hand. `delay: 50ms..200ms` makes a fake answer after a pause in the range, as the real system would, for a load test (compiler plan 0052). A fake is set up through the test API, `POST /_test/{tenant}/fakes/Matching/Setup`. Until it exists, requests are only logged.

## Why

- [Requests after commit, answers as commands](../07-why/integrations.md#requests-after-commit-answers-as-commands).
- [A request's deadline is a model timer](../07-why/integrations.md#a-requests-deadline-is-a-model-timer): the model decides what no answer means.
