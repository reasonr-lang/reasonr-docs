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

### 21.4. Customers' extensions

An extension is the **owner's** or a **customer's**. The owner's lives in the base's module and sees the whole base, as the base's own code does; the owner mends it when the base changes. A customer's — `trust(customer)` in one of its files, or any extension built against a package — names only the base's **surface**, so the base may change its inside without breaking its customers (E1014 for what is inside). The surface is what the base's consumers see already: its public commands and queries with their parameters and rows, its events and their fields, its errors, notifications and rules, the states of its machines, the value and enum types they name, its screens and their **slots**, its roles and flags (`reasonr surface` prints it, `reasonr surface --against old.json` lists the changes that break the extensions built on old). The aggregates' fields, the private commands and queries, the indexes, the projections and the external systems are inside.

A customer's extension adds to the surface with members of `extend`:

```rr skip
trust(customer)

extend Application
  score int?
  justification string?

  ## Only the candidates scored at least this
  @sorts(score: [desc(score)])
  in Board(minScore int?)
    .where(score >= minScore?)
    .select(score)

  ## After an interview a refusal needs a justification
  in Reject(text string?)
    if stage == interviewed && text == none
      justificationRequired()
      return
    justified(text: text)

  event justified(text string?)
    justification = text

  error justificationRequired

extend Applications.columns
  score

extend ApplicationPage
  hide(Offer)
  move(reason, before: candidate)
  label(Reject, "Reject with a reason")
  readonly(reason)
```

- **`in Command(…)`** gives a public command optional parameters (E1017 for a required one) and lines that run before the base's body, in the same unit of work; a `return` skips the base's body. The form, the API and MCP of the tenant get the parameters; a form that lists its inputs gets theirs.
- **`in Query(…)`** gives a public list optional parameters — its filters —, conditions that compare a field with a parameter or a constant, orders (`@sorts`) and columns (`.select` of the type's fields, optional in the rows). For each order the compiler builds the index: the equalities the base's search always has, the addition's, then the order's keys. E1016 when there is nothing to add to: a private member, a list that builds its page itself, no `@sorts` to add orders to.
- **Screens.** A base names the slots an extension adds lines to: `Actions(slot: approval)`, then `extend ApplicationPage.approval`. `extend Screen` holds `hide`, `move`, `label` and `readonly` of elements named by the model — a command a line calls, a field, a part — never by a text or a position (E1018). A required input made read-only that nothing on the screen fills is E1019.
- **`@required`** base tests (tenant isolation, access) cannot be excluded (E1013). A run lists the excluded tests with their reasons; `--compare` runs them to show what the extension changes.

**Without the sources.** `reasonr build --package -o base.pkg` writes the base for its customers: the surface, the declarations without their bodies, the production and test programs, the tests' scenarios in words — no body of a command, a query, a rule, a reaction or a test. A customer's project says `base: base.pkg` in `reasonr.yaml`; `reasonr check`, `reasonr build`, `reasonrd test` and the server work on it as on sources, and the extension's program links with the base's: the same program the sources give. The engine serves several model files at once, `--model base.rrm,acme.rrm`, each tenant the one it names.

**Contracts.** A customer's contract with the base (`reasonr build --contract --extension acme -o acme.contract`) lists the surface items its extension uses, holds its `*.contract.rr` tests — expectations of the base that name only its surface (E1020) — and its exclusions. The owner keeps the contracts beside the base: `reasonr contracts verify` names each consumer that uses an item gone and builds its tests, `reasonrd test --contracts` runs them, `reasonr contracts usage` lists the items no consumer uses.

**Upgrades.** `reasonr upgrade check new.pkg` says what a new base changes for the extension: the surface it uses, its build, the stored data, whether a downgrade stays possible; `reasonrd test --compare --upgrade new.pkg` lists the tests whose result changes; `reasonrd upgrade trial` tries the upgrade on a copy of a tenant's data on a stand. A base field marked `@was(acme.justification)` takes the extension's field of that name and its values.
