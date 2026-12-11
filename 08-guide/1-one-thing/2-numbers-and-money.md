# 1.2. Numbers and money

## The task

A visit costs 49.90. The reception may give a discount in whole percents. The price after the discount is kept, to the cent.

## The tool

Money is `decimal`; a count is `int`. The arithmetic is the usual `+ - * /`, and `round(x, 2)` rounds to cents.

```rr
role receptionist

value PriceCard
  price decimal

aggregate Appointment
  id uuid
  price decimal

  command(receptionist) SetPrice(amount decimal, discountPercent int)
    let discount = amount * decimal(discountPercent) / 100
    priced(total: round(amount - discount, 2))

  event priced(total decimal)
    price = total

  query(receptionist) Price(appointmentId Appointment.Id) PriceCard
    return PriceCard(price: [appointmentId]?.price ?? 0)
```

## Read it

- `price decimal`: the price is an exact number with a fraction.
- `SetPrice(amount decimal, discountPercent int)`: the reception gives an amount and a discount in whole percents.
- `let discount = ...`: `let` names a value inside the command, to use it below.
- `decimal(discountPercent)`: the whole number becomes a `decimal` before it meets one.
- `round(amount - discount, 2)`: two digits after the point.

The command, the event and the query are the next lessons' subject: here, look at the numbers.

## The limit and why

- **No mixing without saying so.** `amount * discountPercent` is an error: a `decimal` and an `int` do not mix until you convert one, `decimal(discountPercent)`. A conversion nobody sees is where money gets lost, so every one is written down.
- **Money is never `float`.** `float` is a fast approximate number, and it cannot hold 0.1 exactly: 0.1 + 0.2 is 0.30000000000000004. A field that looks like money declared as `float` gets a warning. `decimal` is exact: 18 digits after the point, up to 38 digits in all.
- **Rounding is defined.** `*` and `/` on `decimal` round the 18th digit half to even, as banks do; `round(x, 2)` rounds half away from zero, as people do: `round(2.345, 2)` is 2.35.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: price.test.rr
test "A 10 % discount on 49.90 leaves 44.91"
  let a1 = new Appointment.Id
  when
    [a1].SetPrice(amount: 49.90, discountPercent: 10).as(receptionist)
  then
    Appointment.Price(appointmentId: a1).as(receptionist).matches(price: 44.91)
```

## When it goes wrong

```rr fails E0202
role receptionist

aggregate Appointment
  id uuid
  price decimal

  command(receptionist) SetPrice(amount int)
    priced(total: amount)

  event priced(total decimal)
    price = total
```

```text
error E0202: expected decimal, got int
```

The event wants a `decimal`, and the command passes an `int`. Either the parameter becomes `amount decimal`, or the value is converted: `priced(total: decimal(amount))`.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0202`.

## Try it

The clinic adds a tax of 20 % to the discounted price. Keep both prices, `price` and `priceWithTax`, so that this test passes:

```rr from=docs:08-guide/appendix/e-answers.md
test "The price with a 20 % tax"
  let a1 = new Appointment.Id
  when
    [a1].SetPrice(amount: 49.90, discountPercent: 10).as(receptionist)
  then
    Appointment.Price(appointmentId: a1).as(receptionist).matches(price: 44.91, priceWithTax: 53.89)
```

Answer: [appendix E, 1.2](../appendix/e-answers.md#12-numbers-and-money).

Next: [commands and events](3-commands-and-events.md).
