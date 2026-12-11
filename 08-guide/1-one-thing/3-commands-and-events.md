# 1.3. Changing data: commands and events

## The task

A patient's phone number changes. The reception writes the new number on the card, and the clinic wants to know later when it changed.

## The tool

A change takes two parts:

- a **command**: the request "change the phone", which may check things and refuse;
- an **event**: the fact "the phone changed", which writes the new value into the fields.

```rr
role receptionist

value PatientCard
  phone string

aggregate Patient
  id uuid
  phone string

  command(receptionist) ChangePhone(newPhone string)
    phoneChanged(number: newPhone)

  event phoneChanged(number string)
    phone = number

  query(receptionist) Card(patientId Patient.Id) PatientCard
    return PatientCard(phone: [patientId]?.phone ?? "")
```

## Read it

- `command(receptionist) ChangePhone(newPhone string)`: a receptionist may ask to change the phone and gives the new number. The parentheses after `command` say who may ask ([lesson 4.1](../4-people/1-roles-and-actors.md)).
- `phoneChanged(number: newPhone)`: the command says that the fact "phone changed" happens, with the number. This line **raises** the event.
- `event phoneChanged(number string)`: what the fact carries: the number.
- `phone = number`: what the fact does to the card: the field `phone` takes the number.
- The `query` lets the reception see the card; [lesson 1.7](7-queries.md) explains it.

## The limit and why

**A field changes only in an event, and an event only assigns fields.** A command cannot write `phone = newPhone`; an event cannot hold an `if`, call anything, or read the clock.

Why split one change in two? Think of a bank: a payment order is a request that may be refused (not enough money, a wrong account), and the entry in the ledger is a fact that just records what happened. The command is the order, the event is the entry.

- **Every change has a name.** You never wonder who changed a field and how: every change is one of the events the model declares, and you can find them all by name.
- **History comes for free.** The engine keeps the events with their time, so a record's history, the audit and "who changed the phone, and when" need no extra work ([lesson 3.5](../3-time/5-history.md)).
- **A record can be rebuilt.** Because an event decides nothing, applying the same events again gives the same record. The engine relies on this to recover and to replay.
- **Any report can be made later.** An event keeps all the data of a change: what happened, to which record, with which values, and the engine adds who and when. The engine keeps every event and can send them to an analytics system, so a question nobody thought of when the system was built ("how many visits were moved more than twice last year?") can still be answered from them.
- **Others can react to facts.** Billing issues an invoice when the fact "visited" happens ([lesson 7.1](../7-growing/1-bounded-contexts.md)); a fact never changes its mind.

**A command answers only "done" or "refused, because…"**: it returns no data. This is the principle **tell, don't ask**. The caller tells a record what to do and leaves the decision to it; it does not ask for the record's data, decide by itself and write the result back. The reception does not read the card, check the new phone and set the field: it sends `ChangePhone`, and the card applies its own rules (the checks of [lesson 1.5](5-errors.md) go into the command, not into the screen). So the rules of a record live in one place, its commands, and no screen, report or other system repeats them or gets them wrong. Asking is the job of a query: a command changes and answers nothing, a query answers and changes nothing. Hence:

- **The result is read by a query**, the same for everybody: the screen of the one who booked, the reception's screen, a report. Nobody depends on what one call happened to return.
- **The caller already knows what it creates**: it makes the identifier before the call ([lesson 1.6](6-creating.md)).
- **A repeated request gets the same answer.** A request resent after a lost connection is recognized, and "done" is easy to give twice. And some effects of a command, a message to another system, happen only after it is saved, so at the moment of the answer there is nothing final to return.

What a user must be told at once is a **notification** ([lesson 6.1](../6-outside/1-notifications.md)).

One more rule: **fields, parameters and local names must all differ**. The command's parameter is `newPhone` and the event's is `number`, not `phone`, so that `phone = number` reads without doubt: left is the field, right is the value.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: phone.test.rr
test "The reception changes a patient's phone"
  let p1 = new Patient.Id
  given
    [p1].ChangePhone(newPhone: "+447700900001").as(receptionist)
  when
    [p1].ChangePhone(newPhone: "+447700900002").as(receptionist)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(phone: "+447700900002")
```

## When it goes wrong

Changing a field in the command:

```rr fails E0301
role receptionist

aggregate Patient
  id uuid
  phone string

  command(receptionist) ChangePhone(newPhone string)
    phone = newPhone
```

```text
error E0301: field "phone" can only be assigned in an event: call an event that assigns it
```

Deciding in the event:

```rr fails E0302
role receptionist

aggregate Patient
  id uuid
  phone string

  command(receptionist) ChangePhone(newPhone string)
    phoneChanged(number: newPhone)

  event phoneChanged(number string)
    if number != ""
      phone = number
```

```text
error E0302: an event may only assign fields: events must be replayable
```

The check belongs in the command; the event only records.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0301`.

## Try it

Add the insurance policy: a field `policy`, a command `SetPolicy(number string)` and its event, so that this test passes:

```rr from=docs:08-guide/appendix/e-answers.md
test "The reception sets a policy"
  let p1 = new Patient.Id
  when
    [p1].SetPolicy(number: "POL-1").as(receptionist)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(policy: "POL-1")
```

Answer: [appendix E, 1.3](../appendix/e-answers.md#13-changing-data-commands-and-events).

Next: [what a command sees](4-the-snapshot.md).
