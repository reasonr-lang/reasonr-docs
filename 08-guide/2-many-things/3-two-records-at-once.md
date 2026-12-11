# 2.3. Two records at once

## The task

A patient may hold at most three open visits. When a visit is booked, the patient's count of open visits grows; the fourth booking is refused, and then nothing is booked at all.

## The tool

A command calls another record's command, and both changes become **one unit of work**: they happen together or not at all.

```rr
role receptionist

value VisitCount
  open int

aggregate Patient
  id uuid
  openVisits int

  command openVisit()
    if openVisits >= 3
      tooManyVisits()
      return
    visitOpened()

  event visitOpened()
    openVisits = openVisits + 1

  error tooManyVisits

  query(receptionist) Visits(patientId Patient.Id) VisitCount
    return VisitCount(open: [patientId]?.openVisits ?? 0)

aggregate Appointment
  id uuid
  patient Patient.Id?

  command(receptionist) Book(forPatient Patient.Id)
    booked(patientId: forPatient)
    [forPatient].openVisit()

  event booked(patientId Patient.Id)
    patient = patientId
```

## Read it

1. `Book` raises its event `booked`.
2. Then it calls `[forPatient].openVisit()`: the patient's own command, which keeps the patient's own count.
3. On the fourth visit, `openVisit` raises `tooManyVisits`.
4. That error belongs to the whole request: the appointment's `booked` is cancelled too, and the visit is not booked.

## The limit and why

**Everything one request causes is one unit of work.** Every event of every record the request touched applies at its end, or none does.

Why: a clinic must never be left with a booked visit that the patient's count does not know about, or the other way round. In ordinary programs this takes "transactions" that a programmer must remember to open and close; here it is how every request works, and you cannot forget it.

Two rules follow:

- **Order does not matter for the outcome.** `Book` raised its event before calling the patient, and still nothing is booked when the patient refuses.
- **Errors are not for steering.** The appointment cannot "catch" the patient's error and do something else. If the appointment must react to the patient, the patient calls the appointment's command.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: book.test.rr
test "The fourth open visit is refused, and nothing is booked"
  let p1 = new Patient.Id
  given
    [new Appointment.Id].Book(forPatient: p1).as(receptionist)
    [new Appointment.Id].Book(forPatient: p1).as(receptionist)
    [new Appointment.Id].Book(forPatient: p1).as(receptionist)
  when
    [new Appointment.Id].Book(forPatient: p1).as(receptionist)
  then
    error(tooManyVisits())
    Patient.Visits(patientId: p1).as(receptionist).matches(open: 3)
```

## When it goes wrong

A command that calls itself through another record, A → B → A again, in a circle:

```rr fails E0401
aggregate Patient
  id uuid

  command ping(other Patient.Id)
    [other].ping(other: id)
```

The compiler refuses endless circles before they run.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0401`.

## Try it

When a visit is cancelled, the patient's count goes down: add `Cancel()` to the appointment and `closeVisit()` to the patient, so that this test passes:

```rr from=docs:08-guide/appendix/e-answers.md
test "A cancelled visit frees a place"
  let p1 = new Patient.Id
  let a1 = new Appointment.Id
  given
    [a1].Book(forPatient: p1).as(receptionist)
  when
    [a1].Cancel().as(receptionist)
  then
    Patient.Visits(patientId: p1).as(receptionist).matches(open: 0)
```

Answer: [appendix E, 2.3](../appendix/e-answers.md#23-two-records-at-once).

Next: [reading before acting](4-prepare.md).
