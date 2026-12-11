# Commands

A **command** runs business logic: it checks the call against the rules and the entity's state, decides what happens and says so with events, errors, notifications and requests. It returns nothing; what it changed, queries read. Every call of a command from outside is one **unit of work**: all its effects happen, or none. RFC [§11](../06-specification/rfc/11-commands.md#11-commands).

```rr
role customer
role support

enum OrderStatus
  searching
  assigned
  cancelled

actor Driver
  id uuid

  command releaseOrder(orderId Order.Id)
    released(orderId: orderId)

  event released(orderId Order.Id)

aggregate Order
  id uuid
  status OrderStatus
  driver Driver.Id?

  command(customer, support) Cancel(reason string)
    if status == cancelled
      alreadyCancelled()
    if reason.trim() == ""
      reasonRequired()
    if hasErrors
      return
    cancelled(why: reason)
    [driver]?.releaseOrder(orderId: id)

  event cancelled(why string)
    status = cancelled

  error alreadyCancelled
  error reasonRequired
```

## Public and private

| Name | Who calls it |
|---|---|
| `Cancel` (capitalized): public | the API, the interface, other commands, timers |
| `releaseOrder` (lowercase): private | other commands of any entity, timers |

**Access** to a public command is in parentheses; any one entry admits the caller ([access](access.md)):

```rr skip
command(admin) Register(…)            # the role admin
command(self) GoOnline()              # the actor itself
command(customer, support) Cancel(…)  # the order's customer, or the role support
command Ping()                        # any signed-in caller
```

## Descriptions for agents

A public command or query is also a tool of the model's [MCP](../03-engine/mcp.md): an agent acting for a person calls it. The agent decides from its description, so the description is written for it: when to use the method, what to ask the person first, what happens.

```rr
role receptionist

aggregate Appointment
  id uuid

  ## A visit is moved
  @mcp("Moves a visit to another time. Ask the patient which time suits them.")
  command(receptionist) Move(@mcp("The new time, in the clinic's zone") visitAt timestamp)
    moved(at: visitAt)

  ## Removes every cancelled visit of the year
  @mcp(hidden)
  command(receptionist) Purge()
    moved(at: now)

  event moved(at timestamp)
```

- **`@mcp("…")`** above a public command or query is its description for an agent; in front of a parameter, the parameter's.
- **`##`** stays the documentation for people: the hover, `reasonr explain`, OpenAPI, and the tool's title.
- **`@mcp(hidden)`** keeps a public method from agents: it is no tool, and a call by its name is refused.
- A public method without `@mcp` is warning W1011, once per type; its fix copies each method's `##` text as a start. Methods only external systems call are not counted.
- `@mcp` stands only on public commands and queries and their parameters (E0023 elsewhere).

## What a command may do

| | |
|---|---|
| Raise an event of its entity | `cancelled(why: reason)` |
| Call a command of its own entity | `searchAgain(skipped: driverId)` |
| Call another entity's command by its identifier | `[driverId].offer(…)`, `[driver]?.release(…)` (only if it exists) |
| Create an entity | `[new Order.Id].place(…)`: a command on an identifier with no entity yet |
| Check that an entity exists | `if [orderId]`, `if ![target]` |
| Raise an error | `alreadyCancelled()` |
| Notify | `orderPlaced(orderId: id)`, `driverOnTheWay(to: customer)` |
| Write or delete a projection's row | `OrderMart(id: …, …)`, `delete(martId)` |
| Schedule and cancel a timer | `let t = schedule(at: now + 20s, run: expire())`, `cancel(t)` |
| Send a request to an external system | `Payments.charge(…)` |
| Run a command over many records | `fanout(over: …, run: …)` |
| Forget a subject's sensitive data | `forget(id)` |
| Read its arguments and its own fields, call its rules | `if status == searching`, `perKm(cls: carClass)` |
| Use variables, branches, loops | `let`, `if`, `for`, `while`, `match`, `return` |

What a command **may not** do: change a field itself (only events do), read another entity's fields (E0217), call a query (E0303), wait for an external system's answer, return a value. What it needs from other records it gets as arguments, or reads in a [`prepare`](prepare.md) block before its unit of work.

## Errors do not stop a command

An error adds to the call's list of errors and the command goes on, so one call reports every broken rule at once. `if hasErrors` then `return` stops it. Errors of nested calls, other entities' included, join the same list.

**An error cannot be caught.** If the call ends with an error, the engine applies none of its effects (no event, no row, no timer, no request, no notification) and the client gets the errors. A forgotten `return` is no disaster: nothing applies anyway. When one entity must react to another's situation without cancelling the call, the other entity calls one of its commands instead.

## Fields during a command

- **Fields are a snapshot** taken when the command starts. They do not change while it runs, even after it raises events: conditions check the state before, and the code reads in one order.
- **A nested call** of the same entity's command starts from the state with every event raised so far, and so does a call that comes back to the entity (A → B → A).

### after

**`after`** is the entity with the events this command raised so far applied. It checks an invariant of the result:

```rr
aggregate Account
  id uuid
  balance decimal
  overdraft decimal

  command(owner) Withdraw(sum decimal)
    withdrawn(amount: sum)
    if after.balance < -overdraft
      insufficientFunds(available: balance + overdraft)

  event withdrawn(amount decimal)
    balance = balance - amount

  error insufficientFunds(available decimal)

role owner
```

## Calls and names

- Another entity's command is called with a dot and named arguments, `[driverId].offer(orderId: id)`; the entity's own without a prefix, `offer(orderId: id)`.
- A line that is only `Type(…)` writes a projection's row. A value built on a line of its own does nothing and is an error.
- A command that recurses forever is E0401.

## External requests split a command

A command does not wait for another system. A request leaves after the unit of work commits, and the system answers by calling a public command ([external systems](external-systems.md)). So a process that needs an answer midway is two commands: the one that asks and the one that takes the answer. Data needed before the command starts, the client brings as arguments, or `prepare` reads from an [external query](external-systems.md#external-queries).

## How the engine runs it

The engine checks the caller's access and the arguments' types and `check`s, runs [`prepare`](prepare.md) if there is one, then runs the command in memory against the entities' current state, collecting events, rows, timers, requests and notifications. With no errors it commits them all in one transaction (or one write of the engine's kind) and only then sends the requests and notifications. A conflict with a concurrent call reruns the command on the new state. The page [execution](execution.md) has the whole story.

## Why

- [Commands return nothing](../07-why/model.md#commands-return-nothing): the separation of decisions and reading.
- [Errors are collected, never caught](../07-why/model.md#errors-are-collected-never-caught).
- [No reads of other entities in a command](../07-why/model.md#no-reads-of-other-entities-in-a-command).
- [Descriptions for agents as annotations](../07-why/integrations.md#descriptions-for-agents-as-annotations).

## In the guide

For product engineers, by task: [1.3. Changing data: commands and events](../08-guide/1-one-thing/3-commands-and-events.md), [1.4. What a command sees](../08-guide/1-one-thing/4-the-snapshot.md), [2.2. Another record in a command](../08-guide/2-many-things/2-another-record.md), [2.3. Two records at once](../08-guide/2-many-things/3-two-records-at-once.md).
