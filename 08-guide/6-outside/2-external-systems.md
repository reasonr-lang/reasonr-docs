# 6.2. Other systems

## The task

The clinic sends text messages through an SMS service, and takes card payments through a payment service that answers whether a charge went through.

## The tool

Another system is declared as **external**: the requests the model sends to it, and the role it answers with.

```rr
role receptionist
role payments

## Text messages; nobody answers
external Sms
  request send(@sensitive phone string, text string)

## Card payments: the answer comes as Appointment.Paid or Appointment.Declined
external(payments) Payments
  request charge(appointmentId Appointment.Id, amount decimal, timeout Timer.Id)

actor Patient
  id uuid
  @sensitive phone string?

  command remind(text string)
    if phone != none
      Sms.send(phone: phone, text: text)

aggregate Appointment
  id uuid
  paid bool
  charge Timer.Id?

  command(receptionist) TakeDeposit(amount decimal)
    let t = schedule(at: now + 15m, run: noAnswer())
    Payments.charge(appointmentId: id, amount: amount, timeout: t)
    charging(timer: t)

  command(payments) Paid()
    cancel(charge)
    paidSet()

  command(payments) Declined(reason string)
    cancel(charge)
    declined(reason: reason)

  command noAnswer()
    declined(reason: "no answer")

  event charging(timer Timer.Id)
    charge = timer

  event paidSet()
    paid = true

  event declined(reason string)
```

## Read it

- `external Sms` / `request send(...)`: the model may ask the SMS service to send a text. Nobody answers.
- `@sensitive phone string`: the phone travels to the SMS service as sensitive data ([lesson 4.4](../4-people/4-sensitive-data.md)).
- `external(payments) Payments`: the payment service answers as a user with the role `payments`, by calling `Paid` or `Declined`.
- `timeout Timer.Id`: the request's deadline is a timer of the model. Until it fires or is cancelled, the engine keeps retrying to deliver the request; its command `noAnswer` is what happens when nothing came back.

## The limit and why

- **A request returns nothing, and leaves after the change is saved** ([lesson 3.3](../3-time/3-waiting-for-others.md)).
- **The model does not know how.** Addresses, protocols, keys, retries: the engine and the **integration service** handle them. The integration service is a small program an integration developer writes; the engine gives it a ready contract generated from the model (`reasonrd openapi --integrations`).
- **An answer is a public command with the system's role**, checked like any other request.

Why: the model says what the clinic needs from the outside world in its own words. Switching from one SMS provider to another changes the integration service, not a line of the model.

How the task for an integration developer is set and accepted: [an integration](../how-we-work/5-integration.md).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: outside.test.rr
test "A deposit request leaves with its deadline"
  let a1 = new Appointment.Id
  when
    [a1].TakeDeposit(amount: 36).as(receptionist)
  then
    request(Payments.charge(appointmentId: a1, amount: 36))

test "No answer in 15 minutes is a decline"
  let a1 = new Appointment.Id
  given
    [a1].TakeDeposit(amount: 36).as(receptionist)
  when
    clock(+15m)
```

## When it goes wrong

A sensitive value sent in a parameter that is not marked `@sensitive`:

```rr fails E0901
external Sms
  request send(phone string, text string)

actor Patient
  id uuid
  @sensitive phone string?

  command remind()
    if phone != none
      Sms.send(phone: phone, text: "See you tomorrow")
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0901`.

## Try it

Send the patient a text when the deposit is declined: `Paid` and `Declined` know the appointment, so the appointment needs its patient, and the patient sends the text. Answer: [appendix E, 6.2](../appendix/e-answers.md#62-other-systems).

Next: [testing without the real system: fakes](3-fakes.md).
