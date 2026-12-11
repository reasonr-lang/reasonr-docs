# Feature flags

New work ships to production switched off, then rolls out to one person, a role, a tenant, everyone, without a restart, and switches off again if something goes wrong. A **feature flag** is a boolean of a bounded context that the code reads. The language keeps flags simple to remove: one flag a condition, no flag in events, tests that switch each flag on. RFC [§23.4](../06-specification/rfc/23-project-parts-and-directories.md#234-feature-flags).

```rr
role customer

## Tips for the driver after the ride
feature tips(since: date"2026-11-07")

aggregate Order
  id uuid
  tip decimal

  command(customer) LeaveTip(amount decimal)
    if tips
      tipped(amount: amount)
    else
      tipsDisabled()

  event tipped(amount decimal)
    tip = amount

  error tipsDisabled

  query(customer) Card(orderId Order.Id) OrderCard
    return OrderCard(tip: [orderId]?.tip ?? 0)

value OrderCard
  tip decimal
```

## The rules

- **Declaration:** `feature name(since: date"YYYY-MM-DD")` at the top of a context's file, with a `##` description; the date is the day it was added (E1501). A flag's full name is `Ordering.tips`; in its own context it is `tips`.
- **Where it is read:** as a `bool` in commands, queries, rules, `on` reactions and layouts (`Edit(Order.LeaveTip, visible: tips)`). Not in events (their replay must not depend on a rollout: pass the value as a parameter), nor in values' methods and checks, defaults, migrations or fakes (E1504).
- **No nesting.** A condition has one flag (E1503), and inside a branch of a condition with a flag, `else` included, no flag is read (E1502). Calling a command that reads its own flag is not nesting.
- At most 256 flags a model (E1506).

## Tests

```rr continue test
# file: tips.test.rr
let o1 = new Order.Id

test "Without tips, a tip is refused"
  when
    [o1].LeaveTip(amount: 5).as(customer)
  then
    error(tipsDisabled())

@feature(tips)
test "A customer leaves a tip"
  when
    [o1].LeaveTip(amount: 5).as(customer)
  then
    Order.Card(orderId: o1).as(customer).matches(tip: 5)
```

`@feature(tips)` switches flags on for the whole test; without it every flag is off. **Old tests do not change:** they check the behavior with the flag off and must still pass. A flag no test switches on is W1501, and `reasonr impact --base origin/main` rejects a change that adds a flag and changes an old test.

## Rollout

A flag is on for a caller if it is on at any level:

| Level | Command |
|---|---|
| an actor | `reasonrd feature on Ordering.tips --actor Ordering.Customer:<id> --tenant acme-prod` |
| a role in a tenant | `reasonrd feature on Ordering.tips --role admin --tenant acme-prod` |
| a tenant | `reasonrd feature on Ordering.tips --tenant acme-prod` |
| everyone | `reasonrd feature on Ordering.tips --all` |

`reasonrd feature off Ordering.tips` switches it off at every level, or at one with a level's flag. `reasonrd feature list` shows the flags with their date, age, description and rollout. The interface hides a node under a switched-off flag.

## Removal

Once a flag is on for everyone, remove it: `reasonr feature remove tips` keeps the "on" branch and drops the condition, the `else`, the declaration and the flag in the tests' annotations; `--off` keeps the "off" branch and drops the tests that switched it on. The old tests that checked the previous behavior are fixed in the same change. `reasonr feature list` lists the flags of the sources, their age and the places that read them.

## How the engine runs it

The engine computes the flags once, for the caller of the root call, and the whole unit of work sees the same set, its reactions included. A timer's command and an external system's answer run with their caller's flags; a command that needs the value at the time it scheduled passes it as a parameter. The state lives in a store (`features` in `engine.yaml`, the main store by default), with a journal of every change; instances learn of a change through the notification hub. The code under a flag is always in the program and its schema, so switching on needs no migration.

## Why

- [Flags in the language](../07-why/structure.md#feature-flags-in-the-language): rollout without a restart, removal by a tool.

## In the guide

For product engineers, by task: [7.4. Shipping before it is finished: feature flags](../08-guide/7-growing/4-feature-flags.md).
