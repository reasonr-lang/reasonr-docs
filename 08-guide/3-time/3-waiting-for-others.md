# 3.3. Waiting for another system

## The task

Booking a surgery takes a deposit by card. The payment service answers in a few seconds, sometimes later, sometimes never. The visit is booked when the deposit is paid; if the card is declined, or there is no answer in 15 minutes, the visit is cancelled.

## The tool

A process with a wait in the middle is **two commands**: the first asks and ends; the answer comes as a second command. A timer covers "no answer".

```rr
role receptionist
role payments

enum VisitStatus
  awaitingPayment
  booked
  cancelled

value VisitCard
  status VisitStatus

## The card payment service; it answers with Paid or Declined
external(payments) Payments
  request charge(appointmentId Appointment.Id, amount decimal)

aggregate Appointment
  id uuid
  status VisitStatus

  machine(status, [
    awaitingPayment: [booked, cancelled],
    booked: [cancelled],
  ])
  timeout(awaitingPayment, after: 15m, go: cancelled)

  command(receptionist) Book(deposit decimal)
    Payments.charge(appointmentId: id, amount: deposit)
    requested()

  @when(awaitingPayment)
  command(payments) Paid()
    paid()

  @when(awaitingPayment)
  command(payments) Declined(reason string)
    declined(reason: reason)

  event requested()

  event paid()
    status = booked

  event declined(reason string)
    status = cancelled

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(status: [appointmentId]?.status ?? awaitingPayment)
```

## Read it

1. `Book` sends the request `Payments.charge(...)` and records that it is waiting. It ends there: the visit is `awaitingPayment`.
2. The payment service does its work, then calls `Paid()` or `Declined(...)` on the visit, as a user with the role `payments`.
3. `timeout(awaitingPayment, after: 15m, go: cancelled)`: no answer in 15 minutes cancels the visit.
4. `@when(awaitingPayment)` on the answers: a late `Paid()` for a visit already cancelled is refused, and the payment service learns it should refund.

## The limit and why

**A command never waits for an answer.** A request to another system returns nothing, and it is sent only **after** the command's changes are saved.

Why:

- **Nothing hangs on someone else's slowness.** A command takes microseconds; a payment may take a minute. A command that waited would hold the visit, and every other request for it, for that minute.
- **No money for a refused booking.** Because the request leaves only after the booking is saved, a booking that fails, on its last line, never charges a card.
- **Every outcome is written down.** The answers and the silence are three named steps, each with its test. A process drawn in BPMN with a message wait and a timer boundary event becomes exactly this.

When a value from another system is needed **before** acting, for example "is this policy insured?", it is read in `prepare` ([lesson 6.4](../6-outside/4-external-queries.md)).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: pay.test.rr
test "A paid deposit books the visit"
  let a1 = new Appointment.Id
  given
    [a1].Book(deposit: 36).as(receptionist)
  when
    [a1].Paid().as(payments)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: booked)

test "A booking asks the payment service for the deposit"
  let a1 = new Appointment.Id
  when
    [a1].Book(deposit: 36).as(receptionist)
  then
    request(Payments.charge(appointmentId: a1, amount: 36))

test "No answer in 15 minutes cancels the visit"
  let a1 = new Appointment.Id
  given
    [a1].Book(deposit: 36).as(receptionist)
  when
    clock(+15m)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: cancelled)
```

In the tests the payment service is played by the test itself, `.as(payments)`, or by a **fake**, a stand-in written in ReasonR ([lesson 6.3](../6-outside/3-fakes.md)).

## When it goes wrong

Expecting an answer from a request:

```rr fails E0214
role payments

external(payments) Payments
  request charge(amount decimal)

aggregate Appointment
  id uuid
  paid bool

  command book()
    let ok bool = Payments.charge(amount: 36)
    if ok
      paidSet()

  event paidSet()
    paid = true
```

```text
error E0214: 'Payments.charge' returns nothing: write the call as a separate statement
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0214`.

## Try it

A declined card leaves the reason on the card: add `reason string?` to `VisitCard` and to the appointment, set by `declined`. Answer: [appendix E, 3.3](../appendix/e-answers.md#33-waiting-for-another-system).

Next: [clinics in several cities](4-time-zones.md).
