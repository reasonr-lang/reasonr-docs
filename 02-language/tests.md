# Tests

An **acceptance test** checks a requirement the way its users meet it: it calls public commands and queries as a caller, and checks the errors, notifications, requests and query results they see. It never looks inside. So the same test runs on the model in memory in milliseconds, through the HTTP API, through the apps in a browser, and by a person clicking it through. Tests are written in ReasonR, in `*.test.rr` files next to the model. RFC [§27](../06-specification/rfc/27-acceptance-tests.md#27-acceptance-tests).

```rr test
role dispatcher
role matching

enum RideStatus
  booked
  assigned
  cancelled

value RideRow
  rideId Ride.Id
  status RideStatus
  driver Driver.Id?

actor Driver
  id uuid
  name string

  @create
  command(dispatcher) Hire(driverName string)
    hired(driverName: driverName)

  event hired(driverName string)
    name = driverName

aggregate Ride
  id uuid
  rider string
  status RideStatus
  driver Driver.Id?
  bookedAt timestamp

  machine(status, [booked: [assigned, cancelled], assigned: [cancelled]])
  timeout(booked, after: 10m, go: cancelled)

  index byBookedAt(desc(bookedAt))

  @create
  @title("Book a ride for {riderName}")
  command(dispatcher) Book(riderName string)
    if riderName.trim() == ""
      nameRequired()
      return
    booked(name: riderName, at: now)
    rideBooked(rideId: id, to: role(dispatcher))

  @when(booked)
  command(matching) DriverFound(driverId Driver.Id)
    assigned(to: driverId)

  event booked(name string, at timestamp)
    rider = name
    bookedAt = at

  event assigned(to Driver.Id)
    driver = to
    status = assigned

  notification rideBooked(rideId Ride.Id)

  @title("Enter the rider's name")
  error nameRequired

  query(dispatcher) Board(pageReq PageRequest) page<RideRow>
    return [Ride]
      .sort(desc(bookedAt))
      .page(pageReq)
      .select(RideRow(rideId: id, status: status, driver: driver))

# file: ride.test.rr
let r1 = new Ride.Id
let d1 = new Driver.Id

test "The robot assigns a driver to a booked ride"
  given
    [d1].Hire(driverName: "Maria").as(dispatcher)
    [r1].Book(riderName: "Emma").as(dispatcher)
  when
    [r1].DriverFound(driverId: d1).as(matching)
  then
    Ride.Board().as(dispatcher).contains(rideId: r1, status: assigned, driver: d1)

test "Every dispatcher hears of a booking"
  when
    [r1].Book(riderName: "Emma").as(dispatcher)
  then
    notification(rideBooked(rideId: r1), to: role(dispatcher))

test "A booking needs a rider"
  when
    [r1].Book(riderName: " ").as(dispatcher)
  then
    error(nameRequired())

test "A ride nobody takes is cancelled after ten minutes"
  given
    [r1].Book(riderName: "Emma").as(dispatcher)
  when
    clock(+10m)
  then
    Ride.Board().as(dispatcher).contains(rideId: r1, status: cancelled)

test "An assigned ride takes no other driver"
  let d2 = new Driver.Id
  given
    [d1].Hire(driverName: "Maria").as(dispatcher)
    [d2].Hire(driverName: "Ben").as(dispatcher)
    [r1].Book(riderName: "Emma").as(dispatcher)
    [r1].DriverFound(driverId: d1).as(matching)
  when
    [r1].DriverFound(driverId: d2).as(matching)
  then
    error(wrongState(machine: "status", current: "assigned"))
```

The model and its tests are one module here; in a project, tests sit in their context's `tests/` folder.

## The sections

| Section | What it holds |
|---|---|
| `given` | the steps that make the state: public commands, `clock(±d)`, and `let`, assignment, `for`, `while`, `if` around steps |
| `when` | the one step under test: a public command, a public query or `clock(±d)`; `meanwhile` after a command with `prepare` |
| `then` | what the step must have done |

- **`.as(who)`** is the caller: a role, or a variable holding an actor's identifier; `.as(e1, role: admin)` is the actor with a role besides its own — an employee who is also an administrator. A step's arguments are an API client's: an omitted parameter gets its default.
- **Identifiers** of new records are the test's own: `let r1 = new Ride.Id`, then `[r1].Book(…)`, even for a create command.
- **Top-level `let`s** are shared by the module's test files, which load in path order: a file may use only the `let`s of earlier files (E0201).

## The checks

| Check | Passes when |
|---|---|
| `error(e(…))`, one line per error | the `when` step's errors are **exactly** these, as a set; with none listed, it must succeed |
| `notification(n(…), to: x)` | it is among those sent; only the written arguments are compared |
| `request(System.req(…))` | it is among the requests sent |
| `event([x].e(…), count: n)`, `event(Type.e(…))` | the step raised the event, of instance `x` or of any, with the written fields: exactly `n` times, at least once without `count` |
| `Query(…).as(who).matches(field: v, …)` | the value has these fields (partial, nested values too) |
| `Query(…).as(who).contains(…)`, `.excludes(…)` | a row of the list or page has these values, or none has |
| `matches(…)`, `contains(…)` after a `when` query | the same, on the `when` query's result |

**Events** are the model's surface — an extension reacts to them, analytics counts them — so a test may check them where no query shows the difference: a second grant of a group a member has must raise no event, though the member's groups read the same either way.

```rr skip
test "A grant again raises no event"
  given
    [m1].Admit().as(manager)
    [m1].Grant(group: "a").as(manager)
  when
    [m1].Grant(group: "a").as(manager)
  then
    event([m1].granted(), count: 0)
```

The events counted are those of the units of work the `when` step committed: its command's, the reactions in its unit, the timers of `when clock(…)`, the fakes' cascade it set off — not `given`'s, not `meanwhile`'s steps', not a unit an error cancelled. Other events are allowed, and their order is not checked. A failure says the counts expected and raised, and the events of the type raised, sensitive fields hidden.

An unexpected error fails a test: an error cancels the step's effects and is almost always a bug. A value a step's arguments build is checked by the call, as a client's: one that breaks its `check` is `invalidArgument(path, rule: "check")`, not a fault of the test. An error in a `given` step fails the test and names the step.

## Time

A test runs on the current time, not a made-up date. `clock(+20s)` moves the scenario's clock forward, and every timer due fires in order; `clock(-30d)` moves it back without firing anything. In a test, `now` is the scenario's clock at that step, so `pickupAt: now + 2h` books two hours ahead.

## External systems

Requests are recorded. If the system has a [fake](external-systems.md#fakes) and the test set it up (`Payments.Setup(…)`, without `.as`), the fake answers; otherwise the test calls the answer itself, as the system's role: `[r1].Paid().as(payments)`. A fake's cascade finishes inside the step, so `then` sees everything it caused; an error in a command the fake called fails the test.

## Values for tests

- **`faker`** makes plausible values: `faker.name()`, `firstName()`, `lastName()`, `phone()`, `email()`, `address()`, `company()`, `text(words)`, `int(a, b)`, `decimal(a, b)`, `float(a, b)`, `chance(p)`, `pick(list)`, `date(from, to)`, `pattern("?###??77")`. They are deterministic: the seed is the test's name and `--seed`. Phones and emails do not repeat within a run. `faker` in the model is E0222.
- **`range(n)`** is the numbers 0 to n−1, for loops.
- **`file(name: …, media: …, size: …)`** makes a file without content.

## Races

A command with [`prepare`](prepare.md) checks first and acts later, and another caller may change the state in between. **`meanwhile`** right after the `when` command holds it there: the command runs its `prepare`, the `meanwhile` steps run, then its unit of work runs on what `prepare` read. So the guard only a race reaches is tested like any error:

```rr skip
test "The last use of a promo code goes to one booking"
  given
    [spring].Create(codeLimit: 1).as(admin)
  when
    [r2].Request(promoCode: "SPRING").as(r2)
    meanwhile
      [r1].Request(promoCode: "SPRING").as(r1)
  then
    error(usedUp())
```

`meanwhile` needs a command with `prepare` (E0806). Every driver holds the command, the API and web drivers through the test API.

## Invariants

An error that guards an invariant the model keeps elsewhere (a card that pays rides is active, because removing it drops it) answers to no sequence of public calls. **`@invariant`** above the error says so: coverage asks no test for it, and lists it if a test does reach it, because then it is no invariant. Its `##` says which invariant.

## Tests that wait

A test written before its behavior is made waits with **`@pending("reason")`**: it is checked as any test — its names, types and fields, so a changed signature breaks it the day it changes — but runs on no driver, not even its `given`.

```rr skip
@pending("the check of a blocked member")
test "A blocked member gets no group"
  given
    [m1].Admit().as(manager)
    [m1].Block().as(manager)
  when
    [m1].Grant(group: "a").as(manager)
  then
    error(inactiveMember())
```

`--pending` runs the ones `--run` or `file:line` choose, to see where they stand; the mark stays until it is removed, and then the test is affected (`--affected`) though its code is the same. The report counts them apart, `pending: 30`, and says `PENDING` instead of `ok` when nothing but waiting tests was chosen; a waiting test covers nothing. `--no-pending` fails a model with any, whatever the filters choose — before a release. The reason is required, and neither a `@required` test nor a lesson waits (E0809).

## Running

```sh
reasonrd test                              # every module under the directory, in memory
reasonrd test -v --run "assigns" .         # the steps of the matching tests, by their @titles
reasonrd test ride.test.rr:12              # the test containing line 12
reasonrd test --extension acme             # the model with an extension
reasonrd test --driver api,web             # through the API, then through the apps in a browser
reasonrd test --coverage ui,transitions,model,branches
reasonrd test --affected --base origin/main
reasonrd test --pending --run "blocked"     # a waiting test too, to see where it stands
reasonrd test --no-pending                 # fail if any test waits
```

In a project, `reasonr test` runs the same on the project's engine.

`--coverage transitions,model,branches` ends with the model's coverage, `model coverage: 81.2%`: of every transition, public command and query, event and error, and every arm of a branch, the share a test took — a module the model requires counted by its own tests, not the model's. In `--format json` each model's `coverage` has the counts and `total`; a module's CI writes it for its badge, and the release's gate holds it to 80 %.

### Drivers

| Driver | A command | A query | Checks |
|---|---|---|---|
| `memory` | the interpreter, called directly | directly | the logic |
| `api` | `POST /api/…` with the caller's test credentials | `GET /api/…` | the logic, the API, serialization, authorization |
| `web` | a browser opens the command's place, fills its inputs, submits | opens the query's place, reads it | the logic, the API, the interface |
| `manual` | a person clicks the step through the apps | the person reads it | what a person meets |

The `api` and `web` drivers start a server in test mode on the test's model (or use `--url`), with an **ephemeral tenant** per test: tests run in parallel on one database without meeting. The UI driver runs `given` through the test API and the `when` step through the apps: it walks from the app's start to the step's place as a person does — the menu, a link, a row, a section's tab, the "⋯" or the closed group that holds a label — the screen data telling which transitions the caller can take. A test runs once: a step takes a place and a walk by its place in the sources, so the tests spread over them, and after the suite a step that could take a place or a transition no step took runs once more. A step with no visible place fails, unless the test expects its error and the interface rightly hid the action; so does a place the data show but no walk reaches. `--place` runs through one place, `--direct` opens the screens by address (quicker, no transition taken).

**The manual driver** (`--driver manual`) serves a checklist page: a person picks any test, the runner prepares its `given` (or lets the person click it too, `--mode steps`), and the person clicks each step through the apps (`--ui` serves the apps' own build) and marks it. `--notes run.md` collects the tester's comments into a report.

**Workers.** `reasonrd test --serve` coordinates a large suite, and `reasonrd test-worker --coordinator …` on CI machines pull jobs; the report is a local run's.

### Coverage

`--coverage` lists what no test reaches: `ui` the places of the apps and the transitions of their graphs, `transitions` the state machines' transitions and timeouts, `model` the commands, queries and errors, `branches` the arms of the model's code no test took — an `if` and its `else`, a `match`'s arms, a loop entered and skipped, the right side of `&&` and `||` — each named by its line and the line it would go on to: `account.rr:150: never goes on to line 151 (Corporate.BusinessAccount.Withdraw)`. `branches` is counted on the `memory` driver.

### Affected tests

`--affected` runs only the tests a change may affect, relative to `--base`. The analysis is exact: a test is skipped only when nothing it executes has changed, by hashes of the compiled functions it reaches, so comments and formatting do not count. A change outside the model (`reasonr.yaml`, `engine.yaml`, the primitives) runs everything. `reasonr impact` prints the selection and why. A change that adds a feature flag and changes an old test fails it ([feature flags](feature-flags.md)).

### The report

`-v` prints each step by its command's `@title`, with the caller: `dispatcher: Book a ride for Emma`. `--format json` is the report for agents and CI, described in the engine's `AGENTS.md`; a failure names its kind (`assertion`, `step`, `fake`, `ui`, `fault`).

[Demos and load tests](demos-and-load-tests.md) are written the same way.

## Why

- [Tests in the language, through public calls only](../07-why/tests.md#tests-in-the-language-through-public-calls-only): one test, four drivers.
- [Errors checked exactly](../07-why/tests.md#errors-checked-exactly).

## In the guide

For product engineers, by task: [1.8. Proving it works: tests](../08-guide/1-one-thing/8-the-first-test.md), [8.1. Tests at every level, and what they miss](../08-guide/8-quality/1-test-levels.md), [8.2. Two people at once](../08-guide/8-quality/2-races.md).
