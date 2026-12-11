# 7.2. The administrator's report: projections

## The task

The administrator wants a report of the day's visits: the doctor's name and the price of each visit, sorted by doctor. The data comes from several records: the appointment, the doctor.

## The tool

A **projection** is a table made for reading. Its rows are written by commands, each row whole, and its queries search it like any record's.

```rr
role doctor
role admin

value ReportRow
  doctorName string
  price decimal

## A row per visit, for the administrator's report
projection VisitLog
  id Appointment.Id
  doctorName string
  day date
  price decimal

  index byDay(day, doctorName)

  query(admin) Report(onDay date, pageReq PageRequest) page<ReportRow>
    return [VisitLog]
      .where(day == onDay)
      .sort(doctorName)
      .page(pageReq)
      .select(ReportRow(doctorName: doctorName, price: price))

aggregate Appointment
  id uuid
  doctorName string
  day date
  price decimal
  seen bool

  command(admin) Book(nameOfDoctor string, onDay date, fee decimal)
    booked(nameOfDoctor: nameOfDoctor, onDay: onDay, fee: fee)

  command(doctor) Visit()
    seenSet()
    VisitLog(id: VisitLog.Id(id), doctorName: doctorName, day: day, price: price)

  event booked(nameOfDoctor string, onDay date, fee decimal)
    doctorName = nameOfDoctor
    day = onDay
    price = fee

  event seenSet()
    seen = true
```

## Read it

- `projection VisitLog` with `id Appointment.Id`: one row per appointment.
- `VisitLog(id: ..., doctorName: ..., day: ..., price: ...)` in the command: writes the row, all its fields. A second write of the same row replaces it.
- The appointment has the doctor's name already, copied at booking (in the clinic, by `prepare`, [lesson 2.4](../2-many-things/4-prepare.md)); so it has everything the row needs.
- `Report`: an ordinary query over the projection.

## The limit and why

- **A row is written whole, by one record that has all its data.** Every field is passed; a row cannot be half-updated by two records each writing its part.
- **No bulk updates.** "Rename the doctor in every row" is not one statement; each row is rewritten by its own appointment when something changes, or the report shows the name as it was at the visit, which for a report is usually right.
- **Deleting a row** is `delete(VisitLog.Id(id))`, the only deletion in the language.

Why: rows written whole, each with a version, can arrive in any order and be repeated, and the table still ends up right. That is what lets the engine keep projections in another store, a search engine for example, filled in the background after the visit is saved ([stores](../../03-engine/stores.md)).

When the report needs only the appointment's own fields, no projection is needed: a query on the appointments is enough ([lesson 2.6](../2-many-things/6-search-and-lists.md)).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: report.test.rr
test "A visit appears in the day's report"
  let a1 = new Appointment.Id
  given
    [a1].Book(nameOfDoctor: "Dr. Brown", onDay: today, fee: 50).as(admin)
  when
    [a1].Visit().as(doctor)
  then
    VisitLog.Report(onDay: today).as(admin).contains(doctorName: "Dr. Brown", price: 50)
```

## When it goes wrong

A row written without all its fields:

```rr fails E0305
projection VisitLog
  id Appointment.Id
  doctorName string
  price decimal

aggregate Appointment
  id uuid
  price decimal

  command visit()
    VisitLog(id: VisitLog.Id(id), price: price)
```

```text
error E0305: projection row 'VisitLog' is written whole: missing fields doctorName
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0305`.

## Try it

Keep cancelled visits in the report too, with a field `cancelled bool`: the appointment's `Cancel()` writes its row with `cancelled: true`. Answer: [appendix E, 7.2](../appendix/e-answers.md#72-the-administrators-report-projections).

Next: [one clinic of the chain is different](3-extensions.md).
