# 2.8. Values and lists of choices

## The task

A doctor has one specialty out of a fixed list: therapist, dentist, surgeon. A patient's address has a street, a city and a postcode, and is never half-filled.

## The tool

- An **enum** is a fixed list of choices.
- A **value** is a group of fields that go together, with checks that hold whenever it exists.

```rr
role admin
role receptionist

## What a doctor treats
enum Specialty
  therapist
  dentist
  surgeon

## A postal address
value Address
  street string
  city string
  postcode string

  check(street != "" && city != "")
  check(postcode.matches("[A-Z0-9 ]{{5,8}}"))

  ## The address on one line
  line() string
    return "{street}, {city} {postcode}"

aggregate Doctor
  id uuid
  specialty Specialty

  command(admin) Hire(field Specialty)
    hired(field: field)

  event hired(field Specialty)
    specialty = field

aggregate Patient
  id uuid
  address Address?

  command(receptionist) Move(newAddress Address)
    moved(to: newAddress)

  event moved(to Address)
    address = to
```

## Read it

- `enum Specialty`: the three choices. A field `specialty Specialty` holds one of them, and its default is the first, `therapist`.
- `value Address`: an address is a street, a city and a postcode together.
- `check(...)`: what must be true of every address. An address that breaks a check cannot be made: a request that brings one is refused with `invalidArgument`, naming the field.
- `line() string`: a value may have **methods** that compute from its fields; `"{street}, ..."` puts the fields into text.
- `Move(newAddress Address)`: the command takes a whole address; it is already checked when the command starts.

## The limit and why

- **A value is checked when it is made, so it is always valid.** No code anywhere needs to ask "is this address complete?".
- **A value has no identity.** Two addresses with the same fields are the same address. It belongs to the record that holds it and changes only as a whole: a new address replaces the old one.
- **An enum is closed.** A specialty the list does not have is an error at once, not a typo found months later. Adding a choice is a change of the model.

Why: these are the analyst's "domain types". A phone, an amount with its currency, a period from–to, an address: giving them a name and their rules once means the rules hold everywhere they are used.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: address.test.rr
test "A patient moves"
  let p1 = new Patient.Id
  when
    [p1].Move(newAddress: Address(street: "1 High Street", city: "Leeds", postcode: "LS1 1AA")).as(receptionist)
```

A test cannot even make an address without a city: the check fails the moment the value is made, and the test stops with "value object check violated". From a form or the API, the same address is refused with `invalidArgument`, one of the errors every model has, naming the parameter, `newAddress`.

## When it goes wrong

A choice the enum does not have:

```rr fails E0201
role admin

enum Specialty
  therapist
  dentist

aggregate Doctor
  id uuid
  specialty Specialty

  command(admin) MakeSurgeon()
    changed(field: surgeon)

  event changed(field Specialty)
    specialty = field
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0201`.

## Try it

Add a value `Period` with `from date` and `to date` and the check that `from` is not after `to`, and a doctor's `leave Period?` set by `PlanLeave(period Period)`. Answer: [appendix E, 2.8](../appendix/e-answers.md#28-values-and-lists-of-choices).

Next: [computing the price: rules](9-rules.md).
