## 17. Queries

A query is a method of an entity or projection that reads data and returns **only a value object**, a `page<value object>` or a `list<value object>`. The other possible outcome is an error list.

1. **Public** queries (capitalized) are available through the API and UI. **Private** ones (lowercase) — only to other queries, including queries of other entities and projections.
2. A query belongs to the **type**, not to an instance: `Order.Card(orderId: x)`. So one query can work with many instances (search).
3. Inside a query, the data of its **own** type is available:

| Construct | Result |
|---|---|
| `[orderId]` | `Order?` — the record with fields; `none` if the entity does not exist |
| `[Order]` + `.where` / `.sort` / `.page` / `.select` | `page<V>` |
| `[Order]` + `.where` / `.sort` / `.limit` / `.select` | `list<V>`, `.limit` ≤ 100 |
| `[martId]`, `[OrderMart]` | The same for a projection (in projection queries) |
| `Driver.info(driverId: d)` | The result of a query of another type (a value object) |

4. In `.where`, `.sort` and `.select`, bare names are record fields. Query parameters must not share names with them.
5. A search is a chain of methods on its source: `[Order].where(…).sort(…).page(…).select(…)`, each on its own line or on one line. `.where` is a conjunction (`&&`) of comparisons of record fields with expressions of parameters; repeated `.where` calls join with `&&`. A comparison whose value is written `value?` is optional (plan 0041): it applies only when the value is not `none`, and is dropped before the search otherwise, with any operator (`doctor == ofDoctor?`, `status in withStatuses?`, `startsAt >= since?`). A value that may be `none` without `?` is E0504, a misplaced `?` E0514, and `.filter(field: value)` of plan 0026 is E0513, whose fix rewrites it into `.where`. A field that may be `none` compares like SQL's null: a record without the value does not pass (`signing >= from?` leaves out the deals without a signing day; `signing == none` finds them). `.where` and `.sort` may combine any fields: the database's planner chooses an index by the conditions given, and the compiler warns (W1240) when no declared index covers the conditions always there and the order, because the database would scan; an optional condition may stand in an index's prefix and need not. An index marked `@text` with one key is searched by words: `.where(byLabel.matches(term))` finds the records whose field has every word of `term` as a word prefix, ignoring case and accents; a `none` term does not restrict (plan 0026). `.totals(field)` after `.page` counts the records by each value of an enumeration field under the same conditions, without the page. A page's `totals` is a `map<string, int>` by value name, and each count is bounded by 1,000. A page is reached by the cursor of the previous one or by its number: a `PageRequest` with `number` gives that page and its `total`, the count of the records under the same conditions, without `next`; numbered pages reach the first 1,000 records, and a larger total reads as 1,000 (a table with page numbers). A caller may choose the order: `@sorts(newest: [desc(at)], oldest: [at])` on a query names its orders and declares the enumeration `<Type><Query>Sort` (`RideBoardSort`), and `.sort(order)` with a parameter of that enumeration sorts by the order its value names; `none` is the first order (plan 0026, E1232). `.select` builds a value object from the record, and it comes last. The compiler checks all of this. A query may also build a page of rows it computed: `pageOf(items: rows, next: cursor)` is a `page<T>` of the list `rows` (at most 100), `next` the cursor the next call gets in its page request (`none` — the last page); a table and a test read it as a search's page.
6. A query has no effects: commands, events, projections and timers are forbidden.
7. Query errors are declared as `error` of the same entity or projection.
8. Every execution path of a query ends with `return <value>` or a bare `return` **after raising an error**. A bare `return` without an error on its path is a compile error.

```rr fragment
value OrderRow
  orderId Order.Id
  status OrderStatus
  price Money
  placedAt timestamp

aggregate Order
  ...
  index byCustomer(customer, desc(placedAt))

  ## My orders, newest first
  query(Customer) MyOrders(pageReq PageRequest) page<OrderRow>
    return [Order]
      .where(customer == me)
      .sort(desc(placedAt))
      .page(pageReq)
      .select(OrderRow(orderId: id, status: status, price: price, placedAt: placedAt))

  ## Order card
  query(Customer) Card(orderId Order.Id) OrderCard
    let o = [orderId]
    if o == none || o.customer != me
      orderNotFound()           # do not reveal whether someone else's order exists
      return
    let driverInfo DriverInfo? = none
    if o.driver != none
      driverInfo = Driver.info(driverId: o.driver)
    return OrderCard(status: o.status, price: o.price, driver: driverInfo)
```

Fields stay private: an entity exposes only value objects through its queries.

### 17.1. Aggregate searches

A report over many records reads their **events**, not their current state (plan 0047): the events hold the whole history, so any period and any grouping is a query. The engine keeps a row per event in its **analytics store** (`analytics:` in `engine.yaml`: PostgreSQL, a schema per tenant; ClickHouse, a database per tenant; the memory store in tests), written from the effect stream after commit and rebuilt from the event store (`reasonrd analytics rebuild`).

