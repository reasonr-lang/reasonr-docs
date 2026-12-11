# 6.4. Asking another system before acting

## The task

When a visit is booked, the clinic asks the insurer whether the patient's policy covers it. If it does, the visit costs nothing.

## The tool

An external system may also have **queries**: questions the engine asks at once and waits for. They are asked in `prepare` ([lesson 2.4](../2-many-things/4-prepare.md)) or in the model's own queries.

```rr
role receptionist
role insurer

value Coverage
  covered bool

value VisitCard
  price decimal

## The insurer answers at once whether a policy covers a visit
external(insurer) Insurer
  @cache(1h)
  query covers(policy string) Coverage

aggregate Appointment
  id uuid
  price decimal

  command(receptionist) Book(policy string)
    prepare
      let c Coverage = Insurer.covers(policy: policy)
    let fee decimal = 50
    if c.covered
      fee = 0
    booked(fee: fee)

  event booked(fee decimal)
    price = fee

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(price: [appointmentId]?.price ?? 0)

# file: insurer.fake.rr
fake Insurer
  policies set<string>

  command Setup(covered set<string>)
    configured(covered: covered)

  event configured(covered set<string>)
    policies = covered

  query covers(policy string) Coverage
    return Coverage(covered: policy in policies)
```

## Read it

- `query covers(policy string) Coverage`: the insurer answers with a value.
- `@cache(1h)`: the same question within an hour is answered from memory, without asking again.
- `let c Coverage = Insurer.covers(policy: policy)` in `prepare`: asked before the booking runs.
- The fake answers the query from its own field, set by the test.

## The limit and why

- **Never in a command's body**: only in `prepare` and queries. A command does not wait ([lesson 3.3](../3-time/3-waiting-for-others.md)).
- **The engine waits 2 seconds.** No answer, or a wrong one, is the error `unavailable(insurer)`, and the booking is refused with it.

Why: some decisions need an answer now, "is it covered?", and a fast question with a short deadline is simpler than a request and an answer command. Keeping it out of the command keeps the command fast, and the answer is a snapshot like everything `prepare` reads.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: insured.test.rr
test "An insured visit costs nothing"
  let a1 = new Appointment.Id
  given
    Insurer.Setup(covered: ["POL-1"])
  when
    [a1].Book(policy: "POL-1").as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(price: 0)
```

## When it goes wrong

An external query in a command's body:

```rr fails E1230
role insurer

value Coverage
  covered bool

external(insurer) Insurer
  query covers(policy string) Coverage

aggregate Appointment
  id uuid

  command book(policy string)
    let c = Insurer.covers(policy: policy)
    booked()

  event booked()
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1230`.

## Try it

The insurer covers only part: it answers with `share decimal`, the part of the price it pays, and the patient pays the rest. Answer: [appendix E, 6.4](../appendix/e-answers.md#64-asking-another-system-before-acting).

Next: [an API for partners](5-api-for-partners.md).
