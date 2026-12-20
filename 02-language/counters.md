# Counters

A balance, a count of rides today, the seats left on a trip: some numbers are changed by many callers at once. Written as ordinary commands, they conflict, and each conflict reruns a command. A **counter** needs no syntax: the compiler recognizes commands that only add to numbers, and an engine that supports it applies them without loading the record or checking its version. RFC [§15.9](../06-specification/rfc/15-timers.md#159-counters).

```rr
role driver

aggregate DayStats
  id string
  rides int
  earned decimal

  command(driver) RideDone(fare decimal)
    counted(fare: fare)

  event counted(fare decimal)
    rides = rides + 1
    earned = earned + fare
```

A counter is for a number the model itself reads — a balance a command checks, the seats left. A number kept only for a report — rides by day, a driver's week — is a [report](reports.md) over the events instead: any period and any grouping, with nothing written per fact.

## What the compiler infers

- **A commutative event** assigns only `f = f + e` or `f = f - e`, where `f` is a numeric field and `e` reads only the event's parameters and literals. The schema lists the fields it adds to (`increments`).
- **A blind write** is a command that only raises commutative events of its type from its parameters and literals: it reads no field, loads nothing and checks nothing. The schema marks it (`blind`).

`RideDone` above is a blind write. Add `if rides > 100` and it is an ordinary command again — `reasonr check` warns about one that reads only the counter it adds to (W1280): a cap passed as a parameter, or kept in another record, lets it add without a conflict. A command that reads the record's other fields means to check them, and is not warned about.

## A hot counter: `@sharded`

A counter every booking of the company adds to is one row every writer waits for. `@sharded(n)` spreads it over `n` rows (2 to 64): a write adds to one of them at random, and a read sums them.

```rr continue
# file: today.rr
aggregate Today
  id string
  @sharded(8) booked int

  command(driver) Booked()
    added(n: 1)

  event added(n int)
    booked = booked + n
```

A read that sums the rows cannot be written back, so only commutative events change a sharded counter and only blind writes raise them; it has no default and is no index key, and it is not sensitive (E1281).

## How the engine runs it

On a store that applies increments — the memory store, PostgreSQL, MongoDB and the engine kinds that keep state in memory — the engine does not load the counter: it runs the events over a zero state and the store adds the result to the stored fields with no version check, so concurrent writes to a hot counter never conflict. PostgreSQL adds them in one statement under the row's lock (`insert … on conflict do update`); MongoDB in its transaction, which the driver repeats on a write conflict. A sharded counter's rows are a table of their own, `<Type>.shards`, summed on every load and search. When the unit of work does more than change the counter, a blind write runs as any command. The model's behavior is the same either way.

## Why

- [Counters inferred, not declared](../07-why/model.md#counters-inferred-not-declared): the speed of an increment with no new construct to learn.

## In the guide

For product engineers, by task: [3.7. Visits today: counters](../08-guide/3-time/7-counters.md).
