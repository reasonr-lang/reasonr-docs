# 1.1. A patient's card

## The task

The clinic keeps a card for every patient: the name, the date of birth, a phone number and an insurance policy number. Not every patient has a phone or a policy.

## The tool

An **aggregate** is a thing the system keeps track of. Its **fields** are what it remembers, each with a type.

```rr
## A person who comes to the clinic
aggregate Patient
  id uuid
  name string
  birthDate date
  phone string?
  policy string?
```

## Read it

- `aggregate Patient`: the system keeps patients. Every patient is one **record**.
- `id uuid`: every record has an **identifier**, here a `uuid`, a long random number that never repeats. Two patients with the same name are still two records.
- `name string`: the name is text.
- `birthDate date`: a date, with no time of day.
- `phone string?`: text that **may be missing**: the question mark says so.

The types you will use most:

| Type | Holds | Example |
|---|---|---|
| `string` | text | `"Anna Smith"` |
| `int` | a whole number | `3` |
| `decimal` | an exact number with a fraction: money, weights | `49.90` |
| `bool` | yes or no | `true`, `false` |
| `date` | a calendar date | `date"1990-05-17"` |
| `time` | a time of day | `time"09:30"` |
| `timestamp` | a moment: date and time | `now` |
| `duration` | a length of time | `15m`, `2h`, `1d` |

## The limit and why

**There is no "null".** A field that may be missing is marked `?`, and every other field always has a value: an empty string, zero, false. Where a field may be missing, the compiler makes you say what happens when it is: you cannot use `phone` as if it were there.

Why: in ordinary programs the most common failure is using something that is not there, the famous "null reference". Here the type says which fields may be missing, so this failure cannot reach the users.

## Check it

**Ask the agent:** "check the model" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The check finds nothing: the card is a valid model. There is nothing to test yet, since nothing can change a card; that comes in [lesson 1.3](3-commands-and-events.md).

## When it goes wrong

Using a field that may be missing as if it were there:

```rr fails E0219
role receptionist

aggregate Patient
  id uuid
  phone string?

  command(receptionist) Call()
    if phone.length > 5
      called()

  event called()
```

```text
error E0219: 'phone' may be none: check is not none first or use ?.
```

The fix is to say what happens when the phone is missing, `if phone != none && phone.length > 5`, or to give a fallback, `(phone ?? "").length`. Lesson [1.4](4-the-snapshot.md) has more on `?`.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0219`.

## Try it

Add an e-mail address, which not every patient gives, and a flag that says whether the patient agreed to receive news. Answer: [appendix E, 1.1](../appendix/e-answers.md#11-a-patients-card).

Next: [numbers and money](2-numbers-and-money.md).
