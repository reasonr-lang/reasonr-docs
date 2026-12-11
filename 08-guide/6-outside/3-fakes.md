# 6.3. Testing without the real system: fakes

## The task

The tests of the deposit need the payment service to answer: pay small amounts, decline large ones. The real service is not there in a test, and should not be.

## The tool

A **fake** is a stand-in for an external system, written in ReasonR, used only by tests and local runs. It has fields, events and commands like a record, and an implementation for each request.

```rr
role receptionist
role payments

enum PayStatus
  waiting
  paid
  declined

value PayCard
  status PayStatus

external(payments) Payments
  request charge(appointmentId Appointment.Id, amount decimal)

aggregate Appointment
  id uuid
  status PayStatus

  command(receptionist) TakeDeposit(amount decimal)
    Payments.charge(appointmentId: id, amount: amount)
    requested()

  command(payments) Paid()
    settled(result: paid)

  command(payments) Declined(reason string)
    settled(result: declined)

  event requested()

  event settled(result PayStatus)
    status = result

  query(receptionist) Card(appointmentId Appointment.Id) PayCard
    return PayCard(status: [appointmentId]?.status ?? waiting)

# file: payments.fake.rr
## Payments in tests: charges up to the limit pass
fake Payments
  limit decimal

  command Setup(limitAmount decimal)
    configured(limitAmount: limitAmount)

  event configured(limitAmount decimal)
    limit = limitAmount

  request charge(appointmentId Appointment.Id, amount decimal)
    if amount > limit
      [appointmentId].Declined(reason: "limit exceeded")
      return
    [appointmentId].Paid()
```

## Read it

- `fake Payments`, in a file ending `.fake.rr`: the stand-in for the payment service.
- `limit decimal` and `Setup(...)`: the test tells the fake how to behave.
- `request charge(...)`: what the fake does when the model sends `charge`: it answers by calling `Paid` or `Declined`, as the real service would, with the role `payments`.

## The limit and why

- **A fake is never in production.** It is built only into tests and `reasonrd dev`.
- **Until a test sets it up, it does nothing**: the requests are only recorded, and the test can answer for the system itself.
- **A fake answers only through public commands**, as the real system must.

Why: tests that need a payment service, a matching robot or an insurer run in milliseconds, with no network and no test accounts, and always the same way. And a fake is the most precise specification of what the real system must do: the integration developer gets the declaration, the fake and the tests ([an integration](../how-we-work/5-integration.md)).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: deposit.test.rr
test "A small deposit is paid"
  let a1 = new Appointment.Id
  given
    Payments.Setup(limitAmount: 100)
  when
    [a1].TakeDeposit(amount: 36).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: paid)

test "A large deposit is declined"
  let a1 = new Appointment.Id
  given
    Payments.Setup(limitAmount: 100)
  when
    [a1].TakeDeposit(amount: 360).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: declined)
```

`Payments.Setup(...)` has no `.as(...)`: only a test sets up a fake. The fake's answer happens within the same step, so `then` sees its result.

## When it goes wrong

A fake whose request does not match the system's:

```rr fails E1207
role payments

external(payments) Payments
  request charge(amount decimal)

# file: payments.fake.rr
fake Payments
  request charge(amount int)
    noop()

  command noop()
    nothing()

  event nothing()
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1207`.

## Try it

Let the fake answer **later**, as real payments do: instead of `Paid()` at once, it sets a timer for 5 seconds that calls `Paid()`. Answer: [appendix E, 6.3](../appendix/e-answers.md#63-testing-without-the-real-system-fakes).

Next: [asking another system before acting](4-external-queries.md).
