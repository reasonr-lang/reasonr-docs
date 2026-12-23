## 8. Expressions and built-in values

### 8.1. Operators (by decreasing precedence)

| Operator | Description |
|---|---|
| `.` `?.` `()` `[ ]` | Field or method access, safe call, call, entity access |
| `-x` `!x` | Unary |
| `*` `/` `%` | Multiplicative |
| `+` `-` | Additive; for `string` — concatenation, `timestamp + duration` — a shift in time |
| `??` | Default for an optional: `name ?? "—"` |
| `==` `!=` `<` `<=` `>` `>=` `in` `!in` `== none` `!= none` | Comparisons |
| `&&` | Logical AND (lazy) |
| `\|\|` | Logical OR (lazy) |

### 8.2. Built-in values

| Name | Type | Where | Description |
|---|---|---|---|
| `id` | `<Entity>.Id` | commands, events | The identifier of the current entity |
| `now` | `timestamp` | commands, queries | The time fixed by the engine for the root command; one for the whole unit of work |
| `today` | `date` | commands, queries | The date of `now` |
| `after` | entity snapshot | commands | The state of the current entity with the events the command has already raised (see [§11.5](11-commands.md#115-fields-after-and-state-visibility)) |
| `hasErrors` | `bool` | commands, queries | Whether the current command, including nested calls, has errors |
| `me` | `<Actor>.Id` | methods with access `(<Actor>)` | The identifier of the calling actor |
| `caller` | `Caller` | commands, queries | `caller.roles set<string>` |
| `new T.Id` | `T.Id` | commands, screens, tests | A new identifier by the entity's strategy |

### 8.3. Standard library

Functions are **pure**; the set is fixed and grows only through a PR to the language code.

- conversions: `int()`, `bigint()`, `float()`, `decimal()`, `string()`; `T.Id.parse(text)` — the identifier of an entity the engine issues uuids for, from a uuid's text, or none when the text is not one;
- numbers: `abs`, `min`, `max`, `round(x, digits)`, `floor`, `ceil`;
- values: `v.with(field: x, …)`: a copy of the value with the named fields changed and the others as they are; a value type's own method `with` takes the name before it;
- strings: `.length`, `.trim()`, `.lower()`, `.upper()`, `.startsWith()`, `.contains()`, `.matches(regex)`, `.replace(old, new)` (every occurrence of `old` by `new`; an empty `old` leaves the text as it is), `.fill(values)` (each `{{{{name}}}}` of the text, spaces around the name allowed, by its value in a `map<string, string>`, in one pass: a value is not filled again, a name the map lacks stays as written);
- collections: `a + b` and `a - b` of two sets of one type (their union and difference); `.count`, `.isEmpty`, `.contains(x)`, `.with(x)`, `.without(x)`, `.first`, `.last`, `.at(i)`, `.get(k)`, `.put(k, v)`, `.keys`, `.values`, `.sum`; `.first`, `.last`, `.at` and `.get` return an optional value;
- time: `.date`, `.addDays(n)`, `.between(a, b)`, `duration.seconds`; a `time`'s `.hour` and `.minute`.

Details:

- `.matches(regex)` matches the **whole** string; `.length` is the number of Unicode characters;
- `.between(a, b)` includes both bounds; `list.without(x)` removes every element equal to `x`;
- `int(x)` and `bigint(x)` of a `float` or `decimal` drop the fraction; a failed conversion (`int("x")`, out of range) is an execution fault;
- `round(x, n)` of an integer with `n < 0` rounds to tens, hundreds… away from zero; for `float`, an infinite or NaN result and division by zero are an execution fault;
- `string(x)` and interpolation print an enumeration by the value name, an identifier by its content, a duration in the largest exact unit (`90s`, `2h`), a value object as `Type(field: value, …)`;
- an argument of a public command or query that the client omits gets the parameter's default; without one — the error `invalidArgument(path, "required")`. `PageRequest` defaults to `size 20`; the page size is 1 to 100.
