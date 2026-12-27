# Queries

A **query** reads: it finds records, builds the values a screen or a client shows, and returns them. It changes nothing. A query belongs to its type, not to an instance, so one query reads one record or searches many, and it returns a value, a list or a page of values, never the entity itself: fields stay private, and a query decides what to show. RFC [§17](../06-specification/rfc/17-queries.md#17-queries).

```rr
role dispatcher

enum RideStatus
  booked
  assigned
  done

value RideRow
  rideId Ride.Id
  rider string
  status RideStatus
  bookedAt timestamp

value RideCard
  rider string
  status RideStatus

aggregate Ride
  id uuid
  rider string
  status RideStatus
  bookedAt timestamp

  index byStatus(status, desc(bookedAt))

  ## The rides of a status, newest first
  query(dispatcher) Board(withStatus RideStatus?, pageReq PageRequest) page<RideRow>
    return [Ride]
      .where(status == withStatus?)
      .sort(desc(bookedAt))
      .page(pageReq)
      .totals(status)
      .select(RideRow(rideId: id, rider: rider, status: status, bookedAt: bookedAt))

  query(dispatcher) Card(rideId Ride.Id) RideCard
    let r = [rideId]
    if r == none
      notFound()
      return
    return RideCard(rider: r.rider, status: r.status)

  error notFound
```

## What a query reads

| | Gives |
|---|---|
| `[rideId]` | the record of its own type, with fields, or `none` |
| `[Ride]` and a chain | a search of its own type: a page or a list |
| `[martId]`, `[RideMart]` | the same for a [projection](projections.md), in the projection's queries |
| `Driver.info(driverId: d)` | another type's query: its value |
| `Geocoder.suggest(text: t)` | an [external query](external-systems.md#external-queries) |

A query reads only its own type's records; another type's data comes from that type's queries, often private ones (E0510). A query has no effects (no events, commands, rows or timers), and every path ends with `return value`, or with an error and a bare `return`.

**Public** queries (capitalized) serve the API and the interface; **private** ones serve other queries, [scopes](access.md#scopes) and [`prepare`](prepare.md).

## Searching

A search is a chain on its source, one method a line:

| Method | |
|---|---|
| `.where(field op expr)` | conditions on the record's fields against parameters, joined by `&&`; repeated `.where` join too |
| `.where(byWords.matches(term))` | a search by words over a `@text` index |
| `.sort(keys)`, `.sort(order)` | the order: fields, `desc(field)`, or a caller's choice |
| `.page(pageReq)` or `.limit(n)` | a page, or a list of at most 100 (E0505, E0506): every search is bounded |
| `.totals(field)` | after `.page`: counts by each value of an enumeration field |
| `.select(Value(…))` | last: the value each record becomes; bare names are the record's fields |

In `.where`, `.sort` and `.select`, a bare name is a field, so a query's parameters are not named like fields (`withStatus`, not `status`). A condition compares a field with an expression of parameters: no `||` and no field-to-field comparison (E0501), no `!=` (E0503: list the values you want with `in`).

**Optional conditions: `value?`.** A list screen has filters a user may leave empty. `field op value?` holds when the value is given and is dropped before the search when it is `none`, with any operator, the value on either side:

```rr skip
.where(day == onDay && doctor == ofDoctor? && status in withStatuses? && startsAt >= since?)
```

- A value that may be `none` without `?` is E0504: write `?` for a filter the user may leave empty; when the value must be there, check it is not `none` before the search, since a dropped condition widens the search to every record; to find the records without a value, compare the field with `none`.
- `?` stands only on a value that may be `none`, on the value's side, in `.where` (E0514).
- `value == none || field == value` is E0501, and its fix is `field == value?`: an "or" cannot use an index, while a dropped condition leaves a search that can.
- `.filter(field: value)`, the form before v0.7.4, is E0513; its fix rewrites it into `.where`.

**Indexes.** A search runs only through an index ([aggregates](aggregates.md#indexes)), chosen for the conditions that remain after the empty ones are dropped. The database's planner picks one; the compiler warns (W1240) when no declared index covers the search's equalities and sort, because the database would scan. One index serves both directions of a sort.

### Pages

A `page<Row>` has `items`, `next` (the cursor of the next page, `none` at the end) and `totals`. A `PageRequest` is `size` (20 by default, at most 100) and either a `cursor` or a page `number`. A numbered page also has `total`, the count of the records under the same conditions; numbers reach the first 1,000 records, and a larger total reads as 1,000. `totals` counts are bounded by 1,000 too. `pageRequest(size: n, cursor: c)` builds a request in code.

### The caller's order

```rr continue
# file: sorts.rr
value DriverRow
  name string
  joinedAt timestamp

aggregate Driver
  id uuid
  name string
  joinedAt timestamp

  index byJoined(desc(joinedAt))
  index byName(name)

  @sorts(newest: [desc(joinedAt)], byName: [name])
  query(dispatcher) Drivers(order DriverDriversSort?, pageReq PageRequest) page<DriverRow>
    return [Driver]
      .sort(order)
      .page(pageReq)
      .select(DriverRow(name: name, joinedAt: joinedAt))
```

`@sorts` names the orders a caller may choose and declares the enumeration `<Type><Query>Sort`; `none` is the first order. A table header sorts by a column named like an order, and `<name>Desc` reverses it; an order named as no column is chosen among the table's filters.

### Searching by words

```rr continue
# file: words.rr
value PlaceRow
  label string

aggregate Place
  id uuid
  label string

  @text
  index byLabel(label)

  query(dispatcher) Find(term string?) list<PlaceRow>
    return [Place]
      .where(byLabel.matches(term))
      .limit(20)
      .select(PlaceRow(label: label))
```

A `@text` index with one key finds the records whose field has every word of `term` as a word's prefix, ignoring case and accents. A `none` term does not restrict.

## Live queries

A client may subscribe to a public query instead of reading it once: the API streams its result again when a committed change touches a type it reads ([the HTTP API](../03-engine/README.md)). A screen does it with `live: true`. The model needs nothing for this.

## Why

- [Queries return values, not entities](../07-why/model.md#queries-return-values-not-entities).
- [Every search through an index, every search bounded](../07-why/model.md#every-search-through-an-index-every-search-bounded): no scan, no unbounded result in production.

## In the guide

For product engineers, by task: [1.7. Showing data: queries](../08-guide/1-one-thing/7-queries.md), [2.6. Finding and listing](../08-guide/2-many-things/6-search-and-lists.md).
