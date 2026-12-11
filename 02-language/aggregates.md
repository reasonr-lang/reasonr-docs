# Aggregates and actors

An **aggregate** is a model of a real thing in the domain: a ride, a driver, an account, a shift. It holds its own state and is the boundary of consistency: a call changes one aggregate's state as a whole, and other aggregates are reached only through their commands. An **actor** is an aggregate that is also a user of the system: a rider, a driver, an employee. RFC [§10](../06-specification/rfc/10-aggregates-and-entities.md#10-aggregates-and-entities).

```rr
role admin

actor Driver
  id uuid
  name string
  online bool
  rating decimal = 5

  index byName(name)

  @create
  command(admin) Hire(driverName string)
    hired(driverName: driverName)

  command(self) GoOnline()
    if online
      return
    wentOnline()

  event hired(driverName string)
    name = driverName

  event wentOnline()
    online = true
```

## The members

| Member | What it does | Page |
|---|---|---|
| `id` | the identifier's strategy | below |
| fields | the state: `name Type`, optionally `= value` | below |
| `index` | a declared way to search, maybe unique | below, [queries](queries.md) |
| `command` | runs business logic; returns nothing | [commands](commands.md) |
| `event` | changes fields | [events](events.md) |
| `error`, `notification` | what a call tells its caller | [errors and notifications](errors-and-notifications.md) |
| `query` | reads, returns a value | [queries](queries.md) |
| `rule` | a pure function an extension may replace | [tenants and extensions](tenants-and-extensions.md) |
| `machine`, `timeout`, `on enter` | a life cycle | [state machines](state-machines.md) |

A large aggregate may be split across files of its context: `aggregate Ride` in `ride.rr` and in `ride.admin.rr` is one aggregate, its members in file order, its `id` in one of them.

## Fields

- **Fields are private.** Only the aggregate's own commands, events, queries and rules read them. Others see what its queries return.
- **Fields change only in events.** A command decides and raises an event; the event assigns the fields ([events](events.md)).
- **A default** is the type's (`false`, `0`, `""`, the first enumeration value), or a `= value`. An identifier field has no default, so it is optional: `ride Ride.Id?`.
- **Sensitive data** is marked `@sensitive` ([sensitive data](sensitive-data.md)).

## Identifiers

| `id` line | Who chooses the identifier |
|---|---|
| `id uuid` | the client, or the engine with `@create`, or `new Ride.Id` in the model |
| `id sequence` | the engine: 1, 2, 3…, with `@create` or `new` |
| `id string` | the caller: a natural key, a code |
| `id ShiftKey` (a value) | the caller: a composite key, made as `Shift.Id(ShiftKey(…))` |

An aggregate whose identifier the caller chooses is made from its key wherever an identifier is used: `Company.Id("main")`, `Shift.Id(ShiftKey(driverId: d, day: today))`. A `uuid` or a `sequence` is never made from a key (E0216): it is issued.

**An entity exists once something has happened to it.** Every identifier refers to an entity, but one to which no event has happened does not exist, and its fields have their defaults. So an aggregate is created by its first command that raises an event, and `if [id]` in a command tells whether it existed when the command started.

**`@create`** marks a command that creates an aggregate whose identifier the engine issues (`uuid` or `sequence`). The client calls it without an identifier (`POST /api/Driver/Hire`), and the engine issues one, runs the command on the new aggregate and answers with the id. A create command on an aggregate whose id the caller sets is E1424. A test chooses the id itself: `[d1].Hire(driverName: "Maria").as(admin)`.

## Reaching an entity

| Form | Where | Gives |
|---|---|---|
| `[x]` | commands | a reference: it checks existence and calls commands, but reads no field |
| `[x]` | queries of its own type | the record with its fields, or `none` |
| `if [x]`, `if ![x]` | everywhere | whether it exists |
| `[x].Cmd(…)` | commands | calls a command; on an entity that does not exist yet, this creates it |
| `[x]?.cmd(…)` | commands | calls only if it exists (and `x` is not `none`); otherwise nothing happens |
| `[Ride]` | queries of its own type | every record: a search's source |

`[a]` with one element may also be a list. The compiler decides by type: a type's name is a search, where a collection is expected it is a list, an identifier is an access, and anything else is a list.

## Indexes

An index is a declared way to search, and a query searches only through one ([queries](queries.md)):

```rr continue
# file: car.rr
value Plate
  country string
  number string

aggregate Car
  id uuid
  driver Driver.Id?
  plate Plate
  addedAt timestamp

  index byDriver(driver, desc(addedAt))
  @unique(plateTaken)
  index byPlate(plate.country, plate.number)

  error plateTaken(country string, number string)
```

- A key is a field or a path into a value (`plate.number`); `desc(…)` sorts it newest first, and one index serves both directions.
- **`@unique(error)`** makes the index unique. It is checked against the state after the call: two records with the same key cancel the call with that error. The error's parameters named like the key's fields are filled with the values. `none` keys take no part.
- **`@text`** on a one-key index searches it by words ([queries](queries.md#searching-by-words)).

## How the engine stores them

The model says nothing about storage. Each engine kind and store decides it: a document per aggregate in a table or a collection, its events in a journal, its indexes as the database's own. Annotations say what a type is for, never how to build it:

- `@recent` (read mostly by its newest records), `@append` (written once, rarely changed) and `@large` (grows without bound) on an aggregate;
- `@recent` on an index.

The store's `plans` in `engine.yaml` choose a physical plan for an annotated type or index, and `reasonrd check --plans` prints each index's plan:

```yaml
stores:
  main:
    type: postgres
    plans:
      recent: { using: brin }               # every @recent index
      Dispatch.Unit.byCell: { using: hash } # one index
```

An annotation no engine knows is a warning (W1290), never a change of behavior. A module declares its own: `annotation near(radius duration)`, used as `@near(radius: 5m)`.

Inner entities, parts of an aggregate with an identity of their own, are on [their own page](inner-entities.md).

## Why

- [Aggregates as the boundary of consistency](../07-why/model.md#aggregates-as-the-boundary-of-consistency): one call, one aggregate's state, many aggregates by commands.
- [Existence by events, no delete](../07-why/model.md#existence-by-events-no-delete).

## In the guide

For product engineers, by task: [1.1. A patient's card](../08-guide/1-one-thing/1-a-patient-card.md), [1.6. Creating a record](../08-guide/1-one-thing/6-creating.md), [2.5. Where a rule lives](../08-guide/2-many-things/5-where-a-rule-lives.md), [2.7. One phone, one patient](../08-guide/2-many-things/7-uniqueness.md).
