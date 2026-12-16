# 3.8. Visits by day: reports

## The task

The head of the clinic wants the visits and the money by day and by doctor, for any period she picks: last week, March, the whole year.

## The tool

A **report** is a query over the records' **events**: it groups their rows and counts and sums them. Nothing is counted when a visit happens; the events are already there.

```rr
role doctor
role admin

value Period
  from date
  to date

value DoctorDay
  day date
  doctor string
  visits int
  earned decimal

aggregate Visit
  id uuid
  done bool

  command(doctor) Finish(doctorName string, price decimal)
    finished(doctorName: doctorName, price: price)

  event finished(doctorName string, price decimal)
    done = true

  ## The visits and the money by day and doctor in a period, the last day first
  @mcp("The visits and the money by day and doctor in a period, the last day first")
  query(admin) ByDay(period Period, pageReq PageRequest, z zone = callerZone) page<DoctorDay>
    return [Visit.finished]
      .where(committedAt >= period.from.at(time"00:00", z) && committedAt < period.to.addDays(1).at(time"00:00", z))
      .group(day: committedAt.dateIn(z), doctor: doctorName)
      .sort(desc(day), doctor)
      .page(pageReq)
      .select(DoctorDay(day: day, doctor: doctor, visits: count(), earned: sum(price)))
```

## Read it

- `[Visit.finished]`: a row per `finished` event of every visit. Its columns are the event's parameters (`doctorName`, `price`) and `id`, `event` and `committedAt`.
- `.where(…)`: the rows of the period, its days counted in the zone `z`.
- `.group(day: …, doctor: …)`: a row of the answer per day and doctor. `committedAt.dateIn(z)` is the day in that zone.
- `count()` and `sum(price)`: the group's visits and money. `.select` builds the answer from the keys and these sums only.
- `z zone = callerZone`: the zone of the head's browser, unless she asks for another.

## The limit and why

**A report reads what the events carry, and nothing else.** It cannot read a visit's current fields or another record: the doctor's name is on the event, so the report can group by it. Decide what an event carries when you design it, thinking of the reports: an event cannot gain a field for the past, and a new parameter needs a default (`specialty string = ""`), which the old events read.

**The rows come a moment after the visit.** The engine writes them after commit, as it fills an asynchronous projection; a test reads them at once.

Why: the events already hold the whole history, so any period and any grouping is a query, not a counter you had to plan ([lesson 3.7](7-counters.md)) and that started counting only the day you added it.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: report.test.rr
let v1 = new Visit.Id
let v2 = new Visit.Id

test "Two visits of a doctor in a day"
  given
    [v1].Finish(doctorName: "Dr. Hayes", price: 80.00).as(doctor)
  when
    [v2].Finish(doctorName: "Dr. Hayes", price: 40.00).as(doctor)
  then
    Visit.ByDay(period: Period(from: today, to: today)).as(admin).contains(
      day: today,
      doctor: "Dr. Hayes",
      visits: 2,
      earned: 120.00,
    )
```

## When it goes wrong

- **E1703** `.select` reads a column, not a key or a sum: group by it, or sum it.
- **E1706** a grouped report without `.page`, `.limit` or a `stream` answer: every report is bounded, or downloaded whole.
- **E0219** in `[Visit.events]`: a parameter some event lacks may be `none`; check it first (`.where(price != none && …)`).

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

The year by month: group by `committedAt.monthIn(z)` and show the average price with `avg(price)`. Answer: [appendix E, 3.8](../appendix/e-answers.md#38-visits-by-day-reports).

Next: [part 4, people and access](../4-people/1-roles-and-actors.md).
