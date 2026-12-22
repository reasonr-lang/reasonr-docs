## 6. Lexis and syntax

### 6.1. Rules

- Blocks are set by indentation. A new block opens with an indent of **exactly 2 spaces** more than its parent; it may close at any of the open levels. Tabs are forbidden.
- **Declarations have no colons.** A declaration starts with a keyword (`entity`, `command`, `event`, `query`…) or a field name, and the body follows below, indented.
- **A colon is used only to pass arguments:** `driverAssigned(driverId: driverId)`. The only exception is a map literal `["a": 1]`.
- A field or parameter is declared as `name Type`, with its marks as annotations in front of it: `driver Driver.Id?`, `(@sensitive phoneNumber string)` (§6.5).
- One statement per line. A long expression may wrap inside parentheses.
- `#` starts a comment to the end of the line. `##` is a doc comment for the next declaration; it goes to the documentation, `explain` and LSP hints. A `##` at the end of the line where a declaration begins documents it too, and so does one at the end of the line its annotations end on (an annotation written on several lines). Interface texts — §22.11.

Why not real YAML: in YAML, expressions, conditions and loops become strings without types and without clear errors. ReasonR takes the visual structure of YAML, but its grammar is its own and strict (see [§28.2](28-compiler.md#282-grammar-ebnf-abridged)).

### 6.2. Naming conventions

| What | Style | Example |
|---|---|---|
| Entities, actors, projections, value objects, enumerations, external systems, apps, screens, primitives | `PascalCase` | `Order`, `OrderMart`, `OrderCard` |
| **Public** commands and queries | `PascalCase` | `Cancel`, `MyOrders` |
| **Private** commands and queries | `camelCase` | `assignDriver`, `info` |
| Fields, parameters, events, notifications, errors, indexes, rules, roles, variables, enumeration values | `camelCase` | `driverAssigned`, `admin` |

The visibility of a command or query is set by the case of its first letter; there are no `public` and `private` modifiers. The compiler checks the naming style; a violation is an error.

### 6.3. Literals

| Type | Examples |
|---|---|
| Integers | `0`, `42`, `1_000_000` |
| Fractions (`decimal` or `float`, by context) | `10.50`, `0.3` |
| Strings | `"text"`, interpolation `"Order {orderId}"`; literal braces — `{{` and `}}`; escapes `\" \\ \n \t \u{…}` |
| Booleans | `true`, `false` |
| No value | `none` |
| Duration | `500ms`, `30s`, `5m`, `2h`, `1d` |
| Date and time | `date"2026-10-02"`, `timestamp"2026-10-02T12:00:00Z"` |
| List or set (by context) | `[a, b, c]`, `[]` |
| Map | `["a": 1, "b": 2]`, `[:]` |

### 6.4. Keywords

**Reserved** — cannot be names:

```
aggregate entity actor value enum projection external role app screen primitive texts migration test
extend command event notification error query rule request index
let if else for in while break continue return delete forget
none true false new
```

**Contextual** — keywords only in their position; elsewhere they are ordinary names:

```
id check on fake feature acl
after hasErrors now today me caller schedule cancel self all
given when then matches contains excludes clock exclude
default back binds part children params inputs screens field input
```

The logical operators are symbols (`&&`, `||`, `!`), so `and`, `or`, `not` and `is` are ordinary names.

For example, `page` is a method of a search (`.page(pageReq)`) and the type `page<T>`, but may be a field name. Built-in values (`id`, `now`, `me`…) cannot be redeclared as a field, parameter or variable.

### 6.5. Annotations

A mark of a declaration is an **annotation**: `@name` or `@name(arguments)`. It goes on the line above the declaration, or in front of a parameter or a short field on the same line. Several annotations may share a line. The language's own annotations are:

| Annotation | On | Meaning |
|---|---|---|
| `@sensitive`, `@sensitive(subject)` | fields, parameters | Sensitive data: personal data, tokens, secrets (§20) |
| `@was(oldName)` | fields, parameters, enum values, commands, queries | The old name for clients of earlier API versions (§31.3.1) |
| `@unique(error)` | indexes | A unique index and the error on a violation (§10.2) |
| `@create` | commands | A create command (§10.3) |
| `@title("…")` | apps, screens, commands, events, errors, notifications | The title (§22); of a command, an event, an error or a notification — its text for people with its parameters in braces (§14) |
| `@mcp("…")`, `@mcp(hidden)` | public commands and queries, their parameters | The description for an agent, or a method kept from agents (§31.3.2) |
| `@slo(p99: 10ms)` | commands, queries | The call's objective by percentile: p50, p80, p95, p99, each a duration literal (anything else is E0012); the engine's alert fires when the percentile is over it, a call over it is logged at `warn` and its trace kept; without one the environment's default for its kind applies (`slo` of `engine.yaml`), and `reasonr check --slo` lists such calls |
| `@language(code)`, `@platforms(…)`, `@auto` | apps | The base language, the platforms, the automatic UI (§22.2) |
| `@feature(name, …)` | tests | Feature flags turned on in the test (§23.4) |

An annotation the declaration does not allow is error E0023. Modules and the engine adapters may declare their own annotations: they carry meaning only, and the engine configuration decides how they are built.

```rr fragment
actor Customer
  id uuid
  @sensitive phone string?

  @unique(phoneTaken)
  index byPhone(phone)

  @create
  command(admin) Register(@sensitive phoneNumber string)
    registered(phoneNumber: phoneNumber)
```

The syntax of v0.2 — trailing words such as `personal`, `unique phoneTaken`, `create`, `and`, `is none`, search sections without dots — is error E0022, and `reasonr fmt --migrate` rewrites it.
