# 3.2. The life of a visit: state machines

## The task

A visit is booked; then the patient comes (visited), does not come (no-show), or the visit is cancelled. Only a booked visit can be cancelled or seen by the doctor. A patient who has not come 30 minutes after the start is marked as a no-show.

## The tool

A **state machine** is a status field with its allowed moves. The model declares the moves, and the engine refuses any other.

```rr
role receptionist
role doctor

enum VisitStatus
  booked
  visited
  noShow
  cancelled

value VisitCard
  status VisitStatus

aggregate Appointment
  id uuid
  status VisitStatus
  startsAt timestamp
  lateAt timestamp

  machine(status, [
    booked: [visited, noShow, cancelled],
  ])
  timeout(booked, at: lateAt, go: noShow)

  command(receptionist) Book(visitAt timestamp)
    booked(at: visitAt)

  @when(booked)
  command(receptionist) Cancel()
    cancelled()

  @when(booked)
  command(doctor) Visit()
    visited()

  event booked(at timestamp)
    startsAt = at
    lateAt = at + 30m

  event cancelled()
    status = cancelled

  event visited()
    status = visited

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(status: [appointmentId]?.status ?? booked)
```

## Read it

- `machine(status, [booked: [visited, noShow, cancelled]])`: the field `status` is a machine. From `booked` it may go to `visited`, `noShow` or `cancelled`. The other states are **final**: nothing comes after them.
- `timeout(booked, at: lateAt, go: noShow)`: while the visit is booked, at the time in `lateAt` it goes to `noShow` by itself. Leaving `booked` earlier removes the timer.
- `@when(booked)`: the command runs only in that state; in another, the request is refused with the error `wrongState`.

Draw it, and you get the status diagram an analyst would draw:

```mermaid
stateDiagram-v2
  [*] --> booked
  booked --> visited: Visit
  booked --> noShow: 30 minutes late
  booked --> cancelled: Cancel
```

## The limit and why

**A move the machine does not list cannot happen.** If any command, by any path, would take a visit from `visited` back to `booked`, the request is refused with `wrongTransition`, and nothing it did applies.

Why:

- **The diagram is the code.** The status model you would draw on a whiteboard is three lines of the model, and the engine keeps to it. A forbidden status cannot appear, even through a command written later by somebody who never saw the diagram.
- **Timers come with states.** "Cancel if not paid in 15 minutes", "no-show 30 minutes after the start": set on entering the state, removed on leaving it, with no timer identifiers to keep.
- **The screens follow.** A button for a command with `@when(booked)` is hidden on a visit that is not booked.

The machine also has `on enter(state)` and `on leave(state)`, to do something on every arrival or departure, such as freeing the slot of a cancelled visit, and `group(name, [states])` to name several states at once. See [state machines](../../02-language/state-machines.md).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: life.test.rr
let visit = now + 2d

test "A patient who does not come is marked"
  let a1 = new Appointment.Id
  given
    [a1].Book(visitAt: visit).as(receptionist)
  when
    clock(+3d)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: noShow)

test "A visit that happened cannot be cancelled"
  let a1 = new Appointment.Id
  given
    [a1].Book(visitAt: visit).as(receptionist)
    [a1].Visit().as(doctor)
  when
    [a1].Cancel().as(receptionist)
  then
    error(wrongState(machine: "status", current: "visited"))
```

## When it goes wrong

A move to a state the enum does not have:

```rr fails E1271
enum VisitStatus
  booked
  visited

aggregate Appointment
  id uuid
  status VisitStatus

  machine(status, [
    booked: [visited, cancelled],
  ])
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1271`.

## Try it

A visit may now **wait for payment** first: a state `awaitingPayment` that goes to `booked` when paid (`Paid()`) or to `cancelled` after 15 minutes. Make this test pass:

```rr from=docs:08-guide/appendix/e-answers.md
test "An unpaid visit is cancelled after 15 minutes"
  let a1 = new Appointment.Id
  given
    [a1].BookWithPayment(visitAt: visit).as(receptionist)
  when
    clock(+15m)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: cancelled)
```

Answer: [appendix E, 3.2](../appendix/e-answers.md#32-the-life-of-a-visit-state-machines).

Next: [waiting for another system](3-waiting-for-others.md).
