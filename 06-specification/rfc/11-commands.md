## 11. Commands

### 11.1. Public and private

| Name | Visibility | Who may call it |
|---|---|---|
| Capitalized: `Cancel` | Public | API, UI, other commands, timers |
| Lowercase: `assignDriver` | Private | Only other commands (of its own or another entity) and timers |

Access to a public command is given in parentheses ([§19](19-access-roles-and-actors.md#19-access-roles-and-actors)):

```rr skip
command(admin) Register(driverName string, driverCar Car)        # role admin
command(self) GoOnline()                                         # the actor itself
command(customer, support) Cancel(reason string)                 # the order's customer || role support
command Ping()                                                   # any authenticated caller
command offerOrder(orderId Order.Id, pickup GeoPoint)             # private
```

### 11.2. What a command can do

| # | Capability | Syntax |
|---|---|---|
| 1 | Call a command of its own entity | `searchAgain(skipped: driverId)` |
| 2 | Access any entity by identifier and call its command | `[driverId].offerOrder(...)`, `[driver]?.releaseOrder(...)` |
| 3 | Check that an entity exists | `if [orderId]`, `if ![target]` |
| 4 | Create an entity — call a command on a new id | `[new Order.Id].place(...)` |
| 5 | Raise an event of the current entity | `driverAssigned(driverId: driverId)` |
| 6 | Send a notification | `orderPlaced(orderId: id)`, addressed: `... to customer` |
| 7 | Raise an error | `offerNoLongerValid()` |
| 8 | Write a whole projection row (upsert) | `OrderMart(id: OrderMart.Id(id), status: status, placedAt: placedAt)` |
| 9 | Delete a projection row | `delete(martId)` |
| 10 | Schedule a timer | `let t = schedule(at: now + 20s, run: expireOffer(driverId: d))` |
| 11 | Delete a timer | `cancel(offerTimer)` |
| 12 | Send a request to an external system | `Matching.findDriver(orderId: id, ...)` |
| 13 | Crypto-shred a subject's data | `forget(id)` |
| 14 | Declare a local variable | `let total = price.times(2)`, `let perKm decimal = 30` |
| 15 | Assign a local variable | `total = total.times(0.9)` |
| 16 | Read (but not change) arguments and fields | `if status == offered` |
| 17 | Call a rule | `perKmRate(requestedClass: requestedClass)` |
| 18 | Branches and loops | `if` / `else if` / `else`, `for x in xs`, `while`, `break`, `continue`, `return` |
| 19 | Check for errors | `if hasErrors` |
| 20 | See the state after events | `after.balance` |

What a command **cannot** do: change fields directly, read fields of other entities, call queries, wait for an external system's answer, return a value.

### 11.3. Calls and the naming rule

- A call to another entity uses a dot and named arguments: `[driverId].appointOrder(orderId: orderId)`. A command of its own entity is called without a prefix: `appointOrder(orderId: orderId)`.
- Names of **fields**, **parameters** and **local variables** must not coincide. Then `driver = driverId` reads unambiguously: the field on the left, the argument on the right.
- As a statement, `Type(...)` means only a projection upsert. A value object constructor on its own line (`Money(amount: 1, currency: rub)`) is a "value not used" error.

### 11.4. Errors

An error **does not stop** a command by itself: it is added to the error list. So all validation errors can be collected at once:

```rr fragment
if sum <= 0
  invalidSum(sum: sum)
if frozen
  accountFrozen(accountId: id)
if hasErrors
  return
```

- `return` stops the command.
- Errors of nested calls, including calls to other entities, go to the same list. After a call, `if hasErrors` can skip unneeded work.
- **An error cannot be caught or cancelled.** If there is at least one error in the end, the engine applies none of the effects, and the client gets the error list. The client may be a person, an external system or a timer.
- A forgotten `return` is no disaster: the effects are not applied anyway.

If one entity must react to a situation in another without cancelling everything, the other entity **calls a command** of the first. Errors are addressed to the client.

### 11.5. Fields, `after` and state visibility

- **Fields inside a command are a snapshot** taken when it starts. They do not change until the command ends, even after events are raised. Conditions check the "before" state, and the code is easier to review.
- **`after`** is a snapshot with the events this command has already raised applied. It checks "after" invariants:

```rr fragment
withdrawn(amount: sum)
if after.balance < -overdraft
  insufficientFunds(available: balance + overdraft)
  return
```

- A **nested call** of a command of the same entity, reentrant included (A → B → A), starts from the current state with every event raised so far applied. This is normal behavior.
- Fields of **other** entities are not available in commands. Another entity can be reached only through its commands, and only its existence can be checked.

### 11.6. External requests and splitting commands

A command cannot wait for an external system's answer. The request leaves after commit, and the answer arrives as **a separate call of a public command** ([§18](18-external-systems.md#18-external-systems)). So:

- if the logic needs an external request midway, the command splits in two: "before the request" and "reaction to the answer";
- if data from an external system is needed **before** the command starts, the client gets it through the external integration service and calls the command with the data ready.
