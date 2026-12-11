# 6.1. Telling people: notifications

## The task

When a visit is booked, the patient sees "Booked" at once. When the reception cancels it, the patient is told, wherever they are in the app. Every receptionist on duty sees a new online booking appear.

## The tool

A **notification** is a message to people. By default it goes to whoever made the request; `to:` sends it to an actor, `to: role(...)` to everyone with a role.

```rr
role receptionist

actor Patient
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?

  command(Patient) Book()
    booked(patientId: me)
    visitBooked(appointmentId: id)
    newBooking(appointmentId: id, to: role(receptionist))

  command(receptionist) Cancel(reason string)
    cancelled()
    visitCancelled(appointmentId: id, reason: reason, to: patient)

  event booked(patientId Patient.Id)
    patient = patientId

  event cancelled()

  @title("Your visit is booked")
  notification visitBooked(appointmentId Appointment.Id)
  @title("Your visit is cancelled: {reason}")
  notification visitCancelled(appointmentId Appointment.Id, reason string)
  notification newBooking(appointmentId Appointment.Id)
```

## Read it

- `visitBooked(appointmentId: id)`: to the patient who booked, in the answer to their request.
- `newBooking(..., to: role(receptionist))`: to every receptionist signed in now.
- `visitCancelled(..., to: patient)`: to the patient of the visit, even though a receptionist made the request. If `patient` is empty, nobody is told.
- `@title(...)`: the text shown; `{reason}` is the notification's value.

## The limit and why

**A notification is not stored.** A patient who is not in the app when it is sent does not get it later. What must be kept is an event; what must reach a person who is away goes through another system, a text message or an e-mail ([lesson 6.2](2-external-systems.md)).

Why: a notification is "while you are here, look": quick and cheap. Mixing it with what must be remembered makes both worse.

Like events, notifications leave only if the request succeeds: a refused booking tells nobody it was booked.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: notify.test.rr
test "A cancelled visit is told to its patient"
  let p1 = new Patient.Id
  let a1 = new Appointment.Id
  given
    [a1].Book().as(p1)
  when
    [a1].Cancel(reason: "the doctor is away").as(receptionist)
  then
    notification(visitCancelled(appointmentId: a1, reason: "the doctor is away"), to: p1)

test "The reception sees a new booking"
  let p1 = new Patient.Id
  let a1 = new Appointment.Id
  when
    [a1].Book().as(p1)
  then
    notification(newBooking(appointmentId: a1), to: role(receptionist))
```

A test checks that a notification **was among** those sent: others may be sent too.

## When it goes wrong

A notification sent to something that is not an actor:

```rr fails E0209
aggregate Appointment
  id uuid
  note string

  command book()
    booked(appointmentId: id, to: note)

  notification booked(appointmentId Appointment.Id)
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0209`.

## Try it

Tell the patient "Your visit is tomorrow" a day before, from a timer ([lesson 3.1](../3-time/1-timers.md)): a timer has no person behind it, so the notification needs `to: patient`. Answer: [appendix E, 6.1](../appendix/e-answers.md#61-telling-people-notifications).

Next: [other systems](2-external-systems.md).
