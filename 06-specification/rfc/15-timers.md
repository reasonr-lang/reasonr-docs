## 15. Timers

A timer is set by the **built-in command** `schedule`. It is the only command that returns a value — the timer identifier:

```rr fragment
let timer = schedule(at: now + 20s, run: expireOffer(driverId: driverId))
offerSent(driverId: driverId, timer: timer)      # keep the timer id in the entity through an event
```

1. Arguments: the run time `at` and a command `run` of the current entity (public or private).
2. `schedule` returns a `Timer.Id`. If the timer may need deleting, its id is kept in a field through an event.
3. Deletion: `cancel(<Timer.Id or Timer.Id?>)`. Cancelling a timer that has fired or was cancelled, or `none`, is allowed — nothing happens.
4. An entity may have any number of timers.
5. Purpose: deferred execution of commands, spreading load, replacing jobs.
6. A timer also sets the deadline of an external request: it is passed as a `timeout Timer.Id` parameter (§18). The timer's command is the reaction to the system not answering, and deleting the timer (the answer arrived) stops the request retries.

Where timers are stored and how they fire is up to the engine.

---

### 15.1. State machines

An enumeration field may be a **state machine** (plan 0031): the states are its values, and the machine says which states each one may go to.

```rr fragment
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
  timeout(searching, every: 20s, run: remind())

  on enter(assigned)
    reminded()

  @when(confirmed)
  command(admin) Finish()
    finished()
```

1. **`machine(field, transitions)`** — `transitions` is a map: a state and the states it may go to. A state that is not a key is final. A type may have several machines, one per enumeration field (a ride's life cycle and its payment). `start: [states]` after the map names the states a record may be created in (`machine(payment, [authorizing: [authorized, declined]], start: [cash, account, authorizing])`): a record created in another is `wrongTransition(machine, from: "", next)`; without it a record may be created in any state. A state no transition leads to from the start states (or from the first state, without `start:`) is warning W1270; a field that is not an enumeration field of the type is E1270; an unknown state is E1271.
2. **A transition** is the change of the field that a command makes: its state at the end of the command against the state the machine last handled. A transition the map does not allow is the built-in error `wrongTransition(machine, from, next)`, and the unit of work is cancelled. A private command that only the type's own commands call by name does not end a transition: its caller does, at its own end; one that a timer, a fan-out, a reaction or another record calls does. A command that raises no event on a record not created yet creates nothing.
3. **`@when(state)`** above a command runs it only in the listed states: `@when(confirmed)`, `@when(status: [booked, assigned])` or `@when(booked, assigned)` (the states of one machine are alternatives), `@when(status: confirmed, payment: authorized)` for several machines. In another state the command gives the built-in error `wrongState(machine, current)` before its body. On a record that does not exist (no event yet) it gives `notFound`, not the record's first state: a guarded command never creates a record. A command only the type's own commands call is the caller's to check. The type gets `error notFound` unless it declares one (a trait's counts).
4. **`timeout(state, when, what)`** — entering the state sets the timer, leaving it cancels it, so no timer identifiers are kept by hand (E1273 for wrong arguments):
   - when: `after: duration` from entering the state, `at: timestamp` from the fields, `every: duration` while in the state;
   - what: `run: command(…)` — a command of the type; `go: state` — a transition by the built-in event `<field>TimedOut(from, next)`.
5. **`on enter(state)`, `on leave(state)`** are reactions to a transition: they run after the command that made it and may raise events, call commands, notify, send requests and set timers.
6. **`group(name, [states])`** names a set of states usable wherever a state is: in `machine`, `timeout`, `@when`, `on enter`.
7. **`match`** is a statement over an enumeration value; arms list values, `else` covers the rest, and without `else` every value must be covered (E1272):

```rr fragment
command remind()
  match status
    searching, offered, assigned
      reminded()
    else
      return
```

A machine compiles into the constructs above (fields, events, private commands, timers and reactions), so the engine runs it like any other model.

