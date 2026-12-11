# 2.6. Finding and listing

## The task

The reception sees the visits of a day in order of time. A receptionist may narrow the list: to one doctor, or to the visits from a time on, or leave both empty and see the whole day. The reception also finds a patient by a part of the name.

## The tool

A query searches the records of its own type with a chain: `.where` (which records), `.sort` (in what order), `.page` or `.limit` (how many), `.select` (what each row shows).

```rr
role receptionist

value VisitRow
  appointmentId Appointment.Id
  startsAt timestamp
  doctor Doctor.Id?

value PatientRow
  patientId Patient.Id
  name string

aggregate Doctor
  id uuid

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  day date
  startsAt timestamp

  index byDay(day, doctor, startsAt)
  index byDayTime(day, startsAt)

  command(receptionist) Book(withDoctor Doctor.Id, visitAt timestamp)
    booked(doctorId: withDoctor, at: visitAt)

  event booked(doctorId Doctor.Id, at timestamp)
    doctor = doctorId
    startsAt = at
    day = at.date

  query(receptionist) Day(onDay date, ofDoctor Doctor.Id?, since timestamp?, pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(day == onDay && doctor == ofDoctor? && startsAt >= since?)
      .sort(startsAt)
      .page(pageReq)
      .select(VisitRow(appointmentId: id, startsAt: startsAt, doctor: doctor))

aggregate Patient
  id uuid
  name string

  @text
  index byName(name)

  command(receptionist) Register(fullName string)
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  query(receptionist) Find(text string?) list<PatientRow>
    return [Patient]
      .where(byName.matches(text))
      .sort(name)
      .limit(20)
      .select(PatientRow(patientId: id, name: name))
```

## Read it

- `[Appointment]`: all appointments, the source of the search.
- `.where(day == onDay && …)`: the conditions, joined by `&&`, "and". Inside the chain, bare names are the record's fields, so `day` is the appointment's day and `onDay` the parameter.
- **`doctor == ofDoctor?`**: the question mark says "this condition is optional". `ofDoctor` is a parameter the receptionist may leave empty (its type `Doctor.Id?` may be `none`). When a doctor is chosen, the condition holds; when not, the engine drops the condition before it searches, as if it were never written.
- **`startsAt >= since?`**: the same for "from a time on": any comparison may be optional, not only "equals".
- `.sort(startsAt)`: by time; `desc(startsAt)` would be the latest first.
- `.page(pageReq)`: one page at a time; the screen asks for the next one when the user scrolls. The result is a `page<VisitRow>`.
- `.select(VisitRow(...))`: what a row shows; it comes last.
- `index byDay(day, doctor, startsAt)`: tells the database how to find these quickly; `byDayTime` serves the day without a doctor.
- `@text index byName(name)` and `.where(byName.matches(text))`: a search by words: "smi" finds "Anna Smith".
- `.limit(20)`: a short list instead of pages: `list<PatientRow>`.

What the receptionist chooses, and what the engine actually searches:

| Chosen on the screen | Searched |
|---|---|
| a day | `day == onDay` |
| a day and Dr. Brown | `day == onDay && doctor == Dr. Brown` |
| a day and "from 14:00" | `day == onDay && startsAt >= 14:00` |
| a day, Dr. Brown and "from 14:00" | all three |

## The limit and why

