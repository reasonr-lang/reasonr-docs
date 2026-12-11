# 3.6. The doctor fell ill: many records at once

## The task

A doctor calls in sick for a day. Every visit of that day is cancelled, and each patient is told.

## The tool

A command changes its own record and calls a few others by identifier ([lesson 2.3](../2-many-things/3-two-records-at-once.md)). For "every visit of the day", a command starts a **fan-out**: it runs a command on every row of a query, each in a unit of work of its own.

```rr
role admin

value VisitRef
  appointmentId Appointment.Id

enum VisitStatus
  booked
  cancelled

actor Patient
  id uuid

aggregate Doctor
  id uuid

  command(admin) ReportSick(day date)
    fanout(over: Appointment.ofDoctorDay(doctorId: id, onDay: day), run: cancelForIllness())

aggregate Appointment
  id uuid
  patient Patient.Id?
  doctor Doctor.Id?
  day date
  status VisitStatus

  index byDoctorDay(doctor, day)

  command(admin) Book(forPatient Patient.Id, withDoctor Doctor.Id, onDay date)
    booked(patientId: forPatient, doctorId: withDoctor, visitDay: onDay)

  command cancelForIllness()
    if status == booked
      cancelled()
      doctorIll(appointmentId: id, to: patient)

  event booked(patientId Patient.Id, doctorId Doctor.Id, visitDay date)
    patient = patientId
    doctor = doctorId
    day = visitDay

  event cancelled()
    status = cancelled

  notification doctorIll(appointmentId Appointment.Id)

  query ofDoctorDay(doctorId Doctor.Id, onDay date, pageReq PageRequest) page<VisitRef>
    return [Appointment]
      .where(doctor == doctorId && day == onDay)
      .page(pageReq)
      .select(VisitRef(appointmentId: id))
```

## Read it

- `fanout(over: ..., run: ...)`: for every row of the query `ofDoctorDay`, run `cancelForIllness()` on that appointment.
- The query returns rows with the appointment's identifier, page by page.
- `cancelForIllness()` cancels a booked visit and tells its patient, `to: patient`. A visit already cancelled is left alone.

## The limit and why

**One visit per unit of work.** The fan-out starts after `ReportSick` is saved and goes through the rows a page at a time, each visit in its own unit of work.

Why:

- **One failure does not stop the rest.** If one visit cannot be cancelled, the other patients are still told; the failed one is kept for the engine's operators to look at.
- **It survives a restart.** The fan-out goes on from where it stopped.
- **No giant change.** A unit of work that changed ten thousand records would hold them all; instead each change is small and quick, and the rest of the clinic keeps working.

There are no bulk updates ("set status = cancelled where..."), for the same reason.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

In a test, the fan-out runs when the clock moves:

```rr continue test
# file: sick.test.rr
test "A sick doctor's visits are cancelled and the patients told"
  let d1 = new Doctor.Id
  let p1 = new Patient.Id
  let a1 = new Appointment.Id
  let day = today.addDays(1)
  given
    [a1].Book(forPatient: p1, withDoctor: d1, onDay: day).as(admin)
    [d1].ReportSick(day: day).as(admin)
  when
    clock(+1s)
  then
    notification(doctorIll(appointmentId: a1), to: p1)
```

## When it goes wrong

A fan-out over a query that does not return pages:

```rr fails E1280
role admin

value VisitRef
  appointmentId Appointment.Id

aggregate Appointment
  id uuid

  command noop()
    stayed()

  event stayed()

  query all() list<VisitRef>
    return [Appointment].limit(100).select(VisitRef(appointmentId: id))

aggregate Doctor
  id uuid

  command(admin) ReportSick()
    fanout(over: Appointment.all(), run: noop())
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1280`.

## Try it

Keep the fan-out's run on the doctor, so it can be stopped: `let r = fanout(...)` gives a `Fanout.Id`; save it in a field through an event, and add `StopCancelling()` that calls `cancelFanout(...)`. Answer: [appendix E, 3.6](../appendix/e-answers.md#36-the-doctor-fell-ill-many-records-at-once).

Next: [visits today: counters](7-counters.md).