### 15.2. Time zones and aggregate history

**Time zones** (plan 0028). `zone` is an IANA time zone name: its literal is `zone"America/Chicago"`, and its default is UTC. A command parameter of type `zone` is checked on input (`invalidArgument`). `time"09:30"` is a time-of-day literal.

| Function | Result |
|---|---|
| `at.dateIn(z)`, `at.timeIn(z)`, `at.hourIn(z)` | the local date, time and hour of a timestamp |
| `at.weekdayIn(z)`, `day.weekday` | the ISO weekday: 1 is Monday, 7 is Sunday |
| `day.at(t, z)` | the instant of a local date and time. A time in a gap moves forward; a time in an overlap is the first instant |
| `day.addMonths(n)`, `day.month` | months clamped to the month's end; the first day of the month |

The zone database is built into the engine, so results depend only on the engine version.

**Aggregate history.** A query of an aggregate or an actor reads its events newest first:

```rr fragment
value RideEvent
  name string
  at timestamp
  args map<string, string>

aggregate Ride
  id uuid
  fare decimal

  query(dispatcher) History(rideId Ride.Id, pageReq PageRequest) page<RideEvent>
    return history(rideId, pageReq)

  query(dispatcher) Recent(rideId Ride.Id) list<RideEvent>
    return history(rideId, 20)
```

- The row is a value type with any of these fields:
  - `name`, the event;
  - `text`, the event's `@title` with its arguments, or its name in words (§14);
  - `at`, the time of the unit of work;
  - `by`, who made the unit of work: `Context.Type:id` for an actor, `role r` for a caller without one, `system S`, `timer`, `migration`; a call made acting as someone else (§31.3) adds the real caller, `Riders.Rider:… impersonated by Auth.User:…`, and an operator's call `… by operator ann`;
  - `args`, the arguments as text: a string as it is, other values in canonical JSON.

  Other fields are E1276. Outside such a query, history is E1275.
- Sensitive arguments read as empty.
- The engine reads the history it keeps: the event store of `events:` (`port.EventHistory`), written after commit — a query with `after` waits until it has the events of that position, so a caller sees the events of its own command; without `events:`, the events the memory store keeps per entity.

**Files** (plan 0028). The type `file` is an uploaded file. It has `id`, `name`, `media` and `size bigint`.
- A client uploads the content with `POST /api/files?name=…`, giving `Content-Type`, and gets the file's token. A command takes the token as a `file` argument.
- The engine checks that the tenant has the file and replaces the token's name, type and size with the stored ones. A command takes a file the caller uploaded, or one a query showed them, passed back with its link's signature (`id~signature`, which a client sending the file object it got does by itself); an unknown file or another caller's upload is `invalidArgument(path, "file")`.
- A query returns a file. The API gives it as `{id, name, media, size, url}`: `url` is the link to its content, `/api/files/{id}?tenant=…&t=…`, which the engine signs for an hour. So whoever may read the query may read the file, scopes and permissions included; the id alone reads nothing, credentials or not. The processes of a deployment sign with a key of `integrations.auth`.
- An upload no command took within a day is deleted.
- `files:` in `engine.yaml` names a directory for the content; without it, the content stays in memory.
- In tests, `file(name: …, media: …, size: …)` makes a file without content.

### 15.3. Scopes

A **scope** (plan 0029) restricts what the calls of an actor see and change. It is a top-level declaration of a bounded context naming the actor and the type it restricts:

```rr fragment
value EmployeeAccess
  all bool
  bases set<string>

actor Employee
  id uuid
  bases set<string>
  everything bool

  query access(employeeId Employee.Id) EmployeeAccess
    let e = [employeeId]
    return EmployeeAccess(all: e?.everything ?? false, bases: e?.bases ?? [])

aggregate Driver
  id uuid
  base string
  active bool

## Employees see the active drivers of their bases
@default
scope EmployeeDrivers(me Employee) Driver
  let a = Employee.access(employeeId: me)
  if a.all
    return true
  return base in a.bases && active
```

