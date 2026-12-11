## 10. Aggregates and entities

### 10.1. Structure

```rr skip
aggregate <Name>
  id <strategy or type>

  [@sensitive[(<subject>)]] <field> <Type> [= value]
  ...

  [@unique(<error>)]
  index <name>(<field> | desc(<field>), ...)

  [@create]
  command[(<access>)] <name>(<parameters>)
  event <name>(<parameters>)
  notification <name>(<parameters>)
  error <name>[(<parameters>)]
  query[(<access>)] <name>(<parameters>) <ResultType>
  rule <name>(<parameters>) <ResultType>
```

An **aggregate** is a model of a real object in its bounded context: an order, a driver, an account, a shift. It is also a consistency boundary: public commands and queries belong to the aggregate; inside are the root and inner entities (§10.7). An aggregate refers to other aggregates by identifier. There is no top-level `entity` (E1419): `entity` is an inner entity of an aggregate. An actor (`actor`, §19) is an aggregate that is a user of the system. Below, "entity" means an aggregate, an actor or an inner entity unless stated otherwise.

### 10.2. Identifier and uniqueness

| Declaration | Identifier type | Who sets it |
|---|---|---|
| `id uuid` | `Order.Id` over `uuid` (v7) | The client or `new Order.Id` |
| `id sequence` | `Invoice.Id` over `bigint`, incremental | The engine: `new Invoice.Id` or a create command (§10.3) |
| `id string` | `Customer.Id` over `string` | The caller (a natural key) |
| `id ShiftKey` | Composite, a value object | The caller |
| `id Order.Id` (projections only) | `OrderMart.Id` based on `Order.Id` | The conversion `OrderMart.Id(orderId)` |

```rr fragment
value ShiftKey
  driverId Driver.Id
  day date

aggregate Shift
  id ShiftKey            # composite identifier, type Shift.Id
  startedAt timestamp?
```

The identifier of a type keyed by its caller is made of its key: `Shift.Id(ShiftKey(driverId: d, day: today))`, `Company.Id("main")`. The key's type is the one in the `id` line, and the call is allowed wherever an identifier is used, so a counter row (§15.9) or a singleton is addressed from code. A `uuid` or a `sequence` is not a key: those identifiers are issued with `new` (E0216).

**Uniqueness** is declared on an index: `unique` and the name of the error the client gets on a violation.

```rr fragment
actor Customer
  id uuid
  @sensitive phone string?

  @unique(phoneTaken)
  index byPhone(phone)

  error phoneTaken
```

- Uniqueness is checked against the state **after** the unit of work. If two entities get the same value, the unit of work is rejected with `phoneTaken` and its effects are not applied.
- `none` values do not take part in uniqueness.
- Composite uniqueness: `@unique(nameTaken) index byOwnerName(owner, name)`.
- The error may have parameters named after the index fields (the last path segment); the engine fills them with the values.
- Unique indexes may be declared on projections as well.
- How to enforce uniqueness (a unique database index, a lock, a separate table) is up to the engine.

### 10.3. Existence and entity access

**An entity exists if at least one event has happened to it.** An identifier always refers to an entity, but an entity to which nothing has happened does not exist, and its fields have default values. So an aggregate whose identifier the caller chooses (`uuid`, `string`, composite) is created by its first command.

A **create command** is for an aggregate whose identifier the engine issues (`id uuid` or `id sequence`): `@create command(access) Name(…)` (E1424). The client calls it without an identifier — `POST /api/Billing.Invoice/Issue`; the engine issues an identifier by the strategy, runs the command on the new aggregate and returns the id in the response: `{"status":"accepted","id":"42",…}`. If an aggregate with the issued id already exists, the `alreadyExists` error arises by itself. In tests, the test chooses the identifier itself, as with `new`: `[a1].Open().as(c1)`; through the test mode API — `POST /api/{Type}/{id}/{Command}`. In the UI, a create command form has no target.

```rr fragment
aggregate Invoice
  id sequence

  @create
  command(accountant) Issue(amount Money)            # POST /api/Billing.Invoice/Issue — no id
    issued(amount: amount)
```

| Form | Where | Meaning |
|---|---|---|
| `[x]` | commands | An opaque reference `Ref<T>?`: `none` if the entity does not exist or `x` is `none`. It can check existence and call a command, but not read fields |
| `[x]` | queries of its own type | `T?`: the record with fields |
| `if [x]` / `if ![x]` | everywhere | Short for `if [x] != none` / `if [x] == none` |
| `[x].cmd(...)` | commands | A command call. If the entity does not exist, the command starts with default fields — **that is how entities are created**. `x` must not be optional |
| `[x]?.cmd(...)` | commands | A call **only if the entity exists**. If it does not or `x` is `none`, nothing happens and there is no error |
| `[Order]` | queries of its own type | All entities of the type — a search source |
| `[stop]`, `[Stop]` | commands and rules of the aggregate | The inner entity record `Stop?` and all its records `list<Stop>` (§10.7) |
| `[martId]` | projection queries | A projection row: `OrderMart?` (`martId` has type `OrderMart.Id`) |
| `[OrderMart]` | projection queries | All projection rows — a search source |
| `delete(martId)` | commands | Delete a projection row |

The short form `if [x]` is allowed **only** for entity and projection access. Other optional values need an explicit `== none` / `!= none`, so that `if balance` does not become a trap.

