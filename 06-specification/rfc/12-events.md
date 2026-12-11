## 12. Events

1. Assign entity fields the values of arguments or **pure expressions** of arguments and current fields.
2. Are raised from a command by name with named arguments: `orderAppointed(orderId: orderId)`.
3. Event argument names must not coincide with entity field names.
4. An event body consists **only of assignments** to fields; it may be empty, and then the event just records a fact. An event cannot use `if`, loops, calls, rules, `now` or `new`. So an event is deterministic and replayable.
5. Event arguments need not go to fields (for example, `reason` or `at`): they stay part of the event, and the engine decides what to do with them.

```rr fragment
event placed(customerId Customer.Id, orderRoute Route, requestedClass CarClass, orderPrice Money, at timestamp)
  customer = customerId
  route = orderRoute
  carClass = requestedClass
  price = orderPrice
  placedAt = at
  status = searching

event driverSkipped(driverId Driver.Id)
  declinedBy = declinedBy.with(driverId)
  candidate = none
  status = searching
```

> **Decision.** The original rule "events assign fields the values of arguments" is extended to pure expressions (`declinedBy.with(driverId)`). Otherwise every event would have to carry the whole collection.
