# 4.1. Who may do what: roles and actors

## The task

- The reception may book any visit and cancel any.
- A patient may book for themselves and cancel only their own visits.
- Only the doctor of a visit may mark it as seen.

## The tool

Who may call a command or a query is written in the parentheses after `command` or `query`. Any one of the listed conditions is enough.

```rr
role receptionist

## A patient who signs in to the clinic's app
actor Patient
  id uuid

## A doctor who signs in to the doctor's desk
actor Doctor
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?
  doctor Doctor.Id?
  seen bool

  command(Patient) Book(withDoctor Doctor.Id)
    booked(patientId: me, doctorId: withDoctor)

  command(receptionist) BookFor(forPatient Patient.Id, withDoctor Doctor.Id)
    booked(patientId: forPatient, doctorId: withDoctor)

  command(patient, receptionist) Cancel()
    cancelled()

  command(doctor) Visit()
    visited()

  event booked(patientId Patient.Id, doctorId Doctor.Id)
    patient = patientId
    doctor = doctorId

  event cancelled()

  event visited()
    seen = true
```

## Read it

- `role receptionist`: a **role**, a kind of user. Roles come from signing in: an administrator gives a person the role.
- `actor Patient`: a record that is also a **user**. A patient's identifier is the identifier of the person who signs in.
- `command(Patient) Book(...)`: any patient may book. Inside, `me` is the calling patient.
- `command(patient, receptionist) Cancel()`: the patient **whose identifier is in the field `patient`**, or anyone with the role `receptionist`. Lowercase `patient` is the field; capitalized `Patient` is any patient.
- `command(doctor) Visit()`: only the doctor in the field `doctor`.
- No parentheses: anyone who has signed in.

## The limit and why

**Access is part of the model, and the engine checks it before the command runs.** A refused caller gets the error `forbidden`, and nothing happens.

Why:

- **One place.** "Who may cancel" is next to `Cancel`, not spread over screens, an API gateway and a hand-written check that one of them forgot.
- **The screens follow by themselves.** A button whose command the user may not call is not shown ([lesson 5.2](../5-interface/2-screens.md)); a whole app is admitted by the same parentheses, `app(Patient) MyClinic`.
- **The tests check it.** A step `.as(p2)` by another patient is refused like any other request.

Restricting which **records** a user may see, "a doctor sees only their own patients", is the next lesson.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: access.test.rr
test "A patient cancels their own visit"
  let p1 = new Patient.Id
  let d1 = new Doctor.Id
  let a1 = new Appointment.Id
  given
    [a1].Book(withDoctor: d1).as(p1)
  when
    [a1].Cancel().as(p1)

test "Only the doctor of the visit marks it seen"
  let p1 = new Patient.Id
  let d1 = new Doctor.Id
  let d2 = new Doctor.Id
  let a1 = new Appointment.Id
  given
    [a1].Book(withDoctor: d1).as(p1)
  when
    [a1].Visit().as(d2)
  then
    error(forbidden())
```

A `when` with no `then` passes when the step gives no error.

## When it goes wrong

A name in the parentheses that is neither a role, an actor nor a field:

```rr fails E0604
aggregate Appointment
  id uuid

  command(nurse) Visit()
    visited()

  event visited()
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0604`.

## Try it

A nurse (a role) may also mark a visit as seen, for a doctor who forgot. Answer: [appendix E, 4.1](../appendix/e-answers.md#41-who-may-do-what-roles-and-actors).

Next: [who sees what: scopes](2-scopes.md).