1. **The body** is pure, like a query. It reads by identifier only, through `[x]`, queries and ACL queries; a search is E1250. `me` is the caller's identifier. A private query such as `Employee.access` is how a record answers a scope without exposing its fields.
2. **The result** is `true` (everything), `false` (nothing) or a **filter**: conditions joined by `&&`, each comparing a field of the type with a constant the body computed (`==`, `!=`, `<`, `<=`, `>`, `>=`, `field in values`, a bool field, `!field`). Every filter return has the same conditions (E1251).
3. **Where it applies.** For a caller of the actor type:
   - every search on the type gets the filter's conditions;
   - `[id]` of a record outside the filter is `none`;
   - a command on an existing record outside the filter gives `forbidden`.

   Timers, ACL reactions and migrations are not restricted.
4. **`@default` scopes** apply to every caller of the actor type and join with `&&`. The other scopes are **granted**:
   - a configurable actor holds them in the field `scopes set<Scope>` of its `grants` query;
   - the granted scopes a caller holds join with `||`, then with the defaults by `&&`;
   - when a type has granted scopes for the actor type and the caller holds none of them, it sees nothing.

   The engine runs a scope once per call and type.

**Configurable roles.** An actor marked `@configurable` (plan 0029) gets its permissions from data. It declares the private query `grants(actorId Actor.Id)`, whose value has `permissions set<Permission>` and, optionally, `scopes set<Scope>` (E1253). The model keeps the roles as records, for example a `Role` aggregate with its permissions and a set of roles on the actor. The engine admits a configurable actor's call when the access in parentheses passes and the method's permission, or a group that holds it, is among its grants. Otherwise the call is `forbidden`. The access is a choice: a caller that also holds a role of the method's access (`command(Member, admin)` and an administrator who is a member too) is admitted by the role, with neither the actor's permissions nor its scopes.

**`Permission` and `Scope`** are built-in types, strings at run time:

- a `Permission` is written as the path of a public command or query that a configurable actor may call: `Driver.Suspend`, or `Drivers.Driver.Suspend` from another context. The compiler checks it (E1254);
- `permissions(DriverAdmin, [Driver.Suspend, Driver.Reinstate])` names a group, and `DriverAdmin` is a `Permission` that holds each of them. A group lists permissions, not other groups. Its documentation comment (`## Suspend and reinstate drivers`) says what it gives: the schema carries it as the group's title, and a role editor (`PermissionTree`) shows it;
- a `Scope` is written as the name of a scope: `North`, or `Drivers.North` (E1255);
- on input, the API accepts only the model's permissions, groups and scopes;
- the schema lists the permissions and the groups. A released API version keeps them, so `reasonr check` reports a removed one (E1108). A renamed command keeps its old permission through `@was`.

```rr fragment
permissions(DriverAdmin, [Driver.Suspend, Driver.Reinstate])

test "A dispatcher suspends drivers"
  given
    [dispatcher].Define(roleName: "Dispatcher", rolePermissions: [DriverAdmin], roleScopes: [North]).as(admin)
```

The standard traits give this shape ready-made (plan 0029). `aggregate Role(std.Role<admin>)` gives a role `name`, `permissions set<Permission>` and `scopes set<Scope>`, with the commands `Define`, `Grant`, `Revoke`, `GrantScope` and `RevokeScope` for the role or actor in angle brackets. `actor Employee(std.HasRoles<Role, admin>)` gives the actor `roles`, its own `ownScopes`, the commands `AssignRoles`, `GrantOwnScope` and `RevokeOwnScope`, and the `grants` query that joins its roles' permissions and scopes with its own. A context that uses them gets the value `RoleGrants`.

### 15.4. Traits

A **trait** (plan 0030) is a named part of an aggregate or an actor:
- fields, indexes, commands, events, notifications, errors, queries and rules;
- machines (§15.1).

A type includes traits in order after its name. A trait may be generic and may include other traits. Inside a trait, `Self` is the including type:

