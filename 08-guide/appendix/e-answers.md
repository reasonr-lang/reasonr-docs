# E. Answers to the exercises

Each answer is one way to do the exercise; the check builds it and runs its test. Yours may differ and be just as right: what matters is that the test passes.

## 0.3. Install and the loop

`name = fullNam` gives `error E0201: unknown name "fullNam"` with the place: the compiler does not know `fullNam`, and the hint names the closest names it knows.

## 0.4. How to read a model

`ChangePhone` checks that the new phone is in the international format, `+` and 10 to 14 digits, and refuses with `badPhone` otherwise. The patient may call it for themselves (`self`), and so may a receptionist.

## 1.1. A patient's card

```rr
## A person who comes to the clinic
aggregate Patient
  id uuid
  name string
  birthDate date
  phone string?
  policy string?
  email string?
  agreedToNews bool
```

`email` may be missing, so it is `string?`; the agreement is yes or no, `false` until the patient agrees.

## 1.2. Numbers and money

```rr test
role receptionist

value PriceCard
  price decimal
  priceWithTax decimal

aggregate Appointment
  id uuid
  price decimal
  priceWithTax decimal

  command(receptionist) SetPrice(amount decimal, discountPercent int)
    let discount = amount * decimal(discountPercent) / 100
    let total = round(amount - discount, 2)
    priced(total: total, withTax: round(total * 1.2, 2))

  event priced(total decimal, withTax decimal)
    price = total
    priceWithTax = withTax

  query(receptionist) Price(appointmentId Appointment.Id) PriceCard
    let a = [appointmentId]
    return PriceCard(price: a?.price ?? 0, priceWithTax: a?.priceWithTax ?? 0)

# file: price.test.rr
test "The price with a 20 % tax"
  let a1 = new Appointment.Id
  when
    [a1].SetPrice(amount: 49.90, discountPercent: 10).as(receptionist)
  then
    Appointment.Price(appointmentId: a1).as(receptionist).matches(price: 44.91, priceWithTax: 53.89)
```

The tax is computed from the rounded price, so the two numbers on the card agree: 44.91 × 1.2 = 53.892, rounded to 53.89.

## 1.3. Changing data: commands and events

```rr test
role receptionist

value PatientCard
  phone string
  policy string

aggregate Patient
  id uuid
  phone string
  policy string

  command(receptionist) ChangePhone(newPhone string)
    phoneChanged(number: newPhone)

  command(receptionist) SetPolicy(number string)
    policySet(policyNumber: number)

  event phoneChanged(number string)
    phone = number

  event policySet(policyNumber string)
    policy = policyNumber

  query(receptionist) Card(patientId Patient.Id) PatientCard
    let p = [patientId]
    return PatientCard(phone: p?.phone ?? "", policy: p?.policy ?? "")

# file: policy.test.rr
test "The reception sets a policy"
  let p1 = new Patient.Id
  when
    [p1].SetPolicy(number: "POL-1").as(receptionist)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(policy: "POL-1")
```

The event's parameter is `policyNumber`, not `number` or `policy`: `number` is the command's parameter, and `policy` is the field.

## 1.4. What a command sees

```rr test
role receptionist

aggregate Appointment
  id uuid
  startsAt timestamp
  previous timestamp?
  moves int

  command(receptionist) Move(newTime timestamp)
    if newTime == startsAt
      sameTime()
      return
    moved(from: startsAt, to: newTime)
    if after.moves > 3
      tooManyMoves()

  event moved(from timestamp, to timestamp)
    previous = from
    startsAt = to
    moves = moves + 1

  error tooManyMoves
  error sameTime

# file: move.test.rr
let first = timestamp"2027-03-01T10:00:00Z"

test "A move to the same time is refused"
  let a1 = new Appointment.Id
  given
    [a1].Move(newTime: first).as(receptionist)
  when
    [a1].Move(newTime: first).as(receptionist)
  then
    error(sameTime())
```

The check compares with `startsAt`, the time before this move, which is exactly what "the time the visit already has" means.

## 1.5. Refusing a request: errors