**Access or list.** A one-element `[a]` may be either entity access or a list literal. The type decides:

1. `[Order]` (a type name) — a search.
2. If a collection (`list`, `set`) is expected there — a literal: `exclude: [d1]`, `status in [searching]`.
3. Otherwise, if the element is an entity or projection identifier (`Order.Id`, `OrderMart.Id`, optional included) — access: `if [id]`, `[driver]?.releaseOrder(...)`.
4. In every other case — a list literal.

```rr fragment
command(self) SignUp(@sensitive phoneNumber string)
  if [id]                          # the entity already exists
    alreadyRegistered()
    return
  signedUp(phoneNumber: phoneNumber)

command(customer, support) Cancel(reason string)
  ...
  [candidate]?.withdrawOffer(orderId: id)    # candidate is Driver.Id?; if none, nothing happens
  [driver]?.releaseOrder(orderId: id)
```

`[id]` inside the entity's own command tells whether the entity existed **when the command started**.

### 10.4. Fields

- Fields are **private**. Only commands, events, queries and rules of the same entity read them.
- Fields change **only in events**.
- A default is set explicitly (`blocked bool = false`) or comes from the type ([§7.3](07-type-system.md#73-default-values)).
- Sensitive data is marked with the `@sensitive` annotation (see [§20](20-sensitive-data-and-crypto-shredding.md#20-sensitive-data-and-crypto-shredding)).

### 10.5. Indexes

Indexes are declared in entities and projections. Queries search only by them ([§17](17-queries.md#17-queries)). An index field may be a path into a value object.

```rr fragment
index byCustomer(customer, desc(placedAt))
index byStatus(status, car.carClass)
@unique(plateTaken)
index byPlate(car.plate)
```

**Semantic annotations** (plan 0026) say what a type or an index is for, never how it is built: `@recent` (queried mostly by the newest records), `@append` (written once, rarely changed) and `@large` (grows without bound) on an aggregate or an actor, and `@recent` on an index. The schema keeps them, and the engine's configuration chooses the physical plan. They take no arguments (E1290); an annotation no engine knows is a warning (W1290), not a change of behavior. A module or a context declares its own: `annotation near(radius duration, exact bool?)` is used as `@near(radius: 5m)` in its bounded context and as `@Geo.near(radius: 5m)` elsewhere. Its arguments are named literals of the declared types (E1291), and the schema keeps the annotation by its full name with them. A store's `plans` in `engine.yaml` choose how an annotated index is built:

```yaml
stores:
  main:
    type: postgres
    plans:
      recent: { using: brin }              # every @recent index
      Dispatch.Unit.byCell: { using: hash } # one index
```

`reasonrd check --plans` prints the plan of each index.

### 10.6. Methods

| Method | Who calls it | Purpose |
|---|---|---|
| `command` | API, UI, other commands, timers | Business logic. Returns nothing |
| `event` | Only commands of this entity | Changes fields. Returns nothing |
| `notification` | Only commands of this entity | A message to the client |
| `error` | Only commands and queries of this entity | An error message |
| `query` | API, UI, other queries | Reading; returns a value object |
| `rule` | Commands and queries of this entity | A pure function an extension may override ([§21](21-multitenancy-and-extensions.md#21-multitenancy-and-extensions)) |

### 10.7. Inner entities

An **inner entity** is a part of an aggregate with its own identity inside it: a route stop, an invoice line, an offer to a driver. It is declared with the aggregate's name, usually in its own file, so the aggregate file does not grow too large:

```rr skip
# taxi/contexts/Dispatch/trip.offer.rr — in full in §25.4
entity Trip.Offer
  id sequence                      # offer number within the trip: 1, 2, 3…
  driver Driver.Id?
  outcome OfferOutcome

  command close(result OfferOutcome)
    closed(result: result)

  event closed(result OfferOutcome)
    outcome = result
```

- The aggregate is an `aggregate` or `actor` of its own bounded context (E1420). Inside the aggregate, the inner entity's short name refers to it: `Offer`, `Offer.Id`; outside — `Trip.Offer`.
- The identifier is unique within the aggregate: `uuid`, `string`, a value object or `sequence` — the number following the largest in the aggregate (`new Offer.Id`).
- It has fields, private commands, events, errors and rules. No public commands or queries, no indexes (E1421): the client calls the aggregate, and the aggregate calls its inner entities.
- It is addressed only inside its aggregate (E1422): commands, rules and reactions of the aggregate and its inner entities read `[offer]` (an `Offer?` record), enumerate `for o in [Offer]` and call `[offer].close(…)`, `[new Offer.Id].open(…)`. Queries do not read it: a query has no aggregate instance.
- Only the aggregate and its inner entities store and pass its identifier — fields, events, parameters and results (E1423); a value object may contain it, but such a value in another aggregate is an error: an inner entity is not addressable from outside.
- **It is stored in the aggregate document**: the aggregate field `Offer` is a map id → state. Its events are events of the aggregate, `Trip.Offer.closed(id: 1, result: accepted)`, with its id as the first argument: projections, the bus and state folding see them. A unit of work commits the aggregate together with its inner entities.

### 10.8. An aggregate in several files

A large aggregate may be declared in parts across several files of its bounded context, like a partial class: `aggregate Order` in `order.rr` and `order.admin.rr` is one aggregate, members in file order. The `id` line is in one of the parts; a repeated member is an error, as in a single declaration.
