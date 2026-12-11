# 3.4. Clinics in several cities

## The task

The chain has clinics in London and in New York. Each works from 9:00 to 18:00 local time. A patient in New York books "tomorrow at 10:00", and the reminder and the reception's day must agree on what that means.

## The tool

A moment is a `timestamp`: the same instant everywhere. Local dates and times are computed from it **for a time zone**, a `zone`.

```rr
role receptionist

value Local
  day date
  at time

aggregate Doctor
  id uuid
  zone zone

  command(receptionist) WorkIn(city zone)
    zoneSet(city: city)

  event zoneSet(city zone)
    zone = city

aggregate Appointment
  id uuid
  startsAt timestamp
  workZone zone

  command(receptionist) Book(visitAt timestamp, clinicZone zone)
    let local = visitAt.timeIn(clinicZone)
    if local < time"09:00" || local >= time"18:00"
      outsideHours()
      return
    booked(at: visitAt, city: clinicZone)

  event booked(at timestamp, city zone)
    startsAt = at
    workZone = city

  error outsideHours

  query(receptionist) LocalTime(appointmentId Appointment.Id) Local
    let a = [appointmentId]
    if a == none
      return Local(day: today, at: time"00:00")
    return Local(day: a.startsAt.dateIn(a.workZone), at: a.startsAt.timeIn(a.workZone))
```

## Read it

- `zone`: a time zone by its name, `zone"Europe/London"`, `zone"America/New_York"`.
- `visitAt.timeIn(clinicZone)`: the local time of day of the moment in that zone; `dateIn` gives the local date.
- `time"09:00"`: a time of day.
- In a test or a screen, a local date and time become a moment with `day.at(time"10:00", zone"America/New_York")`.

## The limit and why

**A moment is stored once, as an instant; local time is computed when needed.** There is no "10:00" without a zone.

Why: "10:00" in New York and "10:00" in London are five hours apart, and twice a year the clocks move. If a visit were stored as a local time, a reminder "a day before" would fire at the wrong hour for half the chain. An instant plus a zone is always right, and the zone database is built into the engine, so the answer depends on nothing outside.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: zones.test.rr
let newYork = zone"America/New_York"

test "10:00 in New York is within the clinic's hours"
  let a1 = new Appointment.Id
  let tomorrow = today.addDays(1)
  when
    [a1].Book(visitAt: tomorrow.at(time"10:00", newYork), clinicZone: newYork).as(receptionist)
  then
    Appointment.LocalTime(appointmentId: a1).as(receptionist).matches(day: tomorrow, at: time"10:00")

test "10:00 in London is 5:00 in New York, before the clinic opens"
  let a1 = new Appointment.Id
  when
    [a1].Book(visitAt: today.addDays(1).at(time"10:00", zone"Europe/London"), clinicZone: newYork).as(receptionist)
  then
    error(outsideHours())
```

## When it goes wrong

A zone that does not exist is refused when the request comes in, as an `invalidArgument`. In the model, mixing a date and a time without a zone is a type error:

```rr fails E0202
aggregate Appointment
  id uuid
  startsAt timestamp

  command book(day date)
    booked(at: day)

  event booked(at timestamp)
    startsAt = at
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0202`.

## Try it

Give the doctor's zone to the booking instead of passing it: read it in `prepare` from a doctor's query ([lesson 2.4](../2-many-things/4-prepare.md)). Answer: [appendix E, 3.4](../appendix/e-answers.md#34-clinics-in-several-cities).

Next: [who changed what: history](5-history.md).
