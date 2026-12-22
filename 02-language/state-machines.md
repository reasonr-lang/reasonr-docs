# State machines

Most entities have a life cycle: a ride is booked, assigned, under way, done or cancelled. A **state machine** declares it on an enumeration field: which states lead to which, which commands run in which states, and what happens on a timeout. The compiler and the engine then keep the entity to that diagram, and `reasonr states` draws it. RFC [§15.1](../06-specification/rfc/15-timers.md#151-state-machines).

```rr
role admin
role driver

enum JobStatus
  searching
  offered
  assigned
  confirmed
  done
  cancelled

aggregate Job
  id uuid
  status JobStatus
  pickupAt timestamp
  reminders int

  machine(status, [
    searching: [offered, assigned, cancelled],
    offered: [searching, assigned, cancelled],
    assigned: [confirmed, searching, cancelled],
    confirmed: [done, cancelled],
  ])
  group(open, [searching, offered])
  timeout(offered, after: 31s, go: searching)
  timeout(assigned, at: pickupAt - 15m, run: remind())

  on enter(assigned)
    reminded()

  @when(open)
  command(admin) Offer()
    offered()

  @when(offered)
  command(driver) Accept()
    accepted()

  @when(assigned)
  command(driver) Confirm()
    confirmed()

  @when(confirmed)
  command(admin) Finish()
    finished()

  @when(searching, offered, assigned, confirmed)
  command(admin) Cancel()
    cancelled()

  command remind()
    reminded()

  event offered()
    status = offered

  event accepted()
    status = assigned

  event confirmed()
    status = confirmed

  event finished()
    status = done

  event cancelled()
    status = cancelled

  event reminded()
    reminders = reminders + 1
```

## The declarations

- **`machine(field, transitions)`**: a map from a state to the states it may go to. A state that is no key is final. A type may have several machines, one per enumeration field: a ride's life and its payment. `start: [states]` after the map names the states a record may be created in.
- **A transition** is the field's change a command makes: its state at the end of the command against the state the machine last saw. A change the map does not allow is the error `wrongTransition(machine, from, next)`, and the call changes nothing.
- **`@when(states)`** runs a command only in those states; in another the call is `wrongState(machine, current)` before the body runs. `@when(booked, assigned)` lists one machine's states, `@when(status: confirmed, payment: authorized)` several machines'. A record that does not exist is in no state: the call is `notFound`, so a guarded command never makes a record — approving a vehicle no one added does not add it. The check is the language's: coverage asks no test for it.
- **`timeout(state, when, what)`**: entering the state sets a timer, leaving it cancels it, so no timer identifier is kept by hand.
  - when: `after: duration` from entering, `at: timestamp` computed from the fields, `every: duration` while in the state;
  - what: `run: command(…)`, a command of the type, or `go: state`, a transition by the built-in event `<field>TimedOut(from, next)`.
- **`on enter(state)`, `on leave(state)`**: reactions that run after the command that made the transition. They may raise events, call commands, notify, send requests and set timers.
- **`group(name, [states])`** names a set of states, usable wherever a state is.

## Which command ends a transition

A transition is checked at the end of a command called from outside the type: by a client, a timer, a fan-out, a reaction or another record. A private command that only the type's own commands call by name is part of its caller's transition, checked at the caller's end. So a command may pass through several assignments, and only where it lands counts.

### match

`match` chooses by an enumeration's value; its arms list values, `else` covers the rest, and without `else` every value must be covered (E1272):

```rr continue
# file: remind.rr
aggregate Job
  command nudge()
    match status
      searching, offered, assigned
        reminded()
      else
        return
```

## Checks

| Code | |
|---|---|
| E1270 | the field is not an enumeration field of the type |
| E1271 | an unknown state |
| E1272 | a `match` misses a value |
| E1273 | a `timeout`'s arguments |
| W1270 | a state nothing reaches from the start states |

`reasonr states Job` draws the machine as a Mermaid diagram. `reasonrd test --coverage transitions` lists the transitions and timeouts no test makes.

## How the engine runs it

A machine compiles into what the rest of the language has: a field, events, private commands, timers and reactions. The engine runs it as any other model and knows no machines.

## Why

- [State machines as declarations](../07-why/model.md#state-machines-as-declarations): the diagram the business draws, checked.

## In the guide

For product engineers, by task: [3.2. The life of a visit: state machines](../08-guide/3-time/2-state-machines.md).
