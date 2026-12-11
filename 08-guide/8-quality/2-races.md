# 8.2. Two people at once

## The task

A blocked patient cannot book. The booking checks the patient in `prepare`; but between that check and the booking, a receptionist may block the patient. The booking must still be refused.

## The tool

The booking checks twice: in `prepare`, for the usual case and a clear error, and in the unit of work, by asking the patient's own command, for the race. A test makes the race happen on purpose with `meanwhile`.

```rr
role receptionist

value PatientStatus
  blocked bool

actor Patient
  id uuid
  blocked bool

  command(receptionist) Block()
    blockedSet()

  command confirmActive()
    if blocked
      blockedNow()

  event blockedSet()
    blocked = true

  @title("The patient was blocked a moment ago")
  error blockedNow

  query status(patientId Patient.Id) PatientStatus
    return PatientStatus(blocked: [patientId]?.blocked ?? false)

aggregate Appointment
  id uuid
  patient Patient.Id?

  command(receptionist) Book(forPatient Patient.Id)
    prepare
      let s PatientStatus = Patient.status(patientId: forPatient)
    if s.blocked
      patientBlocked()
      return
    [forPatient].confirmActive()
    booked(patientId: forPatient)

  event booked(patientId Patient.Id)
    patient = patientId

  error patientBlocked
```

## Read it

- `prepare` reads the patient's status: a snapshot ([lesson 2.4](../2-many-things/4-prepare.md)).
- `if s.blocked`: the usual case, a patient blocked long ago, refused at once.
- `[forPatient].confirmActive()`: the patient checks **its own** field, now, in the same unit of work. If it was blocked after `prepare` read it, `blockedNow` refuses the booking.

## The limit and why

**What `prepare` read may be old by the time the command acts.** A rule that must hold is checked again by the record that owns the data ([lesson 2.5](../2-many-things/5-where-a-rule-lives.md)).

Why: races are the bugs nobody reproduces: they happen once a month, under load, and vanish when someone looks. `meanwhile` turns one into an ordinary test that fails every time until it is fixed.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: race.test.rr
test "A patient blocked during the booking is refused"
  let p1 = new Patient.Id
  let a1 = new Appointment.Id
  when
    [a1].Book(forPatient: p1).as(receptionist)
    meanwhile
      [p1].Block().as(receptionist)
  then
    error(blockedNow())
```

- `meanwhile`, right after the `when` command: the command runs its `prepare`, then the `meanwhile` steps run, then the command's unit of work runs on what `prepare` read.
- Without `[forPatient].confirmActive()`, this test fails: the booking would go through for a blocked patient.

## When it goes wrong

`meanwhile` after a command without `prepare`: there is no gap to put anything in.

```text
error E0806: Do has no prepare: nothing it checks can go out of date, so meanwhile's steps would just run before it — write them in given
```

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

Remove `[forPatient].confirmActive()` from `Book` and run the test: what does the report say? Answer: [appendix E, 8.2](../appendix/e-answers.md#82-two-people-at-once).

Next: [demo data](3-demo-data.md).
