# 2.1. Linking records: identifiers

## The task

An appointment is for one patient and with one doctor. The appointment's card shows whose it is.

## The tool

A record refers to another by its **identifier**, and each kind of record has its own identifier type: `Patient.Id`, `Doctor.Id`.

```rr
role receptionist

value AppointmentCard
  patient Patient.Id?
  doctor Doctor.Id?

aggregate Patient
  id uuid

aggregate Doctor
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?
  doctor Doctor.Id?

  command(receptionist) Book(forPatient Patient.Id, withDoctor Doctor.Id)
    booked(patientId: forPatient, doctorId: withDoctor)

  event booked(patientId Patient.Id, doctorId Doctor.Id)
    patient = patientId
    doctor = doctorId

  query(receptionist) Card(appointmentId Appointment.Id) AppointmentCard
    let a = [appointmentId]
    return AppointmentCard(patient: a?.patient, doctor: a?.doctor)
```

## Read it

- `patient Patient.Id?`: the appointment keeps the identifier of a patient, not the patient's name or a copy of the card.
- The field is optional (`?`): an identifier has no "empty" value, so before the appointment is booked there is no patient at all, and the type says so.
- `Book(forPatient Patient.Id, withDoctor Doctor.Id)`: the reception passes the two identifiers.

## The limit and why

**An identifier of one kind cannot stand for another.** Both are long random numbers inside, and still a `Doctor.Id` passed where a `Patient.Id` is expected is an error.

Why: mixing up identifiers is a classic, quiet mistake: the visit is booked for the wrong person and nobody notices until the person does. Here the compiler notices.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: book.test.rr
test "An appointment knows its patient and doctor"
  let p1 = new Patient.Id
  let d1 = new Doctor.Id
  let a1 = new Appointment.Id
  when
    [a1].Book(forPatient: p1, withDoctor: d1).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(patient: p1, doctor: d1)
```

## When it goes wrong

The two identifiers swapped:

```rr fails E0202
role receptionist

aggregate Patient
  id uuid

aggregate Doctor
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?

  command(receptionist) Book(withDoctor Doctor.Id)
    booked(patientId: withDoctor)

  event booked(patientId Patient.Id)
    patient = patientId
```

```text
error E0202: expected Patient.Id, got Doctor.Id
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0202`.

## Try it

Add the room: an aggregate `Room`, and a field `room Room.Id?` the reception sets with a command `AssignRoom(roomId Room.Id)`. Answer: [appendix E, 2.1](../appendix/e-answers.md#21-linking-records-identifiers).

Next: [another record in a command](2-another-record.md).
