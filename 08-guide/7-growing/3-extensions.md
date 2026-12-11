# 7.3. One clinic of the chain is different

## The task

The chain runs one model for all its clinics. The Northside clinic takes a deposit of 30 % for visits from 100; the others take none. The other clinics must not notice.

## The tool

A clinic of the chain is a **tenant**: its data is kept apart from the others', always, by the engine. A tenant that needs different behavior gets an **extension**: files in `src/extensions/<name>/` that add to the base model or replace its **rules**.

The base model has a rule for the deposit ([lesson 2.9](../2-many-things/9-rules.md)):

```rr skip
# src/contexts/Clinic/model/appointment.rr
  ## The share of the price paid when booking; none in the base clinic
  rule prepayment(fee decimal) decimal
    return 0
```

And Northside's extension replaces it:

```rr skip
# src/extensions/northside/contexts/Clinic/appointment.rr
# The Northside clinic takes a deposit of 30 % for visits from 100.

extend Appointment
  rule prepayment(fee decimal) decimal
    if fee < 100
      return 0
    return round(fee * 0.3, 2)

exclude(test: "A surgeon's visit costs 120", reason: "Northside waits for a deposit first")
```

The engine's configuration says which tenant runs which model: the Northside tenant runs the base with the `northside` extension.

## Read it

- `extend Appointment`: adds to the base's appointment, or replaces one of its rules.
- `rule prepayment(...)`: Northside's version of the rule, with the same signature.
- `exclude(test: ..., reason: ...)`: a base test this extension breaks on purpose: in Northside a surgeon's visit first waits for the deposit, so the base's "booked at once" does not hold.

Besides rules, an extension may add fields, commands, events, errors and queries, react to the base's events with `on <event>`, and refuse them with its own errors. See [tenants and extensions](../../02-language/tenants-and-extensions.md).

## The limit and why

- **An extension only adds or replaces rules.** It cannot remove or change the base's fields, commands or events.
- **The base's tests run for every extension.** A test an extension breaks must be excluded, by name, with a reason that every reviewer sees.
- **A rule is the agreed place to differ.** The base decides where clients may differ by declaring rules; an extension cannot reach anywhere else.

Why: a chain with a copy of the model per clinic soon has ten models, and a fix made in one never reaches the others. With extensions there is one model, every fix reaches everybody, and every difference is written down, small and tested.

## Check it

**Ask the agent:** "run the tests of every model" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The tests run on every model: the base, then each extension with its own tests.

```text
ok  	src	tests: 30
ok  	src [northside]	tests: 33
```

Northside's own tests, in [`deposit.test.rr`](../../examples/clinic/src/extensions/northside/contexts/Clinic/deposit.test.rr), check the deposit: asked, paid, declined, not paid in time.

## When it goes wrong

An extension that replaces something that is not a rule:

```text
error E1003: "Book" is already declared in the base model: an extension can only add new members
```

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

Another clinic, `southside`, gives children under 12 a discount of half: which rule must the base have, and what does the extension look like? Answer: [appendix E, 7.3](../appendix/e-answers.md#73-one-clinic-of-the-chain-is-different).

Next: [shipping before it is finished: feature flags](4-feature-flags.md).
