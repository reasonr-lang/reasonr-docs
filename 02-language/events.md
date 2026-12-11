# Events

An **event** is a fact that happened to an entity, and the only thing that changes its fields. The command decides; the event applies. Because an event's body is plain assignments, replaying an entity's events always gives the same state, and the events are the entity's history. RFC [§12](../06-specification/rfc/12-events.md#12-events).

```rr
actor Driver
  id uuid

enum OrderStatus
  searching
  offered

aggregate Order
  id uuid
  status OrderStatus
  candidate Driver.Id?
  declinedBy set<Driver.Id>
  placedAt timestamp

  command place()
    placed(at: now)

  command skip(driverId Driver.Id)
    driverSkipped(driverId: driverId, reason: "no answer")

  event placed(at timestamp)
    placedAt = at
    status = searching

  event driverSkipped(driverId Driver.Id, reason string)
    declinedBy = declinedBy.with(driverId)
    candidate = none
    status = searching
```

## The rules

1. **A command raises an event by name**, with named arguments: `placed(at: now)`. Only the entity's own commands raise its events.
2. **The body only assigns fields**: the arguments, or pure expressions of the arguments and the current fields, as `declinedBy.with(driverId)`. No `if`, loops, calls, rules, `now`, `new` or feature flags (E0302, E1504): what the event needs, the command computes and passes. An empty body records a fact.
3. **An event's parameters are not named like fields.** `placedAt = at`, never `placedAt = placedAt`.
4. **Not every argument goes to a field.** `reason` above stays part of the event: history shows it, the bus carries it.
5. **A field changes nowhere else.** An assignment to a field in a command is E0301.

`@title("…")` above an event is its line in the entity's [history](history-time-files.md#history).

## How the engine runs it

A command's events are applied to the entity in memory as it raises them (that is what `after` sees), and committed with the unit of work. What else happens to events is the engine's choice, set in `engine.yaml`:

- an **event store** (`events:`) keeps every event: the history queries read it, and the store can rebuild a projection;
- a **bus** (`bus:`) publishes them after commit, for other services;
- **ACL reactions** in other bounded contexts run on them in the same unit of work ([contexts and ACLs](contexts-and-acl.md)).

An inner entity's events are its aggregate's, with the part's identifier first.

## Why

- [Only events change state](../07-why/model.md#only-events-change-state): the decision and the change apart, the history for free.
- [Expressions in events](../07-why/model.md#expressions-in-events): an event passes what changed, not a whole collection.

## In the guide

For product engineers, by task: [1.3. Changing data: commands and events](../08-guide/1-one-thing/3-commands-and-events.md), [3.5. Who changed what: history](../08-guide/3-time/5-history.md).
