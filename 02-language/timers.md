# Timers

A **timer** runs a command of an entity later: an offer expires in twenty seconds, a reminder goes out an hour before pickup, a search gives up after a minute. Timers replace scheduled jobs: the deferred work is a command of the entity it concerns, with its rules and its unit of work. RFC [§15](../06-specification/rfc/15-timers.md#15-timers).

```rr
role dispatcher

value OfferCard
  open bool

aggregate Offer
  id uuid
  open bool
  expiry Timer.Id?

  @create
  command(dispatcher) Make()
    let t = schedule(at: now + 20s, run: expire())
    made(timer: t)

  command(dispatcher) Withdraw()
    cancel(expiry)
    closed()

  command expire()
    if open
      closed()

  event made(timer Timer.Id)
    open = true
    expiry = timer

  event closed()
    open = false
    expiry = none

  query(dispatcher) Card(offerId Offer.Id) OfferCard
    return OfferCard(open: [offerId]?.open ?? false)
```

## The rules

1. **`schedule(at: instant, run: command(…))`** sets a timer to run a command of the current entity, public or private, with its arguments. It is the one built-in command that returns a value: the timer's `Timer.Id`.
2. **Keep the identifier** in a field, through an event, if the timer may need cancelling.
3. **`cancel(timer)`** deletes it. Cancelling a timer that fired, was cancelled already, or is `none` does nothing.
4. An entity may have any number of timers.
5. **A timer's command checks the state** when it runs, as `expire()` checks `open`: the world may have changed since.

A timer also sets an **external request's deadline**: passed as its `timeout Timer.Id` parameter, it is the reaction to no answer, and cancelling it (the answer came) stops the request's retries ([external systems](external-systems.md)).

A [state machine's](state-machines.md) `timeout(state, …)` sets and cancels timers by itself, with no identifiers kept by hand: prefer it for timers tied to a state.

## In tests

`clock(+20s)` moves a test's clock, and the timers due run in order:

```rr continue test
# file: offer.test.rr
let o1 = new Offer.Id

test "An offer nobody withdraws expires"
  given
    [o1].Make().as(dispatcher)
  when
    clock(+20s)
  then
    Offer.Card(offerId: o1).as(dispatcher).matches(open: false)
```

## How the engine runs it

The timer is stored with the unit of work that set it, so it exists only if that call committed. When it is due, a timer worker of the engine runs its command as the system, in a unit of work of its own; a failed run retries, and a run that keeps failing goes to the timers' dead letters (`reasonrd timers`). Timers survive restarts, and an engine with several instances runs each once.

## Why

- [Timers instead of jobs](../07-why/model.md#timers-instead-of-jobs): deferred work as a command of its entity.

## In the guide

For product engineers, by task: [3.1. Later: timers](../08-guide/3-time/1-timers.md).