```rr test
role receptionist

aggregate Patient
  id uuid
  name string
  phone string

  command(receptionist) Register(fullName string, phoneNumber string)
    if fullName.trim() == ""
      nameRequired()
    if fullName.length > 100
      nameTooLong()
    if !phoneNumber.matches("[+][0-9]{{10,14}}")
      badPhone(given: phoneNumber)
    if hasErrors
      return
    registered(fullName: fullName.trim(), phoneNumber: phoneNumber)

  event registered(fullName string, phoneNumber string)
    name = fullName
    phone = phoneNumber

  error nameRequired
  @title("A name is at most 100 letters")
  error nameTooLong
  error badPhone(given string)

# file: register.test.rr
test "A name is at most 100 letters"
  let p1 = new Patient.Id
  when
    [p1].Register(fullName: "Anna Maria Smith-Jones-Williams-Brown-Taylor-Davies-Evans-Thomas-Johnson-Roberts-Walker-Wright-Robinson", phoneNumber: "+447700900001").as(receptionist)
  then
    error(nameTooLong())
```

## 1.6. Creating a record

```rr test
role receptionist

aggregate Patient
  id uuid
  name string
  archived bool

  command(receptionist) Register(fullName string)
    if [id]
      alreadyRegistered()
      return
    registered(fullName: fullName)

  command(receptionist) Archive()
    if ![id]
      notRegistered()
      return
    archivedSet()

  event registered(fullName string)
    name = fullName

  event archivedSet()
    archived = true

  error alreadyRegistered
  error notRegistered

# file: archive.test.rr
test "Only a registered patient is archived"
  let p1 = new Patient.Id
  when
    [p1].Archive().as(receptionist)
  then
    error(notRegistered())
```

Without the check, `Archive` on a new identifier would create a patient who is archived and has no name: a command on an unused identifier starts a new record.

## 1.7. Showing data: queries

```rr test
role receptionist

value ContactCard
  phone string?

aggregate Patient
  id uuid
  name string
  phone string?

  query(receptionist) Contact(patientId Patient.Id) ContactCard
    return ContactCard(phone: [patientId]?.phone)

# file: contact.test.rr
test "The contact of nobody is empty"
  let p1 = new Patient.Id
  when
    Patient.Contact(patientId: p1).as(receptionist)
  then
    matches(phone: none)
```

`[patientId]?.phone` is the phone when the patient exists and `none` when not; the value's `phone` may be missing, so `none` fits it.

## 1.8. Proving it works: tests

```rr test
role receptionist

value PatientCard
  name string

aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    registered(fullName: fullName.trim())

  event registered(fullName string)
    name = fullName

  query(receptionist) Card(patientId Patient.Id) PatientCard
    return PatientCard(name: [patientId]?.name ?? "")

# file: trim.test.rr
test "A name is stored without the spaces around it"
  let p1 = new Patient.Id
  when
    [p1].Register(fullName: "  Anna Smith  ").as(receptionist)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(name: "Anna Smith")
```

## 1.9. The first screen

```rr
role receptionist

value PatientRow
  patientId Patient.Id
  name string

value DoctorRow
  doctorId Doctor.Id
  name string

aggregate Patient
  id uuid
  name string

  index byName(name)

  command(receptionist) Register(fullName string)
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  query(receptionist) List(pageReq PageRequest) page<PatientRow>
    return [Patient]
      .sort(name)
      .page(pageReq)
      .select(PatientRow(patientId: id, name: name))

aggregate Doctor
  id uuid
  name string

  index byName(name)

  query(receptionist) List(pageReq PageRequest) page<DoctorRow>
    return [Doctor]
      .sort(name)
      .page(pageReq)
      .select(DoctorRow(doctorId: id, name: name))

@title("Patients")
screen Patients
  Form([new Patient.Id].Register, label: "New patient")
  Table(Patient.List)

@title("Doctors")
screen Doctors
  Table(Doctor.List)

@title("Reception")
app(receptionist) Reception
  Menu
    Patients
    Doctors
```

## 2.1. Linking records: identifiers

```rr
role receptionist

aggregate Room
  id uuid

aggregate Appointment
  id uuid
  room Room.Id?

  command(receptionist) AssignRoom(roomId Room.Id)
    roomAssigned(assigned: roomId)

  event roomAssigned(assigned Room.Id)
    room = assigned
```

## 2.2. Another record in a command

