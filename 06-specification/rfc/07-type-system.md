## 7. Type system

### 7.1. Primitives

| Type | Default | Description |
|---|---|---|
| `int` | `0` | 32-bit signed integer |
| `bigint` | `0` | 64-bit signed integer |
| `float` | `0` | 64-bit IEEE 754. Not for money; the linter warns |
| `decimal` | `0` | Fixed-point decimal: 128 bits, 18 digits after the point (up to 20 before it) |
| `string` | `""` | UTF-8 |
| `bool` | `false` | |
| `uuid` | the zero UUID | |
| `date` | `date"0001-01-01"` | Calendar date |
| `time` | `00:00` | Time of day |
| `timestamp` | `timestamp"0001-01-01T00:00:00Z"` | A moment in time (UTC) |
| `duration` | `0s` | Duration |
| `bytes` | empty | Binary data of limited size |

**`decimal` arithmetic.** The value is a 128-bit integer divided by 10¹⁸. `+` and `-` are exact; `*` and `/` round the result to 18 digits after the point, half to even (banker's rounding); `round(x, n)` rounds to `n` digits half away from zero, as in accounting: `round(2.345, 2) == 2.35`, `round(-2.345, 2) == -2.35`. Going out of range is an overflow ([§7.5](07-type-system.md#75-rules)).

### 7.2. Composite and built-in types

| Type | Default | Description |
|---|---|---|
| `list<T>` | `[]` | Ordered list (array) |
| `set<T>` | `[]` | Set |
| `map<K, V>` | `[:]` | Map |
| `T?` | `none` | Optional type |
| `page<T>` | — | A page of query results (`items list<T>`, `next string?`; a numbered page has `total int` and no `next`) |
| `PageRequest` | `size 20` | A page request (`size int`, `cursor string?`, `number int?`: a numbered page instead of the cursor's) |
| `<Entity>.Id` | **none** | The identifier type of an entity: `Order.Id`, `Driver.Id` |
| `Timer.Id` | **none** | Timer identifier |

All collections are **immutable**. Operations return a new collection: `items.with(x)`, `items.without(x)`, `prices.put(k, v)`.

`set` and `map` keep **insertion order**: `for`, `.first`, `.last`, `.keys` and `.values` follow it. `with` of an existing element and `put` of an existing key do not move it; `without` removes the element. Equality of sets and maps does not depend on order.

### 7.3. Default values

Any field of an entity or projection without an explicit `= value` gets the default value of its type:

- an enumeration — its first declared value;
- a value object — all its fields with their defaults;
- **identifiers** (`Order.Id`, `Timer.Id`) have **no** default, so a field of such a type is always optional (`Driver.Id?`) and defaults to `none`. The language has no zero identifiers;
- if a type has no default (a value object with an identifier field or with a violated `check`), the field must be `T?` or have an explicit `= value`. The compiler checks this.

### 7.4. Identifier types

An identifier type is formed from the entity name with a dot: `Order.Id`, `Driver.Id`. It is **nominal**: `Order.Id` and `Driver.Id` are incompatible even if both hold a `uuid`. So `[orderId]` unambiguously points to an `Order` entity.

### 7.5. Rules

- **No implicit conversions** except lifting `T` → `T?`. `int + decimal` is a compile error. Conversions are explicit: `decimal(x)`, `int(x)`, `string(x)`, and between an identifier type and its base identifier: `OrderMart.Id(orderId)`, `Order.Id(martId)` (see [§16](16-projections.md#16-projections)).
- **No `null`.** Only `T?` can have no value, written as `none`.
- **Flow typing (smart cast).** After `if x == none` that exits with `return`, and inside an `if x != none` branch, the variable `x` has type `T`. Narrowing works for entity fields too, because fields do not change within a command.
- **Structural equality** for value objects, collections and identifiers.
- **Overflow and division by zero** are an execution fault, not a business error. The effects are not applied; the client gets `internalError`, the developers get a trace.
