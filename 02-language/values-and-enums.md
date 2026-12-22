# Values and enumerations

A **value** is a small immutable type with fields and pure methods: money, a point, a route, a query's row. An **enumeration** is a closed set of variants: a ride's status, a car's class. They carry the domain's vocabulary, so commands and queries speak in its terms, and the checks a value must pass live with it. RFC [§9](../06-specification/rfc/09-enumerations-and-value-objects.md#9-enumerations-and-value-objects).

```rr
## The car classes riders choose from
enum CarClass
  standard   ## the default: the first value
  comfort
  van

enum Currency
  usd
  eur

value Money
  amount decimal
  currency Currency

  check(amount >= 0)

  times(k decimal) Money
    return Money(amount: round(amount * k, 2), currency: currency)

  plus(other Money) Money
    return Money(amount: amount + other.amount, currency: currency)

value GeoPoint
  lat float
  lon float

  check(lat >= -90 && lat <= 90)
  check(lon >= -180 && lon <= 180)
```

## Enumerations

- The default is the first value.
- A value is written short where the type is known, `status = booked`, and in full where it is not, `CarClass.van`.
- When a short name is also a field, a parameter or a variable, the name wins. Where an enumeration is expected and the short name is ambiguous, the compiler asks for the full one.
- `match` chooses by value; see [state machines](state-machines.md#match).
- An enumeration's value names are what the API sends and receives, so renaming one is a change of the API ([the contract](../03-engine/README.md) keeps the old name with `@was`).

## Values

- **Immutable, with public fields.** A value is made by a call with named arguments, `Money(amount: 10, currency: usd)`, and read by its fields, `price.amount`.
- **Methods are pure:** `let`, `if`, `for` and `return`, no effects. A method is `name(parameters) Result`.
- **`check(condition)`** is an invariant. A client's argument that breaks it is the error `invalidArgument(path, rule: "check")`; a value the model builds that breaks it is a fault, because the code is wrong. A test's step is a client: `GeoPoint(lat: 95, lon: 0)` in its arguments is `invalidArgument` on every driver, `error(invalidArgument(path: "basePoint", rule: "check"))`.
- **Equality is structural:** two values are equal when their fields are.
- A value's default is each field's default. A value with an identifier field, or whose defaults break a `check`, has none, so a field of its type is optional or has a `= value`.

Values are also what queries return: an entity's fields are private, and a query builds a value of the fields it shows ([queries](queries.md)).

## Values as keys

A value may be an aggregate's identifier, when the domain names a record by several things: a driver's shift on a day.

```rr continue
# file: shift.rr
aggregate Driver
  id uuid

value ShiftKey
  driverId Driver.Id
  day date

aggregate Shift
  id ShiftKey
  startedAt timestamp?
```

The identifier is made from its key, `Shift.Id(ShiftKey(driverId: d, day: today))`, wherever an identifier is used. See [aggregates](aggregates.md#identifiers).

## Why

- [Value objects, not primitives](../07-why/language.md#value-objects-with-checks): money that cannot be negative or lose its currency.

## In the guide

For product engineers, by task: [2.8. Values and lists of choices](../08-guide/2-many-things/8-values-and-enums.md).
