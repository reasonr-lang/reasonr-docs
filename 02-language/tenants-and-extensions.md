# Tenants and extensions

One deployment serves many customers. Each is a **tenant** with its own isolated data, and the model knows nothing about it: isolation is the engine's. A customer who needs its own fields and behavior gets an **extension**: a customization of the shared model, compiled and tested with it, with no fork. RFC [§21](../06-specification/rfc/21-multitenancy-and-extensions.md#21-multitenancy-and-extensions).

## Tenants

- **Isolation is the engine's.** The engine learns the tenant at sign-in and isolates its data the configured way: a tenant column with the database's row-level security, a schema per tenant, or a database per tenant. A call never reaches another tenant's data.
- **A tenant and a model are two things.** A data tenant is the key of isolation; a model is the program that runs its calls, the base one or one with an extension. `engine.yaml` maps each tenant to its model, so `acme-prod` and `acme-staging` may both run the model `acme`, and the tests' ephemeral tenants run the base.

## Extensions

An extension is the directory `extensions/<name>/`, the name being the directory's. For the tenants that use it, the model is the base plus the extension, built by the same compiler with the same checks.

```rr
role customer

value Money
  amount decimal

aggregate Order
  id uuid
  price Money
  km decimal

  @create
  command(customer) Place(distanceKm decimal)
    placed(orderPrice: Money(amount: round(distanceKm * perKmRate(), 2)), distance: distanceKm)

  event placed(orderPrice Money, distance decimal)
    price = orderPrice
    km = distance

  ## The rate per kilometer. An extension may override it.
  rule perKmRate() decimal
    return 30

# file: extensions/acme/order.rr
extend Order
  costCenter string?

  ## A corporate customer sets the cost center
  command(customer) SetCostCenter(code string)
    if code.length == 0
      invalidCostCenter()
      return
    costCenterSet(code: code)

  event costCenterSet(code string)
    costCenter = code

  ## The corporate limit on a ride's price
  on placed
    if orderPrice.amount > 5000
      orderLimitExceeded(limit: 5000)

  ## The corporate rate
  rule perKmRate() decimal
    return 25

  error invalidCostCenter
  error orderLimitExceeded(limit decimal)
```

There are three mechanisms:

1. **`extend` adds** fields, indexes, commands, events, notifications, errors and queries to an entity, and lines to a part of a screen (`extend Screen.Part`). It changes and removes nothing of the base, and its names must not clash. A projection cannot be extended (E1010): the base writes its rows whole and would drop the extension's fields, so an extension keeps its data in its own projection.
2. **`on event` reacts** to a base event, in the same unit of work after the command that raised it. It sees the event's arguments, the entity's fields and `after`. It may raise the extension's events, call commands, set timers, send requests, write projections, and **raise errors**: that is how an extension adds a check, and the error cancels the base command.
3. **`rule` replaces** an extension point. The base declares a rule, a pure function with a default body; an extension gives it another body with the same signature. Rules are not called in events, or replaying events would depend on the extension.

An extension may also declare its own entities, projections, queries, screens, apps, primitives and tests. `extend Screen.Part` adds to the only line of that part on the screen (two such lines are E1011).

## A customer's extension

An extension in the base's module is the owner's and sees everything. A customer's — `trust(customer)`, or one built against the base's package, without its sources — names only the base's surface (`reasonr surface`) and adds to it: `in Command(…)` checks before a public command, `in Query(…)` filters, orders and columns of a list, `extend Screen.slot` lines, `hide`, `move`, `label`, `readonly` of a screen's elements. See [RFC §21.4](../06-specification/rfc/21-multitenancy-and-extensions.md#214-customers-extensions).

## Tests

**The base tests run for every extension.** An extension that changes behavior on purpose excludes a base test explicitly, with a reason visible in review:

```rr skip
exclude(test: "A customer orders a taxi", reason: "acme has a 5000 limit")
```

`reasonr check` checks the base model and every extension's; `--extension acme` checks one. `reasonrd test` runs the base and each extension the same way.

## How the engine runs it

There is one interpreter. The engine keeps a compiled program per extension, sharing the base's bytecode, and picks the program by the caller's tenant. How extension fields are stored (columns, a document's fields, a side table) is the engine's choice.

## Why

- [Extensions, not forks](../07-why/structure.md#extensions-not-forks): a customer's changes compiled and tested with the base.
- [Isolation in the engine](../07-why/structure.md#isolation-in-the-engine): a model that cannot reach another tenant.

## In the guide

For product engineers, by task: [2.9. Computing the price: rules](../08-guide/2-many-things/9-rules.md), [7.3. One clinic of the chain is different](../08-guide/7-growing/3-extensions.md).
