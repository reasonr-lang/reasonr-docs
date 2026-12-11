# 2.7. One phone, one patient

## The task

A phone number identifies a patient when they call: two patients may not have the same number.

## The tool

An index marked `@unique` says that no two records share its value. The engine keeps the promise; the model names the error a duplicate gets.

```rr
role receptionist

aggregate Patient
  id uuid
  name string
  phone string

  @unique(phoneTaken)
  index byPhone(phone)

  command(receptionist) Register(fullName string, phoneNumber string)
    registered(fullName: fullName, phoneNumber: phoneNumber)

  event registered(fullName string, phoneNumber string)
    name = fullName
    phone = phoneNumber

  @title("Another patient has this phone")
  error phoneTaken
```

## Read it

- `index byPhone(phone)`: patients are found by phone.
- `@unique(phoneTaken)`: and no two have the same one. A request that would make a duplicate is refused with `phoneTaken`.
- The command does not check anything: the index does.

## The limit and why

**Uniqueness is declared, not checked by hand.** You cannot write "search for a patient with this phone, and if there is none, register": a command does not search ([lesson 2.2](2-another-record.md)).

Why: "check, then write" fails exactly when it matters. Two receptionists register the same caller at the same second: both check, both find nobody, both write. The database, told by the index, refuses the second write, so the promise holds however many requests come at once.

The index may join several fields: `@unique(alreadyInRoom) index byRoomTime(room, startsAt)`.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: phone.test.rr
test "One phone belongs to one patient"
  given
    [new Patient.Id].Register(fullName: "Anna Smith", phoneNumber: "+447700900001").as(receptionist)
  when
    [new Patient.Id].Register(fullName: "Ann Smith", phoneNumber: "+447700900001").as(receptionist)
  then
    error(phoneTaken())
```

## When it goes wrong

A unique index naming an error the model does not have:

```rr fails E0511
aggregate Patient
  id uuid
  phone string

  @unique(duplicatePhone)
  index byPhone(phone)
```

```text
error E0511: error "duplicatePhone" is not declared in "Patient"
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0511`.

## Try it

A room can hold one visit at a time: make the pair (room, start time) unique among appointments, with the error `roomBusy`. Answer: [appendix E, 2.7](../appendix/e-answers.md#27-one-phone-one-patient).

Next: [values and lists of choices](8-values-and-enums.md).
