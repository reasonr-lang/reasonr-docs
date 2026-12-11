## 21. Multitenancy and extensions

### 21.1. Isolation

**Data isolation is the engine's concern.** The model knows nothing about tenants. The engine determines the tenant at authentication and isolates data the chosen way: a `tenant` column with RLS (Row-Level Security — PostgreSQL policies that show a query only the rows of the current tenant at the database level), a schema per tenant or a separate database. Access across tenants is impossible.

**A data tenant and a model with an extension are different things.** A data tenant is the isolation key of rows in stores. A model is the program that runs its commands: the base one or one with an extension (§21.2). The engine configuration says which model a data tenant uses (§31.1). Many data tenants may use one model: for example, `acme-prod` and `acme-staging` with model `acme`, or the ephemeral tenants of tests (§27.3).

### 21.2. Customization: extensions

The base model is shared by everyone. A customer who needs their own fields and behavior gets an **extension** — a customization for that customer: files `extensions/<name>/*.rr`, the extension name is the directory name. A **tenant** is a different notion: a client with its own isolated data (§21.1). The engine configuration says which extension a data tenant has (§31.1); several data tenants may use one extension. For them, **the effective model = base + extension**. The same compiler compiles and tests it, with the same guarantees.

There are three mechanisms.

**1. `extend` — add** without changing the base. An entity or actor can get fields, indexes, commands, events, notifications, errors, queries; a screen — nodes in a part (`extend Screen.Part`). Base members cannot be changed or removed, and names must not clash. A projection cannot be extended (E1010): the base model writes its row whole (§16) and would drop the extension's fields; an extension keeps its data in its own projection.

**2. `on <event>` — a reaction to a base event.** It runs in the same unit of work after the command that raised the event. A reaction sees the event arguments, the entity fields (read-only) and `after`. A reaction may:

- raise extension events;
- call commands;
- set timers;
- send requests;
- update projections;
- **raise errors** — this is how an extension adds its own checks, and the error cancels the whole base command.

**3. `rule` — override an extension point.** The base model declares a rule — a pure function with a default body. An extension may replace its body, keeping the signature. Rules cannot be called in events, otherwise replaying events would depend on the extension.

```rr fragment
# base model
aggregate Order
  ...
  ## Rate per kilometer. An extension may override it.
  rule perKmRate(requestedClass CarClass) decimal
    if requestedClass == comfort
      return 45
    return 30
```

```rr from=compiler:examples/taxi/src/extensions/acme/contexts/Ordering/order.rr
# taxi/extensions/acme/contexts/Ordering/order.rr
extend Order
  costCenter string?

  ## A corporate customer sets the cost center
  @mcp("A corporate customer sets the cost center")
  command(customer) SetCostCenter(code string)
    if code.length == 0
      invalidCostCenter()
      return
    costCenterSet(code: code)

  event costCenterSet(code string)
    costCenter = code

  ## Corporate limit on the ride price
  on placed
    if orderPrice.amount > 5000
      orderLimitExceeded(limit: 5000)

  ## Corporate rate
  rule perKmRate(requestedClass CarClass) decimal
    return 25

  error invalidCostCenter
  error orderLimitExceeded(limit decimal)

extend MyOrder.Actions
  Edit(Order.SetCostCenter)
```

`extend Screen.Part` adds lines to a part of a screen: `extend MyOrder.Actions` — to the only line of part `Actions` on the screen; if there are several such lines, the extension is an error (E1011). A screen with several parts to extend gets one `extend` per part.

### 21.3. Rules for extensions

- An extension may declare its own entities, projections, queries, screens, apps, primitives and tests.
- **Base tests run for every extension.** If an extension changes behavior on purpose (for example, a limit breaks a base scenario), it excludes the test explicitly, with a reason, visible in review: `exclude(test: "A customer orders a taxi", reason: "acme has a 5000 limit")`.
- The engine chooses how to store extension fields (separate tables, columns, jsonb).
- There is one interpreter. The engine keeps a compiled program per extension; the base model bytecode is shared, and the program is chosen by the caller's data tenant.
