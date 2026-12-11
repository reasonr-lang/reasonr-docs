# External systems

What the model cannot do itself, another system does: charging a card, finding a route, matching a driver, sending a text. The model declares each system as an **external** with its **requests** (fire after commit, the answer comes back as a command) and its **queries** (asked synchronously, for reading). An integration service implements them; in tests, a **fake** written in ReasonR stands for each. RFC [§18](../06-specification/rfc/18-external-systems.md#18-external-systems), [§15.6](../06-specification/rfc/15-timers.md#156-external-queries).

```rr
role dispatcher
role payments

external(payments) Payments
  request charge(rideId Ride.Id, amount decimal, timeout Timer.Id)

enum PayStatus
  unpaid
  charging
  paid
  declined
  failed

aggregate Ride
  id uuid
  pay PayStatus
  chargeTimer Timer.Id?

  command(dispatcher) Charge(amount decimal)
    let t = schedule(at: now + 2m, run: chargeTimedOut())
    Payments.charge(rideId: id, amount: amount, timeout: t)
    charging(timer: t)

  command(payments) Paid()
    cancel(chargeTimer)
    settled(status: paid)

  command(payments) Declined(reason string)
    cancel(chargeTimer)
    settled(status: declined)

  command chargeTimedOut()
    if pay == charging
      settled(status: failed)

  event charging(timer Timer.Id)
    pay = charging
    chargeTimer = timer

  event settled(status PayStatus)
    pay = status
    chargeTimer = none

  query(dispatcher) Payment(rideId Ride.Id) PayCard
    return PayCard(pay: [rideId]?.pay ?? unpaid)

value PayCard
  pay PayStatus
```

## Requests

1. **A request returns nothing and leaves after commit.** It is sent only if the call that sent it committed, so no system hears of something that did not happen.
2. **The system answers with a public command** of its role, as any API client: `external(payments) Payments` answers with `command(payments) Paid()`. The compiler warns when the role has nothing to answer with (W1030). If the answering command fails, the system gets the errors.
3. **A deadline is a model timer.** The optional `timeout Timer.Id` parameter takes a timer the model set; its command is the reaction to no answer. Once the timer fires or is cancelled (the answer came, the ride was cancelled), the engine stops delivering the request. A request without `timeout` is fire and forget: retried up to `integrations.retry.max_elapsed`, then dropped.
4. **Heavy and long work goes outside:** matching, pricing, scoring, routing.

So a process that needs an answer is two commands, the request and the answer, with a timer between them, as `Charge`, `Paid`, `Declined` and `chargeTimedOut` above.

## External queries

A system may also answer **queries**, which the engine calls synchronously:

```rr continue
# file: geocoder.rr
role geocoder

value Place
  label string

external(geocoder) Geocoder
  @cache(1h)
  query suggest(text string) list<Place>

aggregate Booking
  id uuid
  pickup string

  command(dispatcher) Book(address string)
    prepare
      let found list<Place> = Geocoder.suggest(text: address)
    booked(at: found.first?.label ?? address)

  event booked(at string)
    pickup = at
```

1. **Where.** From queries and [`prepare`](prepare.md), never from a command's body, a reaction, a rule or an event (E0303).
2. **The call** has a deadline of two seconds. A timeout, a failure or an answer of the wrong type is the error `unavailable(system)`, raised by the calling query.
3. **`@cache(duration)`** keeps an answer per tenant and arguments in the engine's process.
4. **In layouts**, a primitive's query parameter may bind one: `address(SuggestInput(suggest: Geocoder.suggest(text: text), key: label))`. The app's API answers it only for a binding of the caller's screen.

## Fakes

A **fake** implements a system in ReasonR, for tests and demos. It is declared in a `*.fake.rr` file and built only into the test program:

```rr continue
# file: payments.fake.rr
fake Payments
  limit decimal

  ## Charges up to limitAmount pass, larger ones are declined
  command Setup(limitAmount decimal)
    configured(limitAmount: limitAmount)

  event configured(limitAmount decimal)
    limit = limitAmount

  request charge(rideId Ride.Id, amount decimal)
    if amount > limit
      [rideId].Declined(reason: "limit exceeded")
      return
    [rideId].Paid()
```

1. A system has one fake, and one instance per tenant, with no `id`. Like an entity, it does not exist until its first event: until then requests are only recorded, and a test calls the answers itself.
2. **Only a test** calls its public commands, without `.as`: `Payments.Setup(limitAmount: 100)` (E1210).
3. **A request's body** repeats the request's parameters without `timeout` and runs like a command's (E1207); a request with no body is only recorded.
4. A fake sees the request's arguments, its own fields and `now`, and sets timers. `[rideId].Paid()` calls the model's public command as the system's role, checked by the compiler (E1208), after the fake's unit of work commits. A fake does not read the model's entities or projections (E1209): it knows what the real system would.
5. A fake's `query` reads its arguments and fields, which the test's setup commands set.

```rr continue test
# file: ride.test.rr
let r1 = new Ride.Id

test "A charge within the limit is paid"
  given
    Payments.Setup(limitAmount: 100)
  when
    [r1].Charge(amount: 40).as(dispatcher)
  then
    request(Payments.charge(rideId: r1, amount: 40))
    Ride.Payment(rideId: r1).as(dispatcher).matches(pay: paid)

test "A charge nobody answers fails after two minutes"
  given
    [r1].Charge(amount: 40).as(dispatcher)
  when
    clock(+2m)
  then
    Ride.Payment(rideId: r1).as(dispatcher).matches(pay: failed)
```

The second test sets up no fake, so the request is only recorded and nobody answers.

`reasonrd dev --integrations Payments=http://localhost:8090` runs one system on its real integration service and the others on their fakes; `reasonr build` with `Real` systems does the same for a test program.

## The integration contract

The integration service is HTTP and JSON. `reasonrd openapi --integrations src` prints its OpenAPI description, and the engine serves it at `/openapi/integrations.json`.

- **A request** is `POST {url}/requests/{System}/{request}` with the arguments in canonical JSON, and the headers `Authorization: Bearer` (the engine's JWT: `aud` the system, `tenant`, `jti` the idempotency key; the keys at the engine's `/.well-known/jwks.json`), `Idempotency-Key` (the same on every attempt), `X-Reasonr-Tenant`, `X-Reasonr-Deadline` (the timeout's time) and `X-Reasonr-Attempt`. A 2xx answer means accepted, and the service then does the work on its own; anything else is retried with the same key while the timeout lives.
- **A query** is `POST {url}/queries/{System}/{query}` with the arguments, answered at once with the result.
- **The answer** to a request is an API command, called with the system's own credentials: a service account with the system's role.

[The engine's integrations](../03-engine/README.md) cover the transports, the retries and the service accounts.

## Why

- [Requests after commit, answers as commands](../07-why/integrations.md#requests-after-commit-answers-as-commands): no system hears of a change that did not happen.
- [Fakes in the language](../07-why/integrations.md#fakes-in-the-language): tests that run without the systems, and a contract the integrators read.

## In the guide

For product engineers, by task: [3.3. Waiting for another system](../08-guide/3-time/3-waiting-for-others.md), [6.2. Other systems](../08-guide/6-outside/2-external-systems.md), [6.3. Testing without the real system: fakes](../08-guide/6-outside/3-fakes.md), [6.4. Asking another system before acting](../08-guide/6-outside/4-external-queries.md).
