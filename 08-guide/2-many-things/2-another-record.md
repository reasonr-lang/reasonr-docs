# 2.2. Another record in a command

## The task

A visit can be booked only with a doctor the clinic has, and not while the doctor is on leave.

## The tool

Inside a command, `[doctorId]` reaches the doctor's record **by its identifier**, for two things only: to check that it exists, and to call its commands.

```rr
role receptionist
role admin

aggregate Doctor
  id uuid
  onLeave bool

  command(admin) Hire()
    hired()

  command(admin) GoOnLeave()
    leaveStarted()

  ## A doctor accepts a booking unless on leave
  command acceptBooking()
    if onLeave
      doctorOnLeave()

  event hired()

  event leaveStarted()
    onLeave = true

  error doctorOnLeave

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
```

## Read it

- `if ![withDoctor]`: "if there is no such doctor". `!` is "not".
- `[withDoctor].acceptBooking()`: asks the doctor to accept the booking. `acceptBooking` starts with a small letter: it is private, for the model's own use.
- In `acceptBooking`, the doctor checks **its own** field `onLeave` and refuses with an error.
- An error raised by the doctor's command is an error of the whole request: the booking is cancelled, as if `Book` had raised it.

## The limit and why

**A command reaches another record only by identifier, and never reads its fields.** `Book` cannot write `if [withDoctor].onLeave`, and it cannot search: "find a free therapist" is not something a command can do.

Why:

- **The record that owns the data keeps the rule.** Whether the doctor accepts bookings is the doctor's business, decided in one place, next to the field. A second place that reads `onLeave` and decides for the doctor would sooner or later decide differently.
- **A command touches few records, and knows which.** The engine loads exactly those records, so a command takes microseconds, two commands on different records never wait for each other. When two commands change one record at the same moment (two receptionists edit one doctor's card), the engine saves one, and runs the other again on the record as it now is; that is safe, because a command decides only from what it reads. A search inside a command would read an unknown number of records and could see them change while it runs.
- **Reading is a separate job.** What a command needs to know about others comes as its arguments (the screen found the doctor with a query, [lesson 2.6](6-search-and-lists.md)) or is read before it runs, in `prepare` ([lesson 2.4](4-prepare.md)).

When a record may be missing and that is fine, `?.` calls it only if it exists: `[substitute]?.notify()` does nothing when there is no substitute.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: book.test.rr
test "A doctor on leave takes no bookings"
  let d1 = new Doctor.Id
  let a1 = new Appointment.Id
  given
    [d1].Hire().as(admin)
    [d1].GoOnLeave().as(admin)
  when
    [a1].Book(withDoctor: d1).as(receptionist)
  then
    error(doctorOnLeave())

test "A doctor the clinic does not have takes no bookings"
  let d1 = new Doctor.Id
  let a1 = new Appointment.Id
  when
    [a1].Book(withDoctor: d1).as(receptionist)
  then
    error(unknownDoctor())
```

## When it goes wrong

Reading the doctor's field from the appointment:

```rr fails E0217
role receptionist

aggregate Doctor
  id uuid
  onLeave bool

aggregate Appointment
  id uuid

  command(receptionist) Book(withDoctor Doctor.Id)
    let d = [withDoctor]
    if d?.onLeave ?? false
      doctorOnLeave()

  error doctorOnLeave
```

```text
error E0217: fields of Doctor are not available here: another entity can only be checked for existence and sent commands
```

The fix is the one above: the doctor answers for itself.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0217`.

## Try it

A doctor who has left the clinic (`Dismiss()`) takes no bookings either, with the error `doctorLeft`. Make this test pass:

```rr from=docs:08-guide/appendix/e-answers.md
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

Answer: [appendix E, 2.2](../appendix/e-answers.md#22-another-record-in-a-command).

Next: [two records at once](3-two-records-at-once.md).
