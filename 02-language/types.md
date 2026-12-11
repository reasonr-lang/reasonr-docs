# Types and expressions

Every value has a type the compiler knows, nothing converts by itself, and there is no `null`: a value that may be missing says so in its type. Money is exact, collections never change in place, and an identifier knows what it identifies. RFC [§7](../06-specification/rfc/07-type-system.md#7-type-system) and [§8](../06-specification/rfc/08-expressions-and-built-in-values.md#8-expressions-and-built-in-values).

```rr
value Quote
  km decimal
  perKm decimal
  minimum decimal
  discount decimal?

  total() decimal
    let fare = round(km * perKm, 2)
    if fare < minimum
      fare = minimum
    if discount == none
      return fare
    return round(fare * (1 - discount), 2)
```

## The types

| Type | Default | What it is |
|---|---|---|
| `int`, `bigint` | `0` | 32- and 64-bit integers |
| `decimal` | `0` | Exact decimal fractions: 18 digits after the point. For money |
| `float` | `0` | A 64-bit float. For coordinates and measures, never money |
| `string`, `bool` | `""`, `false` | UTF-8 text, a boolean |
| `uuid`, `bytes` | zero, empty | |
| `date`, `time`, `timestamp`, `duration`, `zone` | | A calendar day, a time of day, an instant (UTC), a length of time, an IANA time zone ([time and history](history-time-files.md)) |
| `list<T>`, `set<T>`, `map<K, V>` | empty | Immutable collections; a set and a map keep insertion order |
| `T?` | `none` | `T` or no value |
| `Ride.Id`, `Timer.Id`, `Fanout.Id` | none | An entity's, a timer's, a fan-out's identifier |
| `page<T>`, `PageRequest` | | A page of a query's rows and the request for it ([queries](queries.md)) |
| `file` | | An uploaded file ([files](history-time-files.md#files)) |
| `Permission`, `Scope` | | A method's permission, a scope's name ([access](access.md)) |

Value objects and enumerations are the model's own types: [values and enumerations](values-and-enums.md).

## The rules

- **No implicit conversions**, except that a `T` is a `T?`. `int + decimal` is an error; write `decimal(n) + price`. The conversions are `int`, `bigint`, `float`, `decimal` and `string`.
- **No `null`.** An optional is checked before it is used (E0219): `x?.field` reads through it, `x ?? fallback` gives a default, and after `if x == none` with a `return`, `x` is a plain `T` below.
- **Identifiers are nominal.** `Ride.Id` and `Driver.Id` both hold a `uuid`, but one is not the other, so `[rideId]` can only be a ride. An identifier has no default: an identifier field is `Driver.Id?` until something sets it.
- **Collections are values.** `riders.with(x)` returns a new list; nothing changes a collection in place. Equality is structural for values, collections and identifiers.
- **Overflow and division by zero** are a fault, not a business error: the call changes nothing, the caller gets `internalError`, the developers a trace.

### decimal

A `decimal` is a 128-bit integer over 10¹⁸. `+` and `-` are exact. `*` and `/` round to 18 digits half to even. `round(x, n)` rounds half away from zero, as accounting does: `round(2.345, 2)` is `2.35` and `round(-2.345, 2)` is `-2.35`.

## Expressions

The operators, tightest first:

| Operators | |
|---|---|
| `.` `?.` `()` `[]` | a field or method, a safe call, a call, an entity's access |
| `-x` `!x` | |
| `*` `/` `%` | |
| `+` `-` | `+` also joins strings and moves a `timestamp` by a `duration` |
| `??` | a default for an optional |
| `==` `!=` `<` `<=` `>` `>=` `in` `!in` | comparisons; `== none` checks an optional |
| `&&`, then `\|\|` | lazy |

There is no conditional expression: set a variable, then change it under an `if`, as `total()` does above.

### Built-in values

| Name | Where | What |
|---|---|---|
| `id` | commands, events | the current entity's identifier |
| `now`, `today` | commands, queries | the instant the engine fixed for the call, one for its whole unit of work; its date |
| `me` | methods an actor calls | the calling actor's identifier |
| `caller.roles` | commands, queries | the caller's roles, a `set<string>` |
| `after` | commands | the entity with this command's events applied ([commands](commands.md#after)) |
| `hasErrors` | commands, queries | whether the call has errors so far |
| `new Ride.Id` | commands, screens, tests | a new identifier by the entity's strategy |

### The standard library

The functions are pure, and the set is fixed: it grows only with the language.

- **Numbers:** `abs`, `min`, `max`, `round(x, n)`, `floor`, `ceil`. `round` with a negative `n` rounds an integer to tens, hundreds and so on.
- **Strings:** `.length` (in characters), `.trim()`, `.lower()`, `.upper()`, `.startsWith(s)`, `.contains(s)`, `.matches(regex)` (the whole string).
- **Collections:** `.count`, `.isEmpty`, `.contains(x)`, `.with(x)`, `.without(x)` (every equal element), `.first`, `.last`, `.at(i)`, `.get(k)`, `.put(k, v)`, `.keys`, `.values`, `.sum`. `.first`, `.last`, `.at` and `.get` are optional.
- **Time:** `.date`, `.addDays(n)`, `.between(a, b)` (both bounds included), `duration.seconds`, and the zone functions of [time and history](history-time-files.md).
- **Text of a value:** `string(x)` and interpolation print an enumeration by its value's name, an identifier by its content, a duration in its largest exact unit (`90s`, `2h`), a value as `Type(field: value, …)`.

A failed conversion, such as `int("x")`, is a fault.

### Statements

`let x = …` declares a variable (with an optional type, `let perKm decimal = 30`), and `x = …` assigns it. `if`, `else if` and `else`, `for x in xs`, `while`, `break`, `continue` and `return` are as expected. There are no lambdas, no `map` or `filter` over a list, no string splitting: a loop, a search, or a [native module](native-modules.md) does that work.

```rr continue
# file: list.rr
value Stops
  names list<string>

  joined() string
    let out = ""
    for n in names
      if out != ""
        out = out + ", "
      out = out + n
    return out
```

## Why

- [No null, no implicit conversions](../07-why/language.md#no-null-no-implicit-conversions): the mistakes the compiler catches instead of production.
- [decimal for money](../07-why/language.md#decimal-for-money): exact sums and accounting's rounding.

## In the guide

For product engineers, by task: [1.1. A patient's card](../08-guide/1-one-thing/1-a-patient-card.md), [1.2. Numbers and money](../08-guide/1-one-thing/2-numbers-and-money.md), [2.1. Linking records: identifiers](../08-guide/2-many-things/1-references.md).
