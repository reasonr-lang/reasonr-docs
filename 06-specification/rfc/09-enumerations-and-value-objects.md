## 9. Enumerations and value objects

### 9.1. Enumerations

```rr fragment
## Order status
enum OrderStatus
  searching     ## looking for a driver (the default)
  offered       ## the offer is sent to a driver
  assigned      ## the driver is on the way
  completed     ## the ride is over, waiting for payment
  paid
  unpaid
  cancelled
  noDrivers
```

The default is the first value. When the type is clear from the context, a value is written without a prefix (`status = searching`), otherwise in full: `OrderStatus.searching`.

If a value's short name matches a field, parameter or variable name, they take precedence. If an enumeration with that value is also expected there, the compiler reports an ambiguity and asks for the full name: `DriverStatus.free`.

### 9.2. Value objects

1. Immutable.
2. All fields are public.
3. May have methods that **return** primitives or value objects. Methods are pure: `let`, `if`, `for`, `return` are available, but no effects.
4. May have `check` invariants. If an API argument violates an invariant, the client gets `invalidArgument`. If an invariant is violated inside logic, it is an execution fault. A value an acceptance test's step builds is a client's argument (§27): the call checks it, whatever the driver.

```rr fragment
enum Currency
  rub
  usd

value Money
  amount decimal
  currency Currency

  check(amount >= 0)

  times(k decimal) Money
    return Money(amount: round(amount * k, 2), currency: currency)

value GeoPoint
  lat float
  lon float

  check(lat >= -90 && lat <= 90)
  check(lon >= -180 && lon <= 180)
```

A method is declared as `name(parameters) ResultType`, a field as `name Type`. A value object is created by a call with named arguments: `Money(amount: 100, currency: rub)`.
