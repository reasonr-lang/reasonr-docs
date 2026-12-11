## 1. Summary

ReasonR is a strongly typed interpreted language for business logic. Structure is set by indentation, as in YAML; a colon is used only to pass arguments. A ReasonR program — a **model** — describes **what** the system does: entities, commands, events, queries, projections, timers, integrations and the user interface. The model does not describe **how** all of this is stored, delivered or drawn.

The **engine** takes care of technology: storage, transactions, delivery, the HTTP API, UI rendering, calls to external systems, encryption, tenant isolation. The same model can run on different engines: on PostgreSQL with one ACID transaction, on a sharded store, or entirely in memory for tests.

The roles are:

- the **product engineer** builds a feature end to end: writes the model, possibly together with an AI agent, assembles the interface from ready-made primitives and writes acceptance tests. They know only ReasonR — no Go, no TypeScript. There is no separate analyst role: the product engineer is the analyst, the backend and frontend developer and the tester at once;
- **engine developers** own the generic data layer: stores, transactions, delivery, the API, encryption, tenants;
- **integration developers** write the integration service — implementations of the external systems declared in the model (§18);
- **UI developers** build interface primitives — display patterns and controls (for example, "a paged list of entities with a filter", "a multiselect with autocomplete to find an entity") from which the product engineer assembles screens;
- the **architect** controls non-functional requirements in one place — the engine.

When a feature lacks a primitive, an integration or an engine capability, the product engineer **orders** it from the developers concerned; everything else they do themselves. The goal is that product engineers build 95–99 % of features and business logic code is the largest layer of the system.

```rr fragment
aggregate Order
  id uuid
  status OrderStatus
  driver Driver.Id?

  command assignDriver(driverId Driver.Id)
    if status != offered
      offerNoLongerValid()
      return
    driverAssigned(driverId: driverId)

  event driverAssigned(driverId Driver.Id)
    driver = driverId
    status = assigned

  error offerNoLongerValid
```