```rr test
role receptionist
role admin

aggregate Doctor
  id uuid
  onLeave bool
  left bool

  command(admin) Hire()
    hired()

  command(admin) GoOnLeave()
    leaveStarted()

  command(admin) Dismiss()
    dismissed()

  command acceptBooking()
    if left
      doctorLeft()
    if onLeave
      doctorOnLeave()

  event hired()

  event leaveStarted()
    onLeave = true

  event dismissed()
    left = true

  error doctorOnLeave
  error doctorLeft

aggregate Appointment
  id uuid
  doctor Doctor.Id?

  command(receptionist) Book(withDoctor Doctor.Id)
    if ![withDoctor]
      unknownDoctor()
      return
    [withDoctor].acceptBooking()
    booked(doctorId: withDoctor)

  event booked(doctorId Doctor.Id)
    doctor = doctorId

  error unknownDoctor

# file: book.test.rr
test "A doctor who left takes no bookings"
  let d1 = new Doctor.Id
  let a1 = new Appointment.Id
  given
    [d1].Hire().as(admin)
    [d1].Dismiss().as(admin)
  when
    [a1].Book(withDoctor: d1).as(receptionist)
  then
    error(doctorLeft())
```

The appointment did not change: the doctor's own command knows one more reason to refuse.

## 2.3. Two records at once

```rr test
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

  command closeVisit()
    visitClosed()

  event visitOpened()
    openVisits = openVisits + 1

  event visitClosed()
    openVisits = openVisits - 1

  error tooManyVisits

  query(receptionist) Visits(patientId Patient.Id) VisitCount
    return VisitCount(open: [patientId]?.openVisits ?? 0)

aggregate Appointment
  id uuid
  patient Patient.Id?

  command(receptionist) Book(forPatient Patient.Id)
    booked(patientId: forPatient)
    [forPatient].openVisit()

  command(receptionist) Cancel()
    cancelled()
    [patient]?.closeVisit()

  event booked(patientId Patient.Id)
    patient = patientId

  event cancelled()

# file: cancel.test.rr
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

`[patient]?.closeVisit()`: the field `patient` may be missing, so `?.` calls the patient only if there is one.

## 2.4. Reading before acting: prepare

```rr
role receptionist

enum Specialty
  therapist
  surgeon

value DoctorInfo
  name string
  field Specialty

value PersonInfo
  name string

aggregate Doctor
  id uuid
  name string
  specialty Specialty

  query info(doctorId Doctor.Id) DoctorInfo
    let d = [doctorId]
    return DoctorInfo(name: d?.name ?? "", field: d?.specialty ?? therapist)

aggregate Patient
  id uuid
  name string

  query info(patientId Patient.Id) PersonInfo
    return PersonInfo(name: [patientId]?.name ?? "")

aggregate Appointment
  id uuid
  doctorName string
  patientName string
  specialty Specialty

  command(receptionist) Book(withDoctor Doctor.Id, forPatient Patient.Id)
    prepare
      let d DoctorInfo = Doctor.info(doctorId: withDoctor)
      let p PersonInfo = Patient.info(patientId: forPatient)
    booked(nameOfDoctor: d.name, nameOfPatient: p.name, field: d.field)

  event booked(nameOfDoctor string, nameOfPatient string, field Specialty)
    doctorName = nameOfDoctor
    patientName = nameOfPatient
    specialty = field
```

## 2.5. Where a rule lives

```rr
role receptionist

value ScheduleKey
  doctor Doctor.Id
  day date

aggregate Doctor
  id uuid

aggregate Schedule
  id ScheduleKey
  taken set<time>

  command take(slot time)
    if taken.contains(slot)
      slotTaken()
      return
    took(slot: slot)

  command free(slot time)
    freed(slot: slot)

  event took(slot time)
    taken = taken.with(slot)

  event freed(slot time)
    taken = taken.without(slot)

  error slotTaken

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  day date
  slot time

  command(receptionist) Book(withDoctor Doctor.Id, onDay date, at time)
    [Schedule.Id(ScheduleKey(doctor: withDoctor, day: onDay))].take(slot: at)
    booked(doctorId: withDoctor, visitDay: onDay, visitTime: at)

  command(receptionist) Cancel()
    let d = doctor
    if d == none
      return
    [Schedule.Id(ScheduleKey(doctor: d, day: day))].free(slot: slot)
    cancelled()

  event booked(doctorId Doctor.Id, visitDay date, visitTime time)
    doctor = doctorId
    day = visitDay
    slot = visitTime

  event cancelled()