```rr fragment
role admin

value ColorRow
  name string
  archived bool

trait Archivable
  archived bool

  command(admin) Archive()
    archivedSet(flag: true)

  event archivedSet(flag bool)
    archived = flag

trait Named
  name string

  command(admin) Rename(to string)
    if !valid(text: to)
      badName()
      return
    renamed(to: to)

  event renamed(to string)
    name = to

  error badName

  rule valid(text string) bool
    return text != ""

trait Catalog<Row>(Archivable, Named)
  query(admin) Details(itemId Self.Id) Row
    let x = [itemId]
    return Row(name: x?.name ?? "", archived: x?.archived ?? false)

aggregate Color(Catalog<ColorRow>)
  id uuid

  rule valid(text string) bool
    return text.length >= 3
```

Traits expand at compile time. The schema, the API contract and the bytecode see the expanded type, so the runtime never sees a trait. A name is declared once, by the type or by one trait (E1261). A rule is the exception: the type's rule overrides the trait's, as an extension does (§21.2).

A trait is declared in a bounded context, which alone includes it, or in the project's `traits/` part (§23), which every bounded context includes by name. A project's trait is expanded in the including type's bounded context, so one `Archivable<Who>` serves the reference data of every context with that context's roles and errors.

### 15.5. prepare

A command reads nothing in its unit of work: it runs in microseconds. What it needs from other records, it reads in a **`prepare`** block, its first statement (plan 0026):

```rr fragment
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

1. **When it runs.** The engine runs `prepare` in its admission phase: after authentication and the caller's scopes, before the unit of work. It runs for a call from the API, a test or a timer. Another command cannot call a command with `prepare` inside its unit of work (E1231).
2. **What it may do.** Whatever a query does: read by identifier and call the queries of its own bounded context, and the ACL queries (§23.2) for other contexts. It sees the command's parameters and `me`: the command's actor, as in its body — a caller who acts as it through an ACL (`actor Rider = Auth.User`) is that actor with the same identifier.
3. **The values.** Each top-level `let` of `prepare` declares its type (E1231). The command's body sees these values, read-only. The engine passes them to the command as the parameter `_prepared`, which clients do not pass. So a retry and a replay run the same unit of work.
4. **Snapshots, not locks.** Prepared values are read before the unit of work. Invariants stay with the aggregate that owns the data.
5. **Errors.** An error `prepare` raises is the command's error, and nothing runs.

### 15.6. External queries

An external system may declare **queries** besides requests (plan 0026). The engine calls them synchronously:

```rr fragment
role clerk
role geocoder

value Place
  label string

external(geocoder) Geocoder
  @cache(1h)
  query suggest(text string) list<Place>

aggregate Booking
  id uuid
  pickup string

  command(clerk) Book(address string)
    prepare
      let found list<Place> = Geocoder.suggest(text: address)
    booked(at: found.first?.label ?? address)

  event booked(at string)
    pickup = at
```

1. **Where.** An external query is called from queries and `prepare` (§15.5), never from a command body, a reaction, a rule or an event (E0303).
2. **The call.** The engine sends `POST {url}/queries/{System}/{query}` to the system's integration, with the arguments in JSON and the engine's JWT. The deadline is 2 seconds. A timeout, a non-2xx status or an answer that does not fit the declared type is the built-in error `unavailable(system)`, which the calling query raises.
3. **`@cache(duration)`** keeps the answer per tenant and arguments in the engine process.
4. **Fakes.** A fake implements a query with a body, like a query's; it reads the fake's fields, which the test's setup commands set (zero before them). Tests run the fake.
5. **In layouts.** A primitive's query parameter may bind an external query: `address(SuggestInput(suggest: Geocoder.suggest(text: text), key: label))`. The app API answers it through the integration, and only for a binding of the caller's screen; the model API never does.

### 15.7. Native modules

A **native module** (plan 0030) declares types and functions in ReasonR whose bodies are Go code the engine links:

```rr fragment
native H3
  ## An H3 cell: its index in hexadecimal, such as 8928308280fffff
  type Cell
  ## The cell of a point at a resolution, 0 (largest) to 15
  cell(lat float, lon float, res int) Cell
  ## The cells within k steps of a cell, the cell included
  ring(origin Cell, k int) set<Cell>
