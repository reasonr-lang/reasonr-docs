# 1.4. What a command sees

## The task

A visit can be moved to another time, at most three times. The card keeps the new time and the previous one.

## The tool

Inside a command the fields are a **snapshot**: they keep the values they had when the command started, even after the command raised events. The events apply when the command ends, all together. To see what the record will look like after them, the command reads `after`.

```rr
role receptionist

value VisitCard
  startsAt timestamp
  previous timestamp?
  moves int

aggregate Appointment
  id uuid
  startsAt timestamp
  previous timestamp?
  moves int

  command(receptionist) Move(newTime timestamp)
    moved(from: startsAt, to: newTime)
    if after.moves > 3
      tooManyMoves()

  event moved(from timestamp, to timestamp)
    previous = from
    startsAt = to
    moves = moves + 1

  error tooManyMoves

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    let a = [appointmentId]
    return VisitCard(startsAt: a?.startsAt ?? now, previous: a?.previous, moves: a?.moves ?? 0)
```

## Read it

1. `moved(from: startsAt, to: newTime)`: the event is raised with the current time as `from`.
2. After that line, `startsAt` in the command is **still the old time**, and `moves` the old count.
3. `after.moves`: the count as it will be once `moved` applies.
4. `if after.moves > 3`: the fourth move raises the error `tooManyMoves`.
5. An error at the end of a command **cancels everything it did**: the event `moved` is not applied, the card keeps its time.

## The limit and why

**Nothing changes until the command ends, and then everything changes at once, or nothing does.** A command cannot see its own half-done work in the fields.

Why:

- **Conditions read as written.** Every `if` in a command looks at the record as it was when the request came. You read the command top to bottom and never ask "has this field changed already, three lines up?".
- **No half-done changes.** A command may raise several events and touch several records ([lesson 2.3](../2-many-things/3-two-records-at-once.md)). Either all of it happens or none of it, even when the problem is found on the last line.
- **`after` is for checking the result.** A rule about the outcome, "no more than three moves", reads naturally against `after`.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: move.test.rr
let first = timestamp"2027-03-01T10:00:00Z"
let second = timestamp"2027-03-01T11:00:00Z"

test "A move keeps the previous time"
  let a1 = new Appointment.Id
  given
    [a1].Move(newTime: first).as(receptionist)
  when
    [a1].Move(newTime: second).as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(startsAt: second, previous: first, moves: 2)

test "The fourth move is refused, and the visit keeps its time"
  let a1 = new Appointment.Id
  given
    [a1].Move(newTime: first).as(receptionist)
    [a1].Move(newTime: second).as(receptionist)
    [a1].Move(newTime: first).as(receptionist)
  when
    [a1].Move(newTime: second).as(receptionist)
  then
    error(tooManyMoves())
    Appointment.Card(appointmentId: a1).as(receptionist).matches(startsAt: first, moves: 3)
```

## When it goes wrong

This mistake gives no message, since it is valid code with another meaning:

```rr skip
    moved(from: startsAt, to: newTime)
    if moves >= 3        # the count before the move
      tooManyMoves()
```

`moves` is the snapshot, the count before this move, so `moves >= 3` says the same as `after.moves > 3`. Both are right; mixing them up is how off-by-one mistakes happen. The tests above catch it: write the boundary case, the third and the fourth move, as a test.

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

Refuse a move to the time the visit already has, with an error `sameTime`, so that this test passes:

```rr from=docs:08-guide/appendix/e-answers.md
test "A move to the same time is refused"
  let a1 = new Appointment.Id
  given
    [a1].Move(newTime: first).as(receptionist)
  when
    [a1].Move(newTime: first).as(receptionist)
  then
    error(sameTime())
```

Answer: [appendix E, 1.4](../appendix/e-answers.md#14-what-a-command-sees).

Next: [refusing a request](5-errors.md).
