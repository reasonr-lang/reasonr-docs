# 3.1. Later: timers

## The task

A patient is reminded of the visit a day before it. If the visit is cancelled, no reminder comes.

## The tool

A **timer** runs a command of the record at a given time. `schedule` sets it and returns its identifier; `cancel` removes it.

```rr
role receptionist

value ReminderCount
  sent int

actor Patient
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?
  startsAt timestamp
  reminder Timer.Id?
  cancelled bool
  sent int

  command(receptionist) Book(forPatient Patient.Id, visitAt timestamp)
    let t = schedule(at: visitAt - 1d, run: remind())
    booked(patientId: forPatient, at: visitAt, timer: t)

  command(receptionist) Cancel()
    cancel(reminder)
    cancelledSet()

  command remind()
    reminded()
    remindPatient(appointmentId: id, startsAt: startsAt, to: patient)

  event booked(patientId Patient.Id, at timestamp, timer Timer.Id)
    patient = patientId
    startsAt = at
    reminder = timer

  event cancelledSet()
    cancelled = true
    reminder = none

  event reminded()
    sent = sent + 1

  notification remindPatient(appointmentId Appointment.Id, startsAt timestamp)

  query(receptionist) Reminders(appointmentId Appointment.Id) ReminderCount
    return ReminderCount(sent: [appointmentId]?.sent ?? 0)
```

## Read it

- `schedule(at: visitAt - 1d, run: remind())`: at a day before the visit, run the command `remind`. `1d` is a day; `2h`, `15m`, `30s` are others.
- `let t = ...`: the timer's identifier; the event keeps it in the field `reminder`, so the timer can be removed later.
- `cancel(reminder)`: removes the timer. Cancelling a timer that has already fired, or none, does nothing.
- `remind()`: an ordinary private command. It counts the reminder and sends a **notification** to the patient, `to: patient` ([lesson 6.1](../6-outside/1-notifications.md)).

## The limit and why

**There are no background jobs.** No "every night at 3, find all visits of tomorrow and send reminders". A timer belongs to one record and runs one command of it.

Why:

- **It is saved with the record.** The timer is set in the same unit of work as the booking: either both happen or neither. A booking never lacks its reminder, and a refused booking leaves no stray timer.
- **Its effects apply once.** If a server fails while a timer fires, the engine runs it again, and its changes apply exactly once.
- **No "find all" job to grow slow.** Ten visits or a million, each reminds itself.

When a timer belongs to a status, "cancel the visit if not paid in 15 minutes", a state machine sets and removes it for you ([lesson 3.2](2-state-machines.md)).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

A test moves the clock with `clock(...)`: every timer whose time comes fires.

```rr continue test
# file: remind.test.rr
let visit = now + 3d

test "A patient is reminded a day before"
  let a1 = new Appointment.Id
  let p1 = new Patient.Id
  given
    [a1].Book(forPatient: p1, visitAt: visit).as(receptionist)
  when
    clock(+49h)
  then
    notification(remindPatient(appointmentId: a1, startsAt: visit), to: p1)

test "A cancelled visit sends no reminder"
  let a1 = new Appointment.Id
  let p1 = new Patient.Id
  given
    [a1].Book(forPatient: p1, visitAt: visit).as(receptionist)
    [a1].Cancel().as(receptionist)
  when
    clock(+3d)
  then
    Appointment.Reminders(appointmentId: a1).as(receptionist).matches(sent: 0)
```

## When it goes wrong

A timer that runs a command of another record:

```rr fails E0402
aggregate Patient
  id uuid

  command remind()
    reminded()

  event reminded()

aggregate Appointment
  id uuid
  patient Patient.Id?

  command book()
    schedule(at: now + 1d, run: [patient].remind())
```

```text
error E0402: run: expected a call of a command of this entity
```

A timer always runs a command of its own record; that command may call others.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0402`.

## Try it

Remind a second time two hours before the visit, and cancel both reminders with the visit. Make this test pass:

```rr from=docs:08-guide/appendix/e-answers.md
test "Two reminders: a day and two hours before"
  let a1 = new Appointment.Id
  let p1 = new Patient.Id
  given
    [a1].Book(forPatient: p1, visitAt: visit).as(receptionist)
  when
    clock(+71h)
  then
    Appointment.Reminders(appointmentId: a1).as(receptionist).matches(sent: 2)
```

Answer: [appendix E, 3.1](../appendix/e-answers.md#31-later-timers).

Next: [the life of a visit: state machines](2-state-machines.md).
