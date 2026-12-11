# 2.9. Computing the price: rules

## The task

The price of a visit depends on the specialty: a therapist 50, a dentist 80, a surgeon 120. One clinic of the chain will have its own prices later.

## The tool

A **rule** is a computation with a name: it takes values and returns a result, and changes nothing.

```rr
role receptionist

enum Specialty
  therapist
  dentist
  surgeon

value PriceCard
  price decimal

aggregate Appointment
  id uuid
  price decimal

  command(receptionist) Book(field Specialty)
    booked(fee: price(of: field))

  event booked(fee decimal)
    price = fee

  ## The price of a visit by the specialty
  rule price(of Specialty) decimal
    match of
      surgeon
        return 120
      dentist
        return 80
      else
        return 50

  query(receptionist) Card(appointmentId Appointment.Id) PriceCard
    return PriceCard(price: [appointmentId]?.price ?? 0)
```

## Read it

- `rule price(of Specialty) decimal`: a rule named `price`, given a specialty, returns a `decimal`.
- `match of`: chooses by the value of `of`: `surgeon`, `dentist`, and `else` for every other.
- `booked(fee: price(of: field))`: the command calls the rule and puts the result in the event.

## The limit and why

**A rule is pure**: it reads only what it is given and the record's fields, and it cannot raise events, call commands or read the clock.

Why:

- **The same question always gets the same answer.** A rule's result depends only on what it is given, so a price computed today, in a test, or again a year later is the same. There is nothing hidden that could change it: no clock, no database, no other user.
- **It can be read and tested alone.** The price table is in one place, and a test of a booking checks it. Nothing has to be set up first, and a rule cannot break anything elsewhere, because it changes nothing.
- **It can be replaced for one client.** A clinic of the chain with its own prices gets an **extension** that overrides the rule ([lesson 7.3](../7-growing/3-extensions.md)): the rule is an agreed place where clients differ.
- **It cannot be called in an event**: an event must give the same result every time it is applied, and a rule an extension may replace would not.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: price.test.rr
test "A surgeon's visit costs 120"
  let a1 = new Appointment.Id
  when
    [a1].Book(field: surgeon).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(price: 120)
```

## When it goes wrong

A rule that tries to change something:

```rr fails E0303
role receptionist

aggregate Appointment
  id uuid
  price decimal

  command(receptionist) Book()
    booked(fee: price())

  event booked(fee decimal)
    price = fee

  rule price() decimal
    booked(fee: 1)
    return 50
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0303`.

## Try it

Children under 12 pay half: give the rule the patient's age in years, `price(of Specialty, age int)`. Answer: [appendix E, 2.9](../appendix/e-answers.md#29-computing-the-price-rules).

Next: [part 3, time and processes](../3-time/1-timers.md).
