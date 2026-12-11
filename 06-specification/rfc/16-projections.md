## 16. Projections

1. **An own identifier, like an entity's:** type `OrderMart.Id`. Row access is `[martId]`; the identifier type makes it unambiguous that this is the `OrderMart` projection.
2. Identifier strategies are the same as for an entity (`uuid`, `sequence`, `string`, composite). There is one more: **based on an entity identifier**. A "one row per order" projection declares `id Order.Id`, and then `OrderMart.Id` is a separate nominal type with an `Order.Id` inside. The conversion is explicit both ways: `OrderMart.Id(orderId)` and `Order.Id(martId)`.
3. Fields have default values, as an entity's do.
4. Writing a row (upsert) is a call by name with named arguments: `OrderMart(id: OrderMart.Id(orderId), status: status, placedAt: placedAt)`. **A row is written whole:** every field is passed except optional ones (`T?`) and fields with an explicit `= value`, otherwise error E0305; fields not passed get their default (`none` or the explicit one) rather than keep the previous value. The row is written by the entity that has all its data; data of other entities comes to it as command arguments (in the taxi, `Driver.Accept` passes the driver name and the car plate to `Order.assignDriver`). So the order of writes does not matter: a row has a version — the position of its unit of work — and a write applies only if its version is greater than the stored one. An asynchronous projection applies writes in any order; a repeat is safe.
5. Deletion: `delete(martId)`. A deleted row remembers the deletion version: a late write with a smaller version does not resurrect it.
6. A projection declares indexes (unique ones included) and queries the same way an entity does.
7. Where and how projections are stored is up to the engine.
8. Purpose: fast search over a schema optimized for search, when the search spans data of several entities.

There are no bulk projection updates: a row is updated only by `id`.
