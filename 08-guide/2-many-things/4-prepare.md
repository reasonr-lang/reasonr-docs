# 2.4. Reading before acting: prepare

## The task

A booked visit shows the doctor's name and the price of the doctor's specialty, as they were when the visit was booked.

## The tool

A command cannot read another record's fields ([lesson 2.2](2-another-record.md)). What it needs from them, it reads **before** it runs, in a `prepare` block, by calling queries.

```rr
role receptionist
role admin

enum Specialty
  therapist
  surgeon

value DoctorInfo
  name string
  fee decimal

value VisitCard
  doctorName string
  price decimal

aggregate Doctor
  id uuid
  name string
  specialty Specialty

  command(admin) Hire(fullName string, field Specialty)
    hired(fullName: fullName, field: field)

  event hired(fullName string, field Specialty)
    name = fullName
    specialty = field

  query info(doctorId Doctor.Id) DoctorInfo
    let d = [doctorId]
    if d == none
      return DoctorInfo(name: "", fee: 0)
    if d.specialty == surgeon
      return DoctorInfo(name: d.name, fee: 120)
    return DoctorInfo(name: d.name, fee: 50)

aggregate Appointment
  id uuid
  doctorName string
  price decimal

  command(receptionist) Book(withDoctor Doctor.Id)
    prepare
      let d DoctorInfo = Doctor.info(doctorId: withDoctor)
    booked(nameOfDoctor: d.name, fee: d.fee)

  event booked(nameOfDoctor string, fee decimal)
    doctorName = nameOfDoctor
    price = fee

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    let a = [appointmentId]
    return VisitCard(doctorName: a?.doctorName ?? "", price: a?.price ?? 0)
```

## Read it

- `query info(...)`: a private query of the doctor (small letter): only the model uses it. It returns what others may know about a doctor.
- `prepare`: the first thing in the command. It runs before the command itself.
- `let d DoctorInfo = Doctor.info(doctorId: withDoctor)`: reads the doctor's info; in `prepare` every `let` says its type.
- The command's body sees `d` and copies the name and the fee into the visit.

## The limit and why

- **What `prepare` read is a snapshot, not a lock.** Between `prepare` and the command, someone may rename the doctor; the visit keeps the name it read. That is right for a copy shown on a card, and wrong for a rule that must always hold: "the doctor is not on leave" must be checked by the doctor itself, in its own command ([lesson 2.2](2-another-record.md)).
- **`prepare` only reads.** It calls queries, never commands.
- **A command with `prepare` is called from outside**, by a user, a test or a timer, not by another command: the reading must be over before the unit of work starts.

Why: the command itself stays fast and touches only its own records, while the reading, which may take longer, happens before it. If the request is repeated after a failure, the command runs again with the same prepared values, so the result is the same.

## Check it

```rr continue test
# file: book.test.rr
test "A visit shows the doctor and the price of the specialty"
  let d1 = new Doctor.Id
  let a1 = new Appointment.Id
  given
    [d1].Hire(fullName: "Dr. Grey", field: surgeon).as(admin)
  when
    [a1].Book(withDoctor: d1).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(doctorName: "Dr. Grey", price: 120)
```

## When it goes wrong

A `let` in `prepare` without its type:

```rr fails E1231
role receptionist

value DoctorInfo
  name string

aggregate Doctor
  id uuid
  name string

  query info(doctorId Doctor.Id) DoctorInfo
    return DoctorInfo(name: [doctorId]?.name ?? "")

aggregate Appointment
  id uuid
  doctorName string

  command(receptionist) Book(withDoctor Doctor.Id)
    prepare
      let d = Doctor.info(doctorId: withDoctor)
    booked(nameOfDoctor: d.name)

  event booked(nameOfDoctor string)
    doctorName = nameOfDoctor
```

## Try it

Keep the doctor's specialty on the visit too: add `specialty` to `DoctorInfo` and a field to the appointment. Answer: [appendix E, 2.4](../appendix/e-answers.md#24-reading-before-acting-prepare).

Next: [where a rule lives](5-where-a-rule-lives.md).
