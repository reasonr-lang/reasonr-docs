## 18. External systems

1. Requests to external systems are made by the integration service. The engine chooses the protocol, address and format.
2. A request is declared as a static function with parameters.
3. **A request returns nothing** and is sent after commit.
4. An external system answers by **calling a public command** with its own role, like any API client. The role is given in parentheses: `external(matching) Matching`; with it the compiler checks that the system has something to answer with (W1030). If the answering command ends with an error, the external system gets that error.
5. **A request deadline is a model timer.** The optional `timeout` parameter of type `Timer.Id` (or `Timer.Id?`) takes a timer the model has set with `schedule` (§15). The timer time is the delivery deadline, its command is the model's reaction to "no answer came". Once the timer has fired or is deleted (an answer came, the order was cancelled), the engine stops delivering the request. `timeout` is not part of the request body. A request without `timeout` is "fire and forget": the engine retries it up to `integrations.retry.max_elapsed`, then drops it.
6. Complex and long-running algorithms (matching, pricing, scoring) go to separate services and are described as external systems.
7. **The integration service contract** is HTTP and JSON; the engine builds its OpenAPI description from the model (`reasonrd openapi --integrations`, `GET /openapi/integrations.json`). The engine sends `POST {url}/requests/{System}/{request}` with the arguments in canonical JSON (§31.3) and headers: `Authorization: Bearer` with the engine's JWT (ES256; `aud` — the system, `tenant`, `jti` — the idempotency key; public keys — the engine's `GET /.well-known/jwks.json`), `Idempotency-Key` (the same for every attempt), `X-Reasonr-Tenant`, `X-Reasonr-Deadline` (the time of the `timeout` timer), `X-Reasonr-Attempt`. A 2xx response means accepted, and the service carries out the request on its own; any other response is retried with the same key by the `integrations.retry` strategy: while the `timeout` timer is alive, or without a timer up to `max_elapsed`, after which the request is dropped. The system answers with an API command and its own JWT. A service that serves every tenant gets a token with tenant `*` from the IdP (`auth: jwt`, `tenant.any`): the tenant is then taken from `X-Reasonr-Tenant`, and only a token whose roles are all roles of the model's external systems may do so.

```rr fragment
role matching
role payments

external(matching) Matching
  request findDriver(
    orderId Order.Id,
    pickup GeoPoint,
    requestedClass CarClass,
    exclude set<Driver.Id>,
    timeout Timer.Id,
  )

external(payments) Payments
  request charge(paymentId Order.Id, amount Money)
```

```rr fragment
let timer = schedule(at: now + 60s, run: searchTimedOut())
Matching.findDriver(orderId: id, pickup: route.from, requestedClass: carClass, exclude: declinedBy, timeout: timer)
searchStarted(timer: timer)                      # the timer id goes to a field: the answer deletes it
```

8. **Streams** (plan 0065). A system may send text while it works on a request — an LLM's tokens, a job's progress — to the people looking at the record it is for:

   ```rr fragment
   external(llm) Llm
     request complete(run Run.Id, prompt string)
     stream output(runId Run.Id) reads Run.Card
   ```

   - A stream has one parameter, the record's id, and `reads` names a public query of that record's type taking the id alone (E1292). Its text is never a fact: nothing is stored, a subscriber gets the chunks from when it subscribes, and one that falls behind loses chunks. The system's answer command carries the whole text, which the model keeps.
   - The system posts `POST /api/_streams/{System}/{stream}` with its token and `{"key": <the id in canonical JSON>, "text": "…"}`; the engine answers 202 with how many subscribers got it. The integrations contract lists the streams in `x-reasonr-streams`.
   - An app subscribes with `GET /app/{app}/_streams/{System}/{stream}?key=<the id in canonical JSON>`, an event stream of `event: text` with `{"text":"…"}`. The engine admits a subscriber that may call the `reads` query with the key and gets no error from it — the record's access and scopes.
   - A command never sends a stream (E1293): it sends a request, and the system streams its answer.
   - In a layout, `StreamText(source: Llm.output)` on a text field shows the stream while the field is empty, then the field: `answer(StreamText(source: Llm.output))` in a card of the run, the key taken by name from the data or the screen's parameters, as a command's arguments are (E0708 when nothing gives it). The web runtime has it; the phone's does not yet.
   - The engine passes a stream within the process the system posts to: the system posts to the process the apps watch through (a gateway when there is one).

### 18.1. Fakes of external systems

A fake is an implementation of an external system in ReasonR for acceptance tests. It behaves like an entity: it has fields, events and commands, and instead of an external API — implementations of the system's requests.

1. A fake is declared as `fake <System>` in `*.fake.rr` files of the base module and is built only into the test program (`reasonrd test`, `reasonrd --test`); the production build and the schema for `--against` do not see it (E1204, E1205).
2. A system has one fake, and the system has a role: `external(role) System` (E1206). The fake calls model commands with that role.
3. There is one fake instance per tenant, without an `id`. Until the fake's first event (as with an entity) it does not exist: requests to the system are only recorded, and the test calls the answers itself. A public command of the fake creates it.
4. Only a test calls the fake's public commands, without `as`: `Matching.Setup(freeDrivers: [d1])` (E1210). Fields change through events, as an entity's do.
5. A `request` in a fake repeats the parameters of the system's request without `timeout`; its body is like a command's (E1207). A request without an implementation is only recorded.
6. A fake sees the request arguments, its own fields and `now`, and sets timers with `schedule`; a query of the fake sees its arguments and the fake's fields (a surge the test set up). `[x].Command(…)` in a fake is a call of a public model command through the API with the system's role: the compiler checks access (E1208); it runs after the fake's unit of work commits. Reading entities and projections, `?.`, model queries, external requests, projections, `forget`, `id` and `@sensitive` are not available in a fake (E1209).

```rr from=compiler:examples/taxi/src/contexts/Dispatch/matching.fake.rr
# taxi/contexts/Dispatch/matching.fake.rr

fake Matching
  drivers list<Driver.Id>
  silent bool

  ## Drivers the matching service offers, in order
  command Setup(freeDrivers list<Driver.Id>)
    configured(freeDrivers: freeDrivers)

  ## The matching service stops answering
  command GoSilent()
    silenced()

  event configured(freeDrivers list<Driver.Id>)
    drivers = freeDrivers

  event silenced()
    silent = true

  request findDriver(tripId Trip.Id, pickup GeoPoint, requestedClass CarClass, exclude set<Driver.Id>)
    if silent
      return
    for d in drivers
      if d !in exclude
        [tripId].DriverFound(driverId: d)
        return
    [tripId].NoDriverFound()
```

```rr from=compiler:examples/taxi/src/contexts/Ordering/payments.fake.rr
# taxi/contexts/Ordering/payments.fake.rr

fake Payments
  limit decimal

  ## Payments up to limitAmount pass, larger ones are declined
  command Setup(limitAmount decimal)
    configured(limitAmount: limitAmount)

  event configured(limitAmount decimal)
    limit = limitAmount

  request charge(paymentId Order.Id, amount Money)
    if amount.amount > limit
      [paymentId].PaymentDeclined(reason: "limit exceeded")
      return
    schedule(at: now + 5s, run: capture(paymentId: paymentId))

  command capture(paymentId Order.Id)
    [paymentId].PaymentCaptured(transactionId: "tx-" + string(paymentId))
```
