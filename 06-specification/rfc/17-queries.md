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
5. A search is a chain of methods on its source: `[Order].where(…).sort(…).page(…).select(…)`, each on its own line or on one line. `.where` is a conjunction (`&&`) of comparisons of record fields with expressions of parameters; repeated `.where` calls join with `&&`. A comparison whose value is written `value?` is optional (plan 0041): it applies only when the value is not `none`, and is dropped before the search otherwise, with any operator (`doctor == ofDoctor?`, `status in withStatuses?`, `startsAt >= since?`). A value that may be `none` without `?` is E0504, a misplaced `?` E0514, and `.filter(field: value)` of plan 0026 is E0513, whose fix rewrites it into `.where`. `.where` and `.sort` may combine any fields: the database's planner chooses an index, and the compiler warns (W1240) when no declared index covers the search, because the database would scan. An index marked `@text` with one key is searched by words: `.where(byLabel.matches(term))` finds the records whose field has every word of `term` as a word prefix, ignoring case and accents; a `none` term does not restrict (plan 0026). `.totals(field)` after `.page` counts the records by each value of an enumeration field under the same conditions, without the page. A page's `totals` is a `map<string, int>` by value name, and each count is bounded by 1,000. A page is reached by the cursor of the previous one or by its number: a `PageRequest` with `number` gives that page and its `total`, the count of the records under the same conditions, without `next`; numbered pages reach the first 1,000 records, and a larger total reads as 1,000 (a table with page numbers). A caller may choose the order: `@sorts(newest: [desc(at)], oldest: [at])` on a query names its orders and declares the enumeration `<Type><Query>Sort` (`RideBoardSort`), and `.sort(order)` with a parameter of that enumeration sorts by the order its value names; `none` is the first order (plan 0026, E1232). `.select` builds a value object from the record, and it comes last. The compiler checks all of this.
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
