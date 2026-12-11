# 1.7. Showing data: queries

## The task

The reception opens a patient's card: the name and the phone. A card that does not exist says so.

## The tool

A **query** answers a question. It reads records and returns a **value**: a small set of named fields, declared with `value`.

```rr
role receptionist

value PatientCard
  name string
  phone string?

aggregate Patient
  id uuid
  name string
  phone string?
  notes string

  command(receptionist) Register(fullName string, phoneNumber string?)
    registered(fullName: fullName, phoneNumber: phoneNumber)

  event registered(fullName string, phoneNumber string?)
    name = fullName
    phone = phoneNumber

  error notFound

  query(receptionist) Card(patientId Patient.Id) PatientCard
    let p = [patientId]
    if p == none
      notFound()
      return
    return PatientCard(name: p.name, phone: p.phone)
```

## Read it

- `value PatientCard`: the shape of the answer, the fields a card shows.
- `query(receptionist) Card(patientId Patient.Id) PatientCard`: a receptionist may ask for the card of a patient and gets a `PatientCard`.
- `let p = [patientId]`: the patient's record, or `none` if there is no such patient.
- `if p == none` / `notFound()` / `return`: no patient, no card: the answer is an error.
- After that check, `p` is surely there, so `p.name` is allowed.
- `return PatientCard(name: p.name, phone: p.phone)`: builds the answer from the record.

## The limit and why

- **A query returns a value, never the record itself.** The patient has a field `notes`, and the card does not show it: what is outside the value stays inside the model.
- **A query changes nothing.** It cannot raise events, call commands or send anything.
- **Every way through a query ends** with `return value`, or with an error and a bare `return`.

Why: the screens, other systems and agents depend on the queries, not on the fields. A field can be renamed, split or dropped, and as long as the query still fills its value, nobody outside notices. The value is a contract; the record is the model's own business.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: card.test.rr
test "The reception sees a patient's card"
  let p1 = new Patient.Id
  given
    [p1].Register(fullName: "Anna Smith", phoneNumber: "+447700900001").as(receptionist)
  when
    Patient.Card(patientId: p1).as(receptionist)
  then
    matches(name: "Anna Smith", phone: "+447700900001")

test "A card of nobody is an error"
  let p1 = new Patient.Id
  when
    Patient.Card(patientId: p1).as(receptionist)
  then
    error(notFound())
```

`matches` compares only the fields it names: the test says what matters to it and nothing more.

## When it goes wrong

Using the record without checking that it exists:

```rr fails E0219
role receptionist

value PatientCard
  name string

aggregate Patient
  id uuid
  name string

  query(receptionist) Card(patientId Patient.Id) PatientCard
    let p = [patientId]
    return PatientCard(name: p.name)
```

```text
error E0219: 'p' may be none: check is not none first or use ?.
```

Either check first, as above, or say what a missing patient gives: `p?.name ?? ""` reads "the name if the patient exists, otherwise empty".

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0219`.

## Try it

Add a query `Contact` that returns only the phone, as a value `ContactCard`, and returns an empty phone, not an error, for a patient who does not exist. Make this test pass:

```rr from=docs:08-guide/appendix/e-answers.md
test "The contact of nobody is empty"
  let p1 = new Patient.Id
  when
    Patient.Contact(patientId: p1).as(receptionist)
  then
    matches(phone: none)
```

Answer: [appendix E, 1.7](../appendix/e-answers.md#17-showing-data-queries).

Next: [the first test](8-the-first-test.md).
