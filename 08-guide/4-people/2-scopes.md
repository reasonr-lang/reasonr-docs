# 4.2. Who sees what: scopes

## The task

A doctor sees only their own visits: in every list, on every card, in every search.

## The tool

A **scope** restricts what an actor's requests see and change, for one type of record. It returns `true` (everything), `false` (nothing) or a condition on the record's fields.

```rr
role receptionist

value VisitRow
  appointmentId Appointment.Id

actor Doctor
  id uuid

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  day date

  index byDoctorDay(doctor, day)

  command(receptionist) Book(withDoctor Doctor.Id, onDay date)
    booked(doctorId: withDoctor, visitDay: onDay)

  event booked(doctorId Doctor.Id, visitDay date)
    doctor = doctorId
    day = visitDay

  query(receptionist, Doctor) Day(onDay date, pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(day == onDay)
      .page(pageReq)
      .select(VisitRow(appointmentId: id))

## A doctor sees only their own visits
@default
scope OwnVisits(me Doctor) Appointment
  return doctor == me
```

## Read it

- `scope OwnVisits(me Doctor) Appointment`: when a doctor calls, appointments are restricted.
- `return doctor == me`: to those whose `doctor` is the calling doctor.
- `@default`: for every doctor, always.
- The query `Day` says nothing about doctors: a receptionist gets every visit of the day, a doctor only theirs.

## The limit and why

**A scope applies everywhere the actor reaches the type:** every search gets its condition, a card of a record outside it is "not found", a command on such a record is `forbidden`.

Why: the alternative is a `where doctor == me` in every query and a check in every command, and the day someone adds a query and forgets it, doctors see each other's patients. A scope is written once and cannot be forgotten.

Scopes can also be **granted**: "the doctors of the North branch see the branch's visits" is a scope an administrator gives to some people and not others. See [access](../../02-language/access.md).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: scope.test.rr
test "A doctor sees only their own visits of the day"
  let d1 = new Doctor.Id
  let d2 = new Doctor.Id
  let a1 = new Appointment.Id
  let a2 = new Appointment.Id
  let day = today.addDays(1)
  given
    [a1].Book(withDoctor: d1, onDay: day).as(receptionist)
    [a2].Book(withDoctor: d2, onDay: day).as(receptionist)
  when
    Appointment.Day(onDay: day).as(d1)
  then
    contains(appointmentId: a1)
    excludes(appointmentId: a2)
```

## When it goes wrong

A scope that searches:

```rr fails E1250
actor Doctor
  id uuid

aggregate Appointment
  id uuid
  doctor Doctor.Id?

value Row
  appointmentId Appointment.Id

@default
scope OwnVisits(me Doctor) Appointment
  let mine = [Appointment].limit(10).select(Row(appointmentId: id))
  return mine.count > 0
```

A scope reads only by identifier, so that it is fast enough to run on every request.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1250`.

## Try it

Let a head doctor (a role `headDoctor`, not an actor) see everything, while ordinary doctors keep seeing only their own. Answer: [appendix E, 4.2](../appendix/e-answers.md#42-who-sees-what-scopes).

Next: [roles set by the administrator](3-configurable-roles.md).
