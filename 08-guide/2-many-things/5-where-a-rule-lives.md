# 2.5. Where a rule lives

## The task

Two patients must never get the same doctor at the same time, even when two receptionists press "book" at the same second.

## The tool

A rule about some data lives in the record that **owns** the data. The slots of a doctor's day belong to one record, the doctor's **schedule** for that day, and the schedule refuses a slot it has already given away.

```rr
role receptionist

value ScheduleKey
  doctor Doctor.Id
  day date

aggregate Doctor
  id uuid

## A doctor's day: the slots already taken
aggregate Schedule
  id ScheduleKey
  taken set<time>

  command take(slot time)
    if taken.contains(slot)
      slotTaken()
      return
    took(slot: slot)

  event took(slot time)
    taken = taken.with(slot)

  error slotTaken

aggregate Appointment
  id uuid
  doctor Doctor.Id?
  day date
  slot time

  command(receptionist) Book(withDoctor Doctor.Id, onDay date, at time)
    [Schedule.Id(ScheduleKey(doctor: withDoctor, day: onDay))].take(slot: at)
    booked(doctorId: withDoctor, visitDay: onDay, visitTime: at)

  event booked(doctorId Doctor.Id, visitDay date, visitTime time)
    doctor = doctorId
    day = visitDay
    slot = visitTime
```

## Read it

- `value ScheduleKey` / `id ScheduleKey`: a schedule is identified by a doctor and a day together, so there is exactly one schedule per doctor per day, made the first time someone books into it.
- `taken set<time>`: the times already given away. A `set` holds each value once.
- `Schedule.Id(ScheduleKey(doctor: withDoctor, day: onDay))`: the identifier of that doctor's schedule for that day.
- `take(slot: at)`: the schedule takes the slot or refuses with `slotTaken`, and then the whole booking is refused ([lesson 2.3](3-two-records-at-once.md)).

## The limit and why

**One record is the unit of consistency.** The engine guarantees that two requests never change the same record at the same time: if two receptionists book the same doctor's day at once, the engine runs one of them, then the other, which sees the slot taken and is refused.

That guarantee holds per record, so the question "where does this rule live" decides whether the rule holds:

- **In the schedule, it holds.** Both bookings must go through the one schedule record of that day.
- **In the appointment, it would not.** Each appointment is a record of its own: two new appointments do not see each other while they are being booked, and both would be sure the slot is free.

So when you write a rule "never two X at once", ask which record owns all the X, and make that record answer. In DDD terms, that record is the **aggregate**, the boundary of consistency. A record that needs parts with their own identity, as the offers of a ride, keeps them as [inner entities](../../02-language/inner-entities.md) inside it.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: book.test.rr
let tomorrow = today.addDays(1)

test "Two patients cannot take one slot"
  let d1 = new Doctor.Id
  given
    [new Appointment.Id].Book(withDoctor: d1, onDay: tomorrow, at: time"10:00").as(receptionist)
  when
    [new Appointment.Id].Book(withDoctor: d1, onDay: tomorrow, at: time"10:00").as(receptionist)
  then
    error(slotTaken())
```

Two receptionists at the same second can be tested too, with `meanwhile` ([lesson 8.2](../8-quality/2-races.md)).

## When it goes wrong

Nothing tells you that a rule lives in the wrong record: the code builds, and the tests that book one visit after another pass. This is why the question "who owns this data?" is asked at review, and why the test of two at once is worth writing.

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

When a visit is cancelled, its slot is free again: add `free(slot time)` to the schedule and `Cancel()` to the appointment. Answer: [appendix E, 2.5](../appendix/e-answers.md#25-where-a-rule-lives).

Next: [finding and listing](6-search-and-lists.md).
