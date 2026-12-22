# Syntax

ReasonR reads like an outline: structure is indentation, a declaration starts with a keyword, and punctuation is kept for what only it can say. The goal is code a product engineer reads as the requirement it implements, and a grammar strict enough that every mistake has a clear error. RFC [§6](../06-specification/rfc/06-lexis-and-syntax.md#6-lexis-and-syntax).

```rr
## A rider's ride
aggregate Ride
  id uuid
  rider string
  fare decimal = 0
  driver Driver.Id?

  command(dispatcher) Reprice(newFare decimal)
    if newFare < 0
      badFare(fare: newFare)
      return
    repriced(amount: newFare)

  event repriced(amount decimal)
    fare = amount

  error badFare(fare decimal)

aggregate Driver
  id uuid

role dispatcher
```

## The rules

- **Blocks are indentation**, exactly two spaces deeper than their parent; a block may close any number of levels at once. A tab is an error (E0002), and so is another step (E0003).
- **Declarations have no colons.** A field or parameter is `name Type`; a method is `kind(access) Name(parameters) Result`. A colon only passes an argument, `repriced(amount: newFare)`, or writes a map, `["a": 1]`.
- **Arguments are passed by name.** `repriced(newFare)` is E0010: a call reads the same whatever the order of parameters.
- **One statement per line.** A long expression wraps inside parentheses, and a trailing comma is allowed.
- **Comments.** `#` comments to the end of the line. `##` documents the next declaration: it goes to `reasonr explain`, the editor's hints and the API description. A `##` at the end of a declaration's line documents it too, and so does one at the end of its annotations' last line: `@title(\n  "Riders",\n)  ## The riders' app` above `app(Rider) Rider`.

## Names

The case of a name's first letter is part of the language:

| Style | For |
|---|---|
| `PascalCase` | types (aggregates, actors, values, enumerations, projections, external systems), apps, screens, primitives; **public** commands and queries |
| `camelCase` | fields, parameters, variables, events, errors, notifications, indexes, rules, roles, enumeration values; **private** commands and queries |

So `Cancel` is a command clients may call, and `cancelSilently` one only the model calls. There is no `public` or `private`, and the compiler checks the style.

A field, a parameter and a variable may not share a name (E0103). That is why the sample writes `fare = amount`: the left side is the field, the right side the event's parameter, and nothing shadows anything.

## Literals

| Type | Examples |
|---|---|
| Numbers | `0`, `42`, `1_000_000`, `10.50` (a `decimal` or a `float`, by context) |
| Strings | `"text"`, `"Ride {rideId}"` (interpolation), `{{` and `}}` for literal braces, escapes `\" \\ \n \t \u{…}` |
| Booleans, no value | `true`, `false`, `none` |
| Durations | `500ms`, `30s`, `5m`, `2h`, `1d` |
| Dates and times | `date"2026-10-02"`, `timestamp"2026-10-02T12:00:00Z"`, `time"09:30"`, `zone"America/Chicago"` |
| Collections | `[a, b]` (a list or a set, by context), `["a": 1]`, `[:]` |

A regular expression's repetition is written with doubled braces, because a single brace interpolates: `"[0-9]{{1,5}}"`.

## Keywords

The reserved words cannot be names: `aggregate entity actor value enum projection external role app screen primitive texts migration test extend command event notification error query rule request index let if else for in while break continue return delete forget none true false new`.

Others are keywords only where they stand, and ordinary names elsewhere: `id`, `check`, `on`, `fake`, `feature`, `acl`, `after`, `now`, `me`, `given`, `when`, `then` and the like. The logical operators are symbols, `&&`, `||`, `!`, so `and`, `or`, `not` and `is` are ordinary names.

## Annotations

A mark on a declaration is an annotation, `@name` or `@name(arguments)`, on the line above it or in front of a parameter:

```rr
role admin

actor Customer
  id uuid
  @sensitive phone string?

  @unique(phoneTaken)
  index byPhone(phone)

  @create
  command(admin) Register(@sensitive phoneNumber string)
    registered(phoneNumber: phoneNumber)

  event registered(@sensitive phoneNumber string?)
    phone = phoneNumber

  error phoneTaken
```

| Annotation | On | Page |
|---|---|---|
| `@sensitive`, `@sensitive(subject)` | fields, parameters | [sensitive data](sensitive-data.md) |
| `@unique(error)`, `@text`, `@recent` | indexes | [aggregates](aggregates.md#indexes), [queries](queries.md) |
| `@create` | commands | [aggregates](aggregates.md#identifiers) |
| `@when(state, …)` | commands | [state machines](state-machines.md) |
| `@title("…")` | apps, screens, commands, events, errors, notifications | [errors and notifications](errors-and-notifications.md), [texts](texts.md) |
| `@mcp("…")`, `@mcp(hidden)` | public commands, queries, their parameters | [commands](commands.md#descriptions-for-agents) |
| `@sorts(…)` | queries | [queries](queries.md) |
| `@cache(duration)` | external queries | [external systems](external-systems.md) |
| `@slo(p99: 10ms)` | commands, queries | [observability](../03-engine/observability.md#service-levels-alerts-and-dashboards) |
| `@rarely("the year-end closing")` | commands, queries | [debugging](../04-tools/debugging.md#what-production-never-used) |
| `@nocorrect` | aggregates, actors | [debugging](../04-tools/debugging.md#the-operators-tools) |
| `@was(old)` | published names | [the API contract](../03-engine/README.md) |
| `@default`, `@configurable` | scopes, actors | [access](access.md) |
| `@language`, `@platforms`, `@auto` | apps | [apps and screens](apps-and-screens.md) |
| `@feature(flag)`, `@invariant` | tests, errors | [feature flags](feature-flags.md), [tests](tests.md) |
| `@recent`, `@append`, `@large` | aggregates | [aggregates](aggregates.md#how-the-engine-stores-them) |

An annotation where it is not allowed is E0023. Modules may declare their own; they carry meaning only, and the engine's configuration decides what to build for them.

## Formatting

`reasonr fmt -w` brings a file to its one canonical form, and `reasonr fmt --check` fails CI on a file that is not. Code from before the annotations (v0.2, with trailing words such as `personal` and `unique phoneTaken`) is E0022, and `reasonr fmt --migrate -w` rewrites it.

## Why

- [Indentation without YAML](../07-why/language.md#indentation-without-yaml): YAML's look, with a grammar of its own that types expressions.
- [Names by case, arguments by name, no shadowing](../07-why/language.md#names-by-case-arguments-by-name-no-shadowing): code that reads one way only.

## In the guide

For product engineers, by task: [0.4. How to read a model](../08-guide/0-start/4-reading-a-model.md).
