# 7.1. Billing apart from the clinic

## The task

The clinic grows, and billing becomes its own department with its own people and words. For the clinic, a "visit" has a doctor and a time; for billing, it is an invoice with an amount and a payment. When a visit happens, billing issues an invoice.

## The tool

A **bounded context** is a part of the system with its own model and its own words. In a project, each is a folder: `src/contexts/Clinic/`, `src/contexts/Billing/`. They meet only in an **ACL**, the anti-corruption layer: a file of the receiving context that translates the other's facts into its own.

```rr skip
# src/contexts/Clinic/model/appointment.rr
aggregate Appointment
  ...
  @when(booked)
  command(doctor) Visit()
    visited(fee: price)
    ...

  event visited(fee decimal)
    status = visited
```

```rr skip
# src/contexts/Billing/invoice.rr
## An invoice for one visit
aggregate Invoice
  id uuid
  amount decimal
  paid bool

  command issue(sum decimal)
    issued(sum: sum)

  event issued(sum decimal)
    amount = sum
```

```rr skip
# src/contexts/Billing/clinic.acl.rr
acl Clinic
  ## A visit is billed: the invoice has the appointment's identifier
  on Clinic.Appointment.visited
    [Invoice.Id(id)].issue(sum: fee)
```

These are the clinic's own files, in [`examples/clinic`](../../examples/clinic/src/contexts/Billing).

## Read it

- `acl Clinic`, in Billing's folder: Billing's view of the clinic.
- `on Clinic.Appointment.visited`: when the clinic's fact "visited" happens...
- `[Invoice.Id(id)].issue(sum: fee)`: ...Billing issues an invoice with the visit's identifier and fee. `id` is the appointment's; `Invoice.Id(id)` makes an invoice identifier of it, one invoice per visit.
- Billing has no `Appointment`, and the clinic has no `Invoice`: each sees only its own.

## The limit and why

**One context does not use another's types or calls, except in its ACL.** Writing `Clinic.Appointment.Id` in Billing's invoice, or calling a clinic command from Billing, is a compile error.

Why:

- **Each department keeps its words.** "Visit" in the clinic and "invoice" in billing can each change without breaking the other, as long as the ACL still translates.
- **The coupling is in one file.** Everything Billing depends on from the clinic is in `clinic.acl.rr`, easy to review.
- **A context can leave.** When billing becomes a service of its own, its folder goes with its ACL, and nothing else changes; `reasonr extract Billing` lists what to check before.

An ACL may also translate the other's **actors** (`actor Payer = Clinic.Patient`: a clinic patient acts as a payer) and read its queries. See [contexts and the ACL](../../02-language/contexts-and-acl.md).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The clinic's test of a visit checks the invoice too, across the two contexts:

```rr skip
  when
    [a1].Visit().as(d1)
  then
    Appointment.Card(appointmentId: a1).as(d1).matches(status: visited)
    Invoice.Unpaid().as(admin).contains(amount: 50)
```

The reaction runs in the same unit of work as the visit: if billing refused, the visit would not be marked either.

## When it goes wrong

Billing using the clinic's type outside the ACL:

```text
error E1407: Clinic.Appointment belongs to context Clinic: another context sees its model only in its own ACL (acl Clinic): entities with their public commands and events, values and enums
```

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

In [`examples/clinic`](../../examples/clinic), a cancelled visit should cancel its invoice if one was issued. Which file changes, and what does the reaction look like? Answer: [appendix E, 7.1](../appendix/e-answers.md#71-billing-apart-from-the-clinic).

Next: [the reception's board: projections](2-projections.md).