- **Every list is bounded**: by pages, or by `limit` up to 100. There is no "give me all": a screen or a partner that asks for a million rows slows the system for everybody.
- **A search should have an index.** Without one, the database reads every record; the compiler warns (W1240) and names the index to add.
- **Conditions are joined by "and"**, each comparing a field with a value. "Or", "not equal" and comparing two fields are not there: they cannot use an index. For "one of these", use a list: `status in [booked, visited]`.
- **An optional condition is `value?`, not "or".** Other languages write "the doctor is not chosen, or it is this doctor": `ofDoctor == none || doctor == ofDoctor`. The database must then plan one search for both cases before it knows which one comes, and such a plan reads everything. With `?` the engine drops the empty condition first, and the search that remains uses its index. The compiler turns the "or" into `doctor == ofDoctor?` for you (its fix of E0501).
- **The question mark is never implied.** A value that may be `none` without `?` is an error (E0504). Dropping a condition widens a search, and that is right for a filter the user left empty but dangerous for a value that must be there: "the members of my company", for someone who has no company, would show the members of every company. So you write `?` only on what the user may leave empty, and check the rest before the search.
- **A query searches only its own type: there is no join.** A join reads two kinds of records at once, and its cost grows with both: the screen that was fast with a hundred patients becomes slow with a million, and nobody notices in a review. Each kind of record may also live apart: in another part of the system or another database. Instead:
  - **copy** what a list shows into the record when it changes: the visit keeps the patient's name ([lesson 2.4](4-prepare.md));
  - **a projection**: a table made for one report, kept up to date by events ([lesson 7.2](../7-growing/2-projections.md));
  - **a query of one record asks another type's query** by the identifier it keeps: a visit's card calls `Doctor.info(doctorId: doctor)`, as `prepare` does in [lesson 2.4](4-prepare.md) ([what a query reads](../../02-language/queries.md#what-a-query-reads)).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: search.test.rr
let morning = today.addDays(1).at(time"09:00", zone"UTC")

test "The reception sees a doctor's day in order"
  let d1 = new Doctor.Id
  let d2 = new Doctor.Id
  let a1 = new Appointment.Id
  let a2 = new Appointment.Id
  given
    [a2].Book(withDoctor: d1, visitAt: morning + 1h).as(receptionist)
    [a1].Book(withDoctor: d1, visitAt: morning).as(receptionist)
    [new Appointment.Id].Book(withDoctor: d2, visitAt: morning).as(receptionist)
  when
    Appointment.Day(onDay: morning.date, ofDoctor: d1, since: none).as(receptionist)
  then
    contains(appointmentId: a1)
    contains(appointmentId: a2)

test "The reception sees the visits from a time on, of every doctor"
  let a1 = new Appointment.Id
  let a2 = new Appointment.Id
  given
    [a1].Book(withDoctor: new Doctor.Id, visitAt: morning).as(receptionist)
    [a2].Book(withDoctor: new Doctor.Id, visitAt: morning + 2h).as(receptionist)
  when
    Appointment.Day(onDay: morning.date, ofDoctor: none, since: morning + 1h).as(receptionist)
  then
    contains(appointmentId: a2)
    excludes(appointmentId: a1)

test "The reception finds a patient by a part of the name"
  let p1 = new Patient.Id
  given
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  when
    Patient.Find(text: "smi").as(receptionist)
  then
    contains(patientId: p1)
```

## When it goes wrong

A list without a bound:

```rr fails E0505
role receptionist

value PatientRow
  name string

aggregate Patient
  id uuid
  name string

  query(receptionist) All() list<PatientRow>
    return [Patient].select(PatientRow(name: name))
```

A parameter that may be empty, compared without `?`:

```rr fails E0504
role receptionist

value VisitRow
  startsAt timestamp

aggregate Appointment
  id uuid
  doctor string?
  startsAt timestamp

  index byDoctor(doctor, startsAt)

  query(receptionist) Mine(ofDoctor string?, pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(doctor == ofDoctor)
      .sort(startsAt)
      .page(pageReq)
      .select(VisitRow(startsAt: startsAt))
```

```text
error E0504: ofDoctor may be none: write ofDoctor? only if the user may leave it empty and the search may then return every record; if it must be there, check it is not none before the search
```

If the receptionist may leave the doctor empty, write `ofDoctor?`. If the doctor must be there, make the parameter `Doctor.Id` without `?`, or check it and return an error before the search.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0505`.

## Try it

Let the reception show only the visits of some statuses: add `status` to the appointment (an `enum` with `booked`, `visited`, `cancelled`, [lesson 2.8](8-values-and-enums.md)) and a parameter `statuses set<VisitStatus>?` to `Day`. Answer: [appendix E, 2.6](../appendix/e-answers.md#26-finding-and-listing).

Next: [one phone, one patient](7-uniqueness.md).