```

`let d = doctor` and `if d == none` / `return`: after the check, `d` is surely a doctor, so it can build the schedule's identifier.

## 2.6. Finding and listing

```rr
role receptionist

enum VisitStatus
  booked
  visited
  cancelled

value VisitRow
  appointmentId Appointment.Id
  startsAt timestamp
  status VisitStatus

aggregate Appointment
  id uuid
  day date
  startsAt timestamp
  status VisitStatus

  index byDay(day, status, startsAt)

  query(receptionist) Day(onDay date, statuses set<VisitStatus>?, pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(day == onDay && status in statuses?)
      .sort(startsAt)
      .page(pageReq)
      .select(VisitRow(appointmentId: id, startsAt: startsAt, status: status))
```

`status in statuses?` means "one of these statuses", and with `none`, the receptionist chose none, the condition is dropped: every status.

## 2.7. One phone, one patient

```rr
aggregate Room
  id uuid

aggregate Appointment
  id uuid
  room Room.Id?
  startsAt timestamp

  @unique(roomBusy)
  index byRoomTime(room, startsAt)

  error roomBusy
```

## 2.8. Values and lists of choices

```rr
role admin

## From one date to another, both included
value Period
  from date
  to date

  check(from <= to)

aggregate Doctor
  id uuid
  leave Period?

  command(admin) PlanLeave(period Period)
    leavePlanned(planned: period)

  event leavePlanned(planned Period)
    leave = planned
```

## 2.9. Computing the price: rules

```rr test
role receptionist

enum Specialty
  therapist
  dentist
  surgeon

value PriceCard
  price decimal

aggregate Appointment
  id uuid
  price decimal

  command(receptionist) Book(field Specialty, patientAge int)
    booked(fee: price(of: field, age: patientAge))

  event booked(fee decimal)
    price = fee

  rule price(of Specialty, age int) decimal
    let full decimal = 50
    if of == surgeon
      full = 120
    if of == dentist
      full = 80
    if age < 12
      return full / 2
    return full

  query(receptionist) Card(appointmentId Appointment.Id) PriceCard
    return PriceCard(price: [appointmentId]?.price ?? 0)

# file: price.test.rr
test "A child pays half"
  let a1 = new Appointment.Id
  when
    [a1].Book(field: dentist, patientAge: 8).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(price: 40)
```

## 3.1. Later: timers

```rr test
role receptionist

value ReminderCount
  sent int

actor Patient
  id uuid

aggregate Appointment
  id uuid
  startsAt timestamp
  reminders list<Timer.Id>
  sent int

  command(receptionist) Book(forPatient Patient.Id, visitAt timestamp)
    let early = schedule(at: visitAt - 1d, run: remind())
    let late = schedule(at: visitAt - 2h, run: remind())
    booked(at: visitAt, timers: [early, late])

  command(receptionist) Cancel()
    for t in reminders
      cancel(t)
    cancelled()

  command remind()
    reminded()

  event booked(at timestamp, timers list<Timer.Id>)
    startsAt = at
    reminders = timers

  event cancelled()
    reminders = []

  event reminded()
    sent = sent + 1

  query(receptionist) Reminders(appointmentId Appointment.Id) ReminderCount
    return ReminderCount(sent: [appointmentId]?.sent ?? 0)

# file: remind.test.rr
let visit = now + 3d

test "Two reminders: a day and two hours before"
  let a1 = new Appointment.Id
  let p1 = new Patient.Id
  given
    [a1].Book(forPatient: p1, visitAt: visit).as(receptionist)
  when
    clock(+71h)
  then
    Appointment.Reminders(appointmentId: a1).as(receptionist).matches(sent: 2)
```

## 3.2. The life of a visit: state machines

```rr test
role receptionist
role payments

enum VisitStatus
  awaitingPayment
  booked
  visited
  noShow
  cancelled

value VisitCard
  status VisitStatus

aggregate Appointment
  id uuid
  status VisitStatus

  machine(status, [
    awaitingPayment: [booked, cancelled],
    booked: [visited, noShow, cancelled],
  ])
  timeout(awaitingPayment, after: 15m, go: cancelled)

  command(receptionist) BookWithPayment(visitAt timestamp)
    booked(waiting: true)

  @when(awaitingPayment)
  command(payments) Paid()
    paid()

  event booked(waiting bool)

  event paid()
    status = booked

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(status: [appointmentId]?.status ?? awaitingPayment)

# file: pay.test.rr
let visit = now + 2d

test "An unpaid visit is cancelled after 15 minutes"
  let a1 = new Appointment.Id
  given
    [a1].BookWithPayment(visitAt: visit).as(receptionist)
  when
    clock(+15m)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: cancelled)
