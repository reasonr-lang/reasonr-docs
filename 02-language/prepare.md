# prepare

A command decides from its arguments and its own entity's state; it reads nothing else, so its unit of work runs in microseconds and never waits. When a decision needs other data (a tariff's rate, a place's coordinates, another context's answer), the command reads it first, in a **`prepare`** block, before its unit of work starts. RFC [§15.5](../06-specification/rfc/15-timers.md#155-prepare).

```rr
role clerk

value Price
  amount int

aggregate Tariff
  id uuid
  base int

  query rateOf(tariffId Tariff.Id) Price
    let t = [tariffId]
    return Price(amount: t?.base ?? 0)

aggregate Ride
  id uuid
  fare int

  command(clerk) Book(tariff Tariff.Id)
    prepare
      let p Price = Tariff.rateOf(tariffId: tariff)
    priced(amount: p.amount)

  event priced(amount int)
    fare = amount
```

## The rules

1. **When it runs.** In the engine's admission phase: after sign-in and the caller's scopes, before the unit of work. It runs for a call from the API, a test or a timer. Another command may not call a command with `prepare` inside its own unit of work (E1231).
2. **What it may do.** What a query does: read by identifier and call the queries of its own context, the [ACL queries](contexts-and-acl.md) for other contexts, and [external queries](external-systems.md#external-queries). It sees the command's parameters and `me`.
3. **The values.** `prepare` is the command's first statement, and each of its top-level `let`s declares its type (E1231). The body sees them read-only.
4. **Snapshots, not locks.** The values are read before the unit of work and may be stale by the time it commits. Invariants stay with the aggregate that owns the data: `prepare` informs a decision, it does not guard it.
5. **Errors.** An error `prepare` raises is the command's error, and the body does not run.

## How the engine runs it

The engine runs `prepare` as a query, then passes its values to the command as the parameter `_prepared`, which clients never pass. A retry or a replay of the command uses the same values, so the unit of work stays deterministic.

A test can check the race between `prepare` and the unit of work: `meanwhile`, right after the `when` command, runs steps between the two ([tests](tests.md#races)).

## Why

- [Commands read nothing](../07-why/model.md#no-reads-of-other-entities-in-a-command): short units of work, and the data a decision used is recorded with it.

## In the guide

For product engineers, by task: [2.4. Reading before acting: prepare](../08-guide/2-many-things/4-prepare.md), [8.2. Two people at once](../08-guide/8-quality/2-races.md).