```

- A call is `H3.cell(lat: …, lon: …, res: 9)`, checked by the declaration. It is allowed wherever the standard library is, except in an event, which replays (E1260).
- **A native type** is opaque: `H3.Cell` outside the declaration, `Cell` inside it. A value compares with `==` and `in`, may be a field, an index key, a parameter, or a set or map element, and is its canonical string at run time. It does not mix with `string`.
- The functions are pure and deterministic. A Go package registers their bodies with `reasonr.RegisterNative("H3.cell", fn)`, and each type's check of its canonical string with `reasonr.RegisterNativeType("H3.Cell", valid)`. The API accepts only valid values of a native type.
- The engine checks at start that every declared function is linked. A binary links a module's package as one of its plugins (plan 0022) or as a binary plugin (plan 0024).
- Nearby search is an ordinary `in` over an index: `.where(cell in H3.ring(origin: here, k: 2))`.

A module with native code is a ReasonR module with its declarations and a Go package that registers the bodies:

```go
package native

import reasonr "github.com/reasonr-lang/reasonr-compiler"

func init() {
	reasonr.RegisterNative("Earth.distanceKm", func(_ *reasonr.Arena, x []reasonr.Value) (reasonr.Value, error) {
		return reasonr.Float(distanceKm(x[0].Float(), x[1].Float(), x[2].Float(), x[3].Float())), nil
	})
}
```

The standard `reasonrd` links no native module: the binary of the project's platform does, or an official `reasonrd` loads the package as a binary plugin.

### 15.8. Fan-out

`fanout(over: Unit.offline(atBase: base), run: deliver(text: body))` in a command runs a command on each row of a query (plan 0027, E1280), such as an announcement to every offline driver:

1. `over` is a query of a type of the same bounded context that returns `page<Row>` and takes a `PageRequest`; `Row` has a field of the type's identifier.
2. `run` is a command of that type, usually private, with every argument passed. The arguments of both are evaluated when the command runs.
3. After the command commits, the engine reads the query page by page (100 rows), as the system, and runs `run` on each row's record in its own unit of work, through a timer. So rows run in parallel, a failed row does not stop the others, and a crash resumes from the timers.
4. In tests, the fan-out runs when the clock moves: `when clock(+1s)`.
5. **A run.** `let r = fanout(…)` gives the run's `Fanout.Id`, a string the command may keep in a field. `cancelFanout(r)` in a command of the same type stops the run before its next page; a new run of the same `fanout` statement replaces the old one, which stops the same way.
6. **Progress.** When the type declares `command fanoutProgress(fanoutId Fanout.Id, done int, failed int)`, each page calls it with the rows started so far. A row whose command fails is a failed timer, which the timers' dead letter keeps.

`pageRequest(size: n, cursor: c)` builds a page request in code; the cursor may be left out.

### 15.9. Counters

A counter is an ordinary aggregate whose commands add to its numeric fields (plan 0032); the compiler infers it with no syntax.

- **A commutative event** assigns only `f = f + e` or `f = f - e`, where `f` is a numeric field and `e` reads only the event's parameters. The schema lists the fields it adds to (`increments`).
- **A blind write** is a command that only raises commutative events of its type from its parameters and literals: it reads no field, loads nothing and checks nothing. The schema marks it (`blind`).
- **How it runs.** On a store that applies increments (the memory store, and the kind that keeps its state in memory), the engine does not load the counter: the events run over the default state with the counted fields at zero, and the store adds the result to the stored fields with no version check, so concurrent writes to a hot counter never conflict. On other stores, or when the unit does more than change the counter, a blind write runs as any command.