```

`awaitingPayment` is the first value of the enum, so a new visit starts in it. To start in another state, the booking's event sets `status`.

## 3.3. Waiting for another system

```rr
role receptionist
role payments

enum VisitStatus
  awaitingPayment
  booked
  cancelled

value VisitCard
  status VisitStatus
  reason string?

external(payments) Payments
  request charge(appointmentId Appointment.Id, amount decimal)

aggregate Appointment
  id uuid
  status VisitStatus
  reason string?

  @when(awaitingPayment)
  command(payments) Declined(why string)
    declined(why: why)

  event declined(why string)
    status = cancelled
    reason = why

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    let a = [appointmentId]
    return VisitCard(status: a?.status ?? awaitingPayment, reason: a?.reason)
```

## 3.4. Clinics in several cities

```rr
role receptionist

value DoctorZone
  zone zone

aggregate Doctor
  id uuid
  zone zone

  query zoneOf(doctorId Doctor.Id) DoctorZone
    return DoctorZone(zone: [doctorId]?.zone ?? zone"UTC")

aggregate Appointment
  id uuid
  startsAt timestamp
  workZone zone

  command(receptionist) Book(withDoctor Doctor.Id, visitAt timestamp)
    prepare
      let d DoctorZone = Doctor.zoneOf(doctorId: withDoctor)
    let local = visitAt.timeIn(d.zone)
    if local < time"09:00" || local >= time"18:00"
      outsideHours()
      return
    booked(at: visitAt, city: d.zone)

  event booked(at timestamp, city zone)
    startsAt = at
    workZone = city

  error outsideHours
```

## 3.5. Who changed what: history

```rr
role receptionist

aggregate Appointment
  id uuid
  startsAt timestamp

  command(receptionist) Move(newTime timestamp)
    moved(to: newTime)

  @title("Moved")
  event moved(to timestamp)
    startsAt = to
```

## 3.6. The doctor fell ill: many records at once

```rr
role admin

value VisitRef
  appointmentId Appointment.Id

aggregate Doctor
  id uuid
  cancelling Fanout.Id?

  command(admin) ReportSick(day date)
    let r = fanout(over: Appointment.ofDoctorDay(doctorId: id, onDay: day), run: cancelForIllness())
    reportedSick(run: r)

  command(admin) StopCancelling()
    let r = cancelling
    if r == none
      return
    cancelFanout(r)
    stopped()

  event reportedSick(run Fanout.Id)
    cancelling = run

  event stopped()
    cancelling = none

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  day date

  index byDoctorDay(doctor, day)

  command cancelForIllness()
    cancelled()

  event cancelled()

  query ofDoctorDay(doctorId Doctor.Id, onDay date, pageReq PageRequest) page<VisitRef>
    return [Appointment]
      .where(doctor == doctorId && day == onDay)
      .page(pageReq)
      .select(VisitRef(appointmentId: id))
```

## 3.7. Visits today: counters

```rr
role doctor

aggregate ClinicDay
  id string
  visits int
  earned decimal

  command(doctor) Count(price decimal)
    counted(price: price)

  event counted(price decimal)
    visits = visits + 1
    earned = earned + price
```

## 3.8. Visits by day: reports

```rr
role doctor
role admin

value Period
  from date
  to date

value DoctorMonth
  month date
  doctor string
  visits int
  averagePrice decimal?

aggregate Visit
  id uuid
  done bool

  command(doctor) Finish(doctorName string, price decimal)
    finished(doctorName: doctorName, price: price)

  event finished(doctorName string, price decimal)
    done = true

  ## The visits and the average price by month and doctor in a period
  @mcp("The visits and the average price by month and doctor in a period")
  query(admin) ByMonth(period Period, pageReq PageRequest, z zone = callerZone) page<DoctorMonth>
    return [Visit.finished]
      .where(committedAt >= period.from.at(time"00:00", z) && committedAt < period.to.addDays(1).at(time"00:00", z))
      .group(month: committedAt.monthIn(z), doctor: doctorName)
      .sort(desc(month), doctor)
      .page(pageReq)
      .select(DoctorMonth(month: month, doctor: doctor, visits: count(), averagePrice: avg(price)))
