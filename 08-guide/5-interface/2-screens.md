# 5.2. A screen

## The task

The reception sees the day's visits in a table; clicking a row opens the visit, where it can be cancelled with a reason.

## The tool

A **screen** is a tree of primitives. Each is **bound** to a query, a command or a field, and the arguments come by themselves from what the screen already knows.

```rr
role receptionist

enum VisitStatus
  booked
  cancelled

value VisitRow
  appointmentId Appointment.Id
  startsAt timestamp
  patientName string
  status VisitStatus

value VisitCard
  patientName string
  startsAt timestamp
  status VisitStatus

aggregate Appointment
  id uuid
  patientName string
  startsAt timestamp
  day date
  status VisitStatus

  index byDay(day, startsAt)

  @when(booked)
  command(receptionist) Cancel(reason string)
    cancelled(reason: reason)

  event cancelled(reason string)
    status = cancelled

  query(receptionist) Day(onDay date?, pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(day == (onDay ?? today))
      .sort(startsAt)
      .page(pageReq)
      .select(VisitRow(appointmentId: id, startsAt: startsAt, patientName: patientName, status: status))

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    let a = [appointmentId]
    return VisitCard(
      patientName: a?.patientName ?? "",
      startsAt: a?.startsAt ?? now,
      status: a?.status ?? booked,
    )

@title("Today")
screen Today
  Table(Appointment.Day, onOpen: Visit)
    Columns
      startsAt
      patientName
      status(StateBadge)

@title("Visit")
screen Visit(appointmentId Appointment.Id)
  Card(Appointment.Card)
    Actions
      Edit(Appointment.Cancel)
```

## Read it

- `Table(Appointment.Day, onOpen: Visit)`: a table of the day's visits; opening a row goes to the screen `Visit`.
- `onDay` is not given, so the table shows a filter for it; `pageReq` is the table's own paging.
- `status(StateBadge)`: the status shown as a colored badge instead of plain text.
- `screen Visit(appointmentId Appointment.Id)`: the screen needs a visit. It gets it **by name** from the row that was opened: the row has a field `appointmentId`.
- `Card(Appointment.Card)`: the card's query needs `appointmentId`, and the screen has it: it is passed by itself.
- `Edit(Appointment.Cancel)`: a button that opens a form for the command. The command's target, the visit, is the only visit on the screen; the reason is a field of the form.
- `@when(booked)` on the command hides the button on a cancelled visit.

This is **binding by name**: an argument comes from the nearest thing on the screen with the same name and type, a row, the card's data, the screen's parameters, the signed-in user; whatever is left becomes an input. `reasonr explain Visit` shows where each argument comes from.

## The limit and why

**A screen has no styles, no loops and no arbitrary expressions**: only primitives, bindings, labels, display conditions (`visible: ...`) and transitions (`onOpen: ...`, `onDone: back`).

Why: what a screen does stays readable and checkable, and how it looks belongs to the UI developers, in one place for every screen. Whatever a screen cannot say is a new primitive ([lesson 5.4](4-ordering-a-primitive.md)), not a new construct of the language.

The catalog of ready primitives (tables, lists, cards, forms, buttons, inputs, maps, timelines) is in [the catalog](../../02-language/catalog.md).

## Check it

**Ask the agent:** "start the model so I can look" (the [`dev_start`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd dev .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

Sign in as a receptionist, open a visit, cancel it. And through the tests: [lesson 5.5](5-testing-screens.md).

## When it goes wrong

A card whose query needs a value the screen does not have, and that a card cannot ask for:

```rr fails E0708
role receptionist

value VisitCard
  startsAt timestamp

aggregate Appointment
  id uuid
  startsAt timestamp

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(startsAt: [appointmentId]?.startsAt ?? now)

screen Visit
  Card(Appointment.Card)

app(receptionist) Reception
  Menu
    Visit
```

```text
error E0708: Card has no inputs: "appointmentId" cannot be taken from anywhere — pass the value in the binding
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0708`.

## Try it

Add a button "Mark as seen" to the visit screen, for a command `Visit()` allowed only on booked visits. Answer: [appendix E, 5.2](../appendix/e-answers.md#52-a-screen).

Next: [words on the screen](3-texts.md).