1. **Sources.** `[T.event]` reads the rows of one event of the type `T`, `[T.events]` of all its events. A row's columns are the event's fields — a value object's fields each its own column, `price.amount` — and four of its own: `id` (the record's identifier; a composite key, `id DayKey`, is kept as its JSON text and read back as the key), `event` (the event's name), `committedAt` (its unit of work's time) and `committedBy` (who made its unit of work, as `history`'s `by` names them, §15.2; an optional `string`, `none` for rows written before 0.8.1). An audit is an ordinary search: `[Agent.events].where(committedBy == who && committedAt >= since)`. In `[T.events]` every field's column is optional: an event without it, now or in a later release, reads `none` there. A name two events give different types cannot be read there (E1705). A sensitive field never enters a row (E1704). An event field named like an own column is E1707.
2. **Filter.** `.where(cond)` filters the rows; over a row the expressions are the columns, the query's values, arithmetic, comparisons, `&&`, `||`, `!`, `??`, `in`, the time buckets and `string(x)` (E1702). A column compared with `none` is narrowed for the rest of the condition, the groups and the aggregates: `.where(at != none && at >= from)`. A comparison with `none` — a column without a value, a query's value that is none — is none, and the logic is SQL's: `none && x` passes no row unless `x` is false (then false), `none || x` is `x` when it is true; so a row without a source is not counted by `source == "CALL"`, and an optional value filters only when it is given, `(role == none || roleName == role)`.
3. **Groups.** `.group(key: expr, …)` names its keys, each a scalar: a number, a string, a date or a time, an enumeration value or an identifier. Without `.group` the search is one value, the totals of every row.
4. **Aggregates.** `count()`, `sum(x)`, `avg(x)`, `min(x)`, `max(x)`, `countDistinct(x)` and `quantile(x, q)`, each with an optional `if: cond` that counts only the rows it passes: `count(if: event == "cancelled")`. They stand in `.having`, `.sort` and `.select`; an aggregate does not stand in another's argument (E1705). They are exact on every store: decimals in 128 bits, the quantile as the smallest value whose share reaches `q` (`percentile_disc`).
5. **Answers.** A grouped search ends with `.page(pageReq)` (`page<V>`), `.limit(n ≤ 100)` (`list<V>`), or the query returns `stream<V>`: every group, built of its keys and aggregates, sent as the store reads them — the API answers NDJSON, CSV or XLSX (`?format=`), and a screen downloads it (`ExportButton`). `.having` filters the groups, `.sort` orders them by keys and aggregates, `none` last going up. `.select(V(…))` reads the keys and the aggregates only (E1703). A search past `limits.analytics_page` (10 s) or `analytics_stream` (10 min) is refused with `tooHeavy`.
6. **Time.** `at.dateIn(z)`, `hourIn`, `weekIn` (the week's Monday) and `monthIn` (the month's first day) bucket a timestamp in a zone that is a value of the query. `callerZone` is the zone of the user's browser or phone (the `Reasonr-Zone` header, UTC without one): a parameter `z zone = callerZone` lets a caller ask for another.
7. **Rollups.** `rollup Name from T.event` declares groups kept as the events come: a `group` line of named keys and measures (`count()`, `sum`, `min`, `max`, `countDistinct`). `[Name]` reads them by name and may group them again; it is read at once whatever the history's length (a dashboard). `reasonrd analytics check` compares a rollup with the same search over the rows.
8. **Access.** A caller's scopes (§15.3) restrict the rows to the records whose **current** fields pass them; a scope over a sensitive field refuses the report. A rollup mixes records, so it is not read under scopes. `reasonrd analytics bi` gives a tenant's BI tool a read-only user of its own rows.
9. **Events carry what reports read.** A report reads the events only: the class, the amount, the time of the fact and the names a report shows are the event's fields, and a correction carries its change, not the new total. A new field has a default or is optional (E1102); the events before it read its default.

```rr fragment
value DayRow
  day date
  classCode string
  rides int
  revenue decimal

aggregate Ride
  ...
  event completed(at timestamp, inClass string, amount decimal)
    status = completed

  ## The rides completed by day and class in the user's zone
  query(admin) Days(from date, to date, pageReq PageRequest, z zone = callerZone) page<DayRow>
    return [Ride.completed]
      .where(at >= from.at(time"00:00", z) && at < to.addDays(1).at(time"00:00", z))
      .group(day: at.dateIn(z), classCode: inClass)
      .sort(desc(day), classCode)
      .page(pageReq)
      .select(DayRow(day: day, classCode: classCode, rides: count(), revenue: sum(amount)))

## The completed rides of a day by class, for the dashboard
rollup RidesByDay from Ride.completed
  group day at.dateIn(zone"America/Chicago"), classCode inClass
  rides count()
  revenue sum(amount)
```