```

## 4.1. Who may do what: roles and actors

```rr
role nurse

actor Doctor
  id uuid

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  seen bool

  command(doctor, nurse) Visit()
    visited()

  event visited()
    seen = true
```

## 4.2. Who sees what: scopes

A scope applies to callers who are **doctors**, the actor. A head doctor who signs in with the role `headDoctor` is not restricted by it, so it is enough to admit the role to the query:

```rr
role receptionist
role headDoctor

value VisitRow
  appointmentId Appointment.Id

actor Doctor
  id uuid

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  day date

  index byDay(day)

  query(receptionist, Doctor, headDoctor) Day(onDay date, pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(day == onDay)
      .page(pageReq)
      .select(VisitRow(appointmentId: id))

@default
scope OwnVisits(me Doctor) Appointment
  return doctor == me
```

## 4.3. Roles set by the administrator

```rr test
role admin

value VisitCard
  cancelled bool

aggregate StaffRole(std.Role<admin>)
  id uuid

@configurable
actor Staff(std.HasRoles<StaffRole, admin>)
  id uuid

aggregate Appointment
  id uuid
  cancelled bool

  command(Staff) Cancel()
    cancelledSet()

  event cancelledSet()
    cancelled = true

  query(Staff) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(cancelled: [appointmentId]?.cancelled ?? false)

## The reception desk: everything a senior receptionist does with visits
permissions(Desk, [Appointment.Cancel, Appointment.Card])

# file: roles.test.rr
test "A role with the desk group cancels"
  let senior = new StaffRole.Id
  let s1 = new Staff.Id
  let a1 = new Appointment.Id
  given
    [senior].Define(roleName: "Senior receptionist", rolePermissions: [Desk], roleScopes: []).as(admin)
    [s1].AssignRoles(assigned: [senior]).as(admin)
  when
    [a1].Cancel().as(s1)
  then
    Appointment.Card(appointmentId: a1).as(s1).matches(cancelled: true)
```

## 4.4. Sensitive data and "forget me"

```rr test
role receptionist

value PatientCard
  birthDate date?

actor Patient
  id uuid
  @sensitive birthDate date?

  command(receptionist) Register(@sensitive born date)
    registered(born: born)

  command(self, receptionist) Forget()
    forget(id)

  event registered(@sensitive born date?)
    birthDate = born

  query(receptionist) Card(patientId Patient.Id) PatientCard
    return PatientCard(birthDate: [patientId]?.birthDate)

# file: forget.test.rr
test "A forgotten patient has no date of birth"
  let p1 = new Patient.Id
  given
    [p1].Register(born: date"1990-05-17").as(receptionist)
  when
    [p1].Forget().as(p1)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(birthDate: none)
```

## 5.1. An app per audience

```rr
actor Doctor
  id uuid

value VisitRow
  appointmentId Appointment.Id
  startsAt timestamp

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  startsAt timestamp

  index byDoctor(doctor, startsAt)

  query(Doctor) Mine(pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(doctor == me)
      .sort(startsAt)
      .page(pageReq)
      .select(VisitRow(appointmentId: id, startsAt: startsAt))

@title("My visits")
screen DoctorVisits
  Table(Appointment.Mine)

@title("Doctor's desk") @language(en)
app(Doctor) DoctorDesk
  Menu
    DoctorVisits
```

## 5.2. A screen

```rr
role receptionist
role doctor

enum VisitStatus
  booked
  visited
  cancelled

value VisitCard
  status VisitStatus

aggregate Appointment
  id uuid
  status VisitStatus

  @when(booked)
  command(receptionist) Cancel(reason string)
    cancelled(reason: reason)

  @when(booked)
  command(doctor) Visit()
    visited()

  event cancelled(reason string)
    status = cancelled

  event visited()
    status = visited

  query(receptionist, doctor) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(status: [appointmentId]?.status ?? booked)

@title("Visit")
screen Visit(appointmentId Appointment.Id)
  Card(Appointment.Card)
    Actions
      Edit(Appointment.Cancel)
      Confirm(Appointment.Visit, label: "Mark as seen")
```

`Confirm` is a button that asks "are you sure?": the command has no parameters to fill.

## 5.3. Words on the screen

```rr
aggregate Schedule
  id uuid

  error slotTaken

texts de
  Schedule.slotTaken "Diese Zeit ist belegt"
```

## 5.4. When the block you need does not exist

```rr
role receptionist

## A rating from one to five stars
primitive Stars
  binds(field int)

value VisitCard
  rating int

aggregate Appointment
  id uuid
  rating int

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(rating: [appointmentId]?.rating ?? 0)

@title("Visit")
screen Visit(appointmentId Appointment.Id)
  Card(Appointment.Card)
    rating(Stars)
```

## 5.5. Testing through the screens

"The reception cancels a visit" fails: the reception has no other place to cancel a visit, so the step reports "the action is not available in the UI". Put the button back, or put it somewhere else the receptionist can reach.

## 5.6. The same lines on many screens

```rr skip
@title("Doctor")
screen DoctorPage(doctorId Doctor.Id) = CardPage(Doctor.Card)
  slot Fields
    name
```

The card is live (`CardPage` reads it so) and has no actions: the `Actions` slot left out is not drawn.

## 5.7. Guiding a person through the app

```rr skip
feature reminders(since: date"2026-12-22")

tour WhatIsNew(receptionist) in Reception
  when feature reminders
  step Today at Appointment.Day "Visits now get a reminder the day before"
```

The tour starts for a receptionist once the flag turns on for them; the help menu lists it after.

## 6.1. Telling people: notifications

```rr
role receptionist

actor Patient
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?
  startsAt timestamp

  command(receptionist) Book(forPatient Patient.Id, visitAt timestamp)
    schedule(at: visitAt - 1d, run: remind())
    booked(patientId: forPatient, at: visitAt)

  command remind()
    visitTomorrow(appointmentId: id, to: patient)

  event booked(patientId Patient.Id, at timestamp)
    patient = patientId
    startsAt = at

  @title("Your visit is tomorrow")
  notification visitTomorrow(appointmentId Appointment.Id)
```

## 6.2. Other systems

```rr
role receptionist
role payments

external Sms
  request send(@sensitive phone string, text string)

actor Patient
  id uuid
  @sensitive phone string?

  command depositDeclined()
    if phone != none
      Sms.send(phone: phone, text: "Your deposit was declined: please call the clinic")

aggregate Appointment
  id uuid
  patient Patient.Id?

  command(payments) Declined(reason string)
    declined(reason: reason)
    [patient]?.depositDeclined()

  event declined(reason string)
```

The appointment does not know the phone: it asks the patient, who does.

## 6.3. Testing without the real system: fakes

```rr
role payments

external(payments) Payments
  request charge(appointmentId Appointment.Id, amount decimal)

aggregate Appointment
  id uuid
  paid bool

  command(payments) Paid()
    paidSet()

  event paidSet()
    paid = true

# file: payments.fake.rr
fake Payments
  request charge(appointmentId Appointment.Id, amount decimal)
    schedule(at: now + 5s, run: answer(appointmentId: appointmentId))

  command answer(appointmentId Appointment.Id)
    [appointmentId].Paid()
```

A test then moves the clock, `when clock(+5s)`, to see the payment arrive.

## 6.4. Asking another system before acting

```rr
role receptionist
role insurer

value Coverage
  share decimal

external(insurer) Insurer
  query covers(policy string) Coverage

aggregate Appointment
  id uuid
  price decimal

  command(receptionist) Book(policy string)
    prepare
      let c Coverage = Insurer.covers(policy: policy)
    let full decimal = 50
    booked(fee: round(full * (1 - c.share), 2))

  event booked(fee decimal)
    price = fee
```

## 6.5. An API for partners

A default: `withPrice bool = false`. An old partner does not send it and gets what it always got; a new parameter without a default is refused by `reasonr check` (E1105).

## 6.6. AI agents of the users

In `src/contexts/Clinic/model/doctor.rr`, the parameter gets its own description:

```rr skip
  @mcp("Hires a doctor with their full name, specialty and the time zone they work in.")
  command(admin) Hire(fullName string, field Specialty, @mcp("A time zone such as Europe/London, not a city") workZone zone)
```

In `src/contexts/Billing/invoice.rr`, the command is kept from agents; people still call it from the app:

```rr skip
  @mcp(hidden)
  command(admin) MarkPaid()
```

## 7.1. Billing apart from the clinic

Billing's ACL, `src/contexts/Billing/clinic.acl.rr`, gets a second reaction, and the invoice a command to cancel itself:

```rr skip
acl Clinic
  on Clinic.Appointment.visited
    [Invoice.Id(id)].issue(sum: fee)

  ## A cancelled visit cancels its invoice, if one was issued
  on Clinic.Appointment.cancelled
    [Invoice.Id(id)]?.cancelInvoice()
```

`?.` calls the invoice only if it exists: a visit cancelled before it happened has none. The clinic does not change at all.

## 7.2. The administrator's report: projections

```rr
role receptionist

projection VisitLog
  id Appointment.Id
  doctorName string
  day date
  price decimal
  cancelled bool

aggregate Appointment
  id uuid
  doctorName string
  day date
  price decimal

  command(receptionist) Cancel()
    VisitLog(id: VisitLog.Id(id), doctorName: doctorName, day: day, price: price, cancelled: true)
```

The visit's own write passes `cancelled: false`: a row is written whole, every field each time, unless a field is optional or declared with a default, `cancelled bool = false`.

## 7.3. One clinic of the chain is different

The base needs a rule for the discount, called where the price is computed:

```rr skip
  ## A discount on the price for this patient; none in the base clinic
  rule discount(fee decimal, age int) decimal
    return 0
```

and Southside's extension, `src/extensions/southside/contexts/Clinic/appointment.rr`:

```rr skip
extend Appointment
  rule discount(fee decimal, age int) decimal
    if age < 12
      return round(fee / 2, 2)
    return 0
```

The base must know the patient's age to pass it: the rule's signature is the agreement between the base and its extensions.

## 7.4. Shipping before it is finished: feature flags

```rr
role receptionist

## Booking with a card payment, tried in one clinic first
feature onlinePrepayment(since: date"2027-01-10")

aggregate Appointment
  id uuid
  byCard bool

  command(receptionist) BookByCard()
    if !onlinePrepayment
      cardsNotYet()
      return
    booked()

  event booked()
    byCard = true

  error cardsNotYet
```

## 7.5. Changing a model in production

Nothing old may go: the stored history holds a year of `phoneChanged` events, and a record is rebuilt from them. So the event keeps its name and its parameters. If the meaning has changed, declare a new event, `phoneUpdated`, raise it from now on, and keep `phoneChanged` for the past; a new parameter of an existing event needs a default.

## 7.6. Reuse: traits and modules

```rr
role admin

trait Archivable
  archived bool

  command(admin) Archive()
    archivedSet(flag: true)

  command(admin) Restore()
    archivedSet(flag: false)

  event archivedSet(flag bool)
    archived = flag

aggregate Room(Archivable)
  id uuid

aggregate Service(Archivable)
  id uuid
```

## 8.1. Tests at every level, and what they miss

```rr skip
test "A patient registers once"
  let p1 = new Patient.Id
  given
    [p1].Register(fullName: "Anna Smith", phoneNumber: "+447700900001").as(p1)
  when
    [p1].Register(fullName: "Anna Smith", phoneNumber: "+447700900009").as(p1)
  then
    error(alreadyRegistered())
```

It is in the clinic's [`patient.test.rr`](../../examples/clinic/src/contexts/Clinic/tests/patient.test.rr). The second registration has another phone, so that the only error is `alreadyRegistered`, not `phoneTaken` too.

## 8.2. Two people at once

The test fails: the booking succeeds, and the report says the expected error `blockedNow` was not raised. The `prepare` check saw an active patient, and nothing checked again.

## 8.3. Demo data

Nothing happens to them at once. The demo's time is shifted, not replayed: each request of the demo runs a week back, `today` included, so the visits are booked for the days after that week-old `today`, and their timers keep the demo's offset. A no-show timer due "30 minutes after the visit" in the demo's time fires that long in real time after the demo's moment, not at once. To see visits already marked, the demo moves its own clock past them, `clock(+6d)`, before it ends.

## 8.4. Will it hold the load

`stats.rejected * 100 <= stats.calls`: refusals by the model are `rejected`, every call is counted in `calls`.

## 8.5. Reading the compiler

So that `name = fullName` reads without doubt: the left side is always the field and the right side the value passed, in every command and event.

## 8.6. Acceptance by a person

`@title("See the patient")` above `command(doctor) Visit()`: the doctor's step then reads "Dr. Brown: See the patient".
