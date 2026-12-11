# 2.4. Reading before acting: prepare

## The task

The reception's list of visits shows the doctor's and the patient's names. A query searches only its own type ([lesson 2.6](6-search-and-lists.md)), so the visit keeps a copy of both names, taken when it is booked.

## The tool

A command cannot read another record's fields ([lesson 2.2](2-another-record.md)). What it needs from them, it reads **before** it runs, in a `prepare` block, by calling queries.

```rr
role receptionist

value PersonInfo
  name string

value VisitCard
  doctorName string
  patientName string

aggregate Doctor
  id uuid
  name string

  query info(doctorId Doctor.Id) PersonInfo
    return PersonInfo(name: [doctorId]?.name ?? "")

aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  query info(patientId Patient.Id) PersonInfo
    return PersonInfo(name: [patientId]?.name ?? "")

aggregate Appointment
  id uuid
  doctorName string
  patientName string

  command(receptionist) Book(withDoctor Doctor.Id, forPatient Patient.Id)
    prepare
      let d PersonInfo = Doctor.info(doctorId: withDoctor)
      let p PersonInfo = Patient.info(patientId: forPatient)
    booked(nameOfDoctor: d.name, nameOfPatient: p.name)

  event booked(nameOfDoctor string, nameOfPatient string)
    doctorName = nameOfDoctor
    patientName = nameOfPatient

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    let a = [appointmentId]
    return VisitCard(doctorName: a?.doctorName ?? "", patientName: a?.patientName ?? "")
```

## Read it

- `query info(...)`: a private query (small letter): only the model uses it. It returns what others may know about a doctor or a patient.
- `prepare`: the first thing in the command. It runs before the command itself.
- `let d PersonInfo = Doctor.info(doctorId: withDoctor)`: reads the doctor's name; in `prepare` every `let` says its type.
- The command's body sees `d` and `p` and copies the names into the visit.

## The limit and why

- **What `prepare` read is a snapshot, not a lock.** Between `prepare` and the command, the doctor may be renamed; the visit keeps the name it read. For a copy shown in a list that is right: it is even what a report wants, the name as it was at the visit.
- **A value a rule depends on is not taken from `prepare`.** The price of the visit, a free slot, "the doctor is not on leave" must be exact at the moment the visit is saved. Such a value is asked of the record that owns it, **with a command**: the doctor's command reads its own fee and passes it to the visit's command, and all of it is one unit of work ([lessons 2.2](2-another-record.md) and [2.3](3-two-records-at-once.md)). If the fee changes at the same moment, one of the two commands is run again on the new state, so the visit never gets an old price:

```rr aside test
role receptionist
role admin

value VisitPrice
  price decimal

aggregate Doctor
  id uuid
  fee decimal

  command(admin) SetFee(amount decimal)
    feeSet(amount: amount)

  event feeSet(amount decimal)
    fee = amount

  command quote(appointmentId Appointment.Id)
    [appointmentId].priced(amount: fee)

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  price decimal

  command(receptionist) Book(withDoctor Doctor.Id)
    booked(doctorId: withDoctor)
    [withDoctor].quote(appointmentId: id)

  command priced(amount decimal)
    feeTaken(amount: amount)

  event booked(doctorId Doctor.Id)
    doctor = doctorId

  event feeTaken(amount decimal)
    price = amount

  query(receptionist) Price(appointmentId Appointment.Id) VisitPrice
    return VisitPrice(price: [appointmentId]?.price ?? 0)

# file: price.test.rr
test "A visit takes the doctor's fee"
  let d1 = new Doctor.Id
  let a1 = new Appointment.Id
  given
    [d1].SetFee(amount: 80).as(admin)
  when
    [a1].Book(withDoctor: d1).as(receptionist)
  then
    Appointment.Price(appointmentId: a1).as(receptionist).matches(price: 80)
```

- **What `prepare` is for**: copies to show, and reads that take long, such as a question to another system ([lesson 6.4](../6-outside/4-external-queries.md)) or to another part of the system ([lesson 7.1](../7-growing/1-bounded-contexts.md)).
- **`prepare` only reads.** It calls queries, never commands.
- **A command with `prepare` is called from outside**, by a user, a test or a timer, not by another command: the reading must be over before the unit of work starts.

Why: the command itself stays fast and touches only its own records, while the reading, which may take longer, happens before it. If the request is repeated after a failure, the command runs again with the same prepared values, so the result is the same.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: book.test.rr
test "A visit shows the names of the doctor and the patient"
  let p1 = new Patient.Id
  let a1 = new Appointment.Id
  given
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  when
    [a1].Book(withDoctor: new Doctor.Id, forPatient: p1).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(patientName: "Anna Smith")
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

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1231`.

## Try it

Keep the doctor's specialty on the visit too: a `DoctorInfo` with the name and the specialty, and a field of the appointment. Answer: [appendix E, 2.4](../appendix/e-answers.md#24-reading-before-acting-prepare).

Next: [where a rule lives](5-where-a-rule-lives.md).
