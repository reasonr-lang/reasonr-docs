# Reports

A report counts and sums over many records: rides by day and class, a driver's week, the booking funnel. It reads the records' **events**, not their current state: the events hold the whole history, so any period and any grouping is one query, with no counter kept for it. RFC [§17.1](../06-specification/rfc/17-queries.md#171-aggregate-searches).

```rr
role admin

value Period
  from date
  to date

value DayRow
  day date
  classCode string
  booked int
  completed int
  revenue decimal

value StageRow
  stage string
  rides int

aggregate Ride
  id uuid
  classCode string
  fare decimal

  command(admin) Book(inClass string, at timestamp)
    booked(inClass: inClass, at: at)

  command(admin) Complete(amount decimal, at timestamp)
    completed(inClass: classCode, amount: amount, at: at)

  event booked(inClass string, at timestamp)
    classCode = inClass

  event completed(inClass string, amount decimal, at timestamp)
    fare = amount

  ## The rides by day and class in the user's zone, the last day first
  @mcp("The rides by day and class in the user's zone, the last day first")
  query(admin) Days(period Period, pageReq PageRequest, z zone = callerZone) page<DayRow>
    return [Ride.events]
      .where(at != none && at >= period.from.at(time"00:00", z) && at < period.to.addDays(1).at(time"00:00", z))
      .group(day: at.dateIn(z), classCode: inClass ?? "")
      .sort(desc(day), classCode)
      .page(pageReq)
      .select(DayRow(
        day: day,
        classCode: classCode,
        booked: count(if: event == "booked"),
        completed: count(if: event == "completed"),
        revenue: sum(amount, if: event == "completed"),
      ))

  ## How far the rides went: booked, then completed
  @mcp("How far the rides went: booked, then completed")
  query(admin) Funnel() list<StageRow>
    return [Ride.events]
      .group(stage: event)
      .sort(desc(countDistinct(id)))
      .limit(10)
      .select(StageRow(stage: stage, rides: countDistinct(id)))

  ## Every day and class, for a download
  @mcp(hidden)
  query(admin) Export(z zone = callerZone) stream<DayRow>
    return [Ride.events]
      .where(at != none)
      .group(day: at.dateIn(z), classCode: inClass ?? "")
      .select(DayRow(
        day: day,
        classCode: classCode,
        booked: count(if: event == "booked"),
        completed: count(if: event == "completed"),
        revenue: sum(amount, if: event == "completed"),
      ))

## The completed rides of a day by class, kept as they come
rollup RidesByDay from Ride.completed
  group day at.dateIn(zone"UTC"), classCode inClass
  rides count()
  revenue sum(amount)
```

## The rows

`[Ride.completed]` reads a row per `completed` event, `[Ride.events]` a row per event of every kind. A row's columns are the event's fields — a value object's fields each its own column, `price.amount` — and four of its own: `id`, the record's identifier; `event`, the event's name; `committedAt`, the time its unit of work committed; and `committedBy`, who made it — an actor (`Organization.Member:…`), a role, a system, a timer, with the real caller added when someone acted as another (`… impersonated by …`). `committedBy` is optional: a row written before 0.8.1 has none. So an audit log is a report: `[Agent.events].where(committedBy != none && committedAt >= since).group(who: committedBy, event: event)`. In `[Ride.events]` every field's column is optional — an event without it, now or added later, reads `none` there — so compare it with `none` first (`.where(at != none && at >= from)`): the rest of the filter, the groups and the aggregates read it as set. Or give a value instead: `inClass ?? ""`. A comparison with `none` is none and does not pass, as in SQL: a ride without a class is not counted by `inClass == "economy"`, and an optional parameter filters only when it is given, `(classCode == none || inClass == classCode)`. A sensitive field is never in a row.

The rows are written after commit, from the same stream asynchronous projections read. A query that passes `after` sees the rows of that position; the API's answers carry it.

## Groups and aggregates

- `.group(key: expr, …)` names its keys: a number, a string, a date or a time, an enumeration value or an identifier. Without `.group` the search is one value, the totals of every row.
- `count()`, `sum`, `avg`, `min`, `max`, `countDistinct` and `quantile(x, q)`, each with `if: cond` that counts the rows it passes. They are exact on every store.
- `.having(cond)` filters the groups, `.sort` orders them by keys and aggregates (`desc(sum(amount))`), and `.select(V(…))` builds each from its keys and aggregates.
- `at.dateIn(z)`, `hourIn`, `weekIn` and `monthIn` bucket a time in a zone. `callerZone` is the zone of the user's browser or phone; a parameter `z zone = callerZone` lets a caller ask for another.

## The answers

A grouped search ends with `.page(pageReq)` or `.limit(n ≤ 100)`, or its query returns `stream<V>`: every group, sent as the store reads them — the API answers NDJSON, CSV or XLSX, and a screen's `ExportButton` downloads it. A search that takes longer than `limits.analytics_page` (a stream: `analytics_stream`) is refused with `tooHeavy`: narrow it, or download it.

## Rollups

A `rollup` keeps a report's groups as the events come: a `group` line of named keys and its measures — `count()`, `sum`, `min`, `max`, `countDistinct`. `[RidesByDay]` reads them by name, may group them again, and answers at once however long the history: a dashboard. `reasonrd analytics check` compares a rollup with the same search over the rows, and `reasonrd analytics rebuild` takes the rows and the rollups anew from the event store.

## Events for reports

A report reads the events only, so an event carries what its reports will read: the class, the amount, the time of the fact, the names a report shows. A correction carries its change, not the new total, or a sum over the events counts it twice. A new field gets a default or is optional (E1102), and the events before it read that default: the past cannot gain a field.

## The stores

`analytics:` in `engine.yaml` names the store that keeps the rows: PostgreSQL (a schema per tenant), ClickHouse (a database per tenant, one wide table) or, in tests, the memory store. A caller's scopes count only the records whose current fields pass them; `reasonrd analytics bi` gives a tenant's BI tool a read-only user of its own rows.

## Why

- [Reports read events](../07-why/model.md#reports-read-events): any period and any grouping without a counter per report.

## In the guide

For product engineers, by task: [3.8. Rides by day: reports](../08-guide/3-time/8-reports.md).
