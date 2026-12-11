# 3.5. Who changed what: history

## The task

The reception opens a visit and sees everything that happened to it: booked, moved, cancelled, with the time and the reason.

## The tool

The events of a record are its history ([lesson 1.3](../1-one-thing/3-commands-and-events.md)). A query returns them, newest first, with `history(...)`. An event's `@title` is how it reads to people.

```rr
role receptionist

value HistoryRow
  text string
  at timestamp

aggregate Appointment
  id uuid
  startsAt timestamp

  command(receptionist) Book(visitAt timestamp)
    booked(at: visitAt)

  command(receptionist) Cancel(reason string)
    cancelled(reason: reason)

  @title("Booked")
  event booked(at timestamp)
    startsAt = at

  @title("Cancelled: {reason}")
  event cancelled(reason string)

  query(receptionist) History(appointmentId Appointment.Id, pageReq PageRequest) page<HistoryRow>
    return history(appointmentId, pageReq)
```

## Read it

- `@title("Cancelled: {reason}")`: the event reads "Cancelled: changed plans"; `{reason}` is the event's parameter.
- `history(appointmentId, pageReq)`: the events of that visit, newest first, a page at a time.
- `value HistoryRow`: each event becomes a row with any of `name` (the event's name), `text` (its title), `at` (when) and `args` (its values as text).
- The event `cancelled` changes no field: it only records the fact, which is enough to be in the history.

## The limit and why

**The history is the events, so it cannot disagree with the data.** There is no separate audit table that someone forgot to fill.

Why: in ordinary systems the audit log is written beside the data, and one day it is not. Here the data is made from the events, and the history is the same events read back. Sensitive values in it read as empty once the person is forgotten ([lesson 4.4](../4-people/4-sensitive-data.md)).

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: history.test.rr
test "A visit's history tells what happened"
  let a1 = new Appointment.Id
  given
    [a1].Book(visitAt: now + 2d).as(receptionist)
  when
    [a1].Cancel(reason: "changed plans").as(receptionist)
  then
    Appointment.History(appointmentId: a1).as(receptionist).contains(text: "Cancelled: changed plans")
    Appointment.History(appointmentId: a1).as(receptionist).contains(text: "Booked")
```

## When it goes wrong

A title that names something the event does not carry:

```rr fails E0714
aggregate Appointment
  id uuid

  @title("Cancelled by {who}")
  event cancelled(reason string)
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0714`.

## Try it

Record moves too: a command `Move(newTime timestamp)` whose event reads "Moved". Answer: [appendix E, 3.5](../appendix/e-answers.md#35-who-changed-what-history).

Next: [the doctor fell ill: many records at once](6-fanout.md).
