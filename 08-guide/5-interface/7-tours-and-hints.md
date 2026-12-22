# 5.7. Guiding a person through the app

## The task

A new receptionist opens the reception app for the first time. It should show them around: where the day's visits are, that a click opens a visit, and how to book one.

## The tool

A **tour** is a list of steps over the app's screens, each pointing at a node; a **hint** is a note on a line or a field the app's help mode shows.

```rr
role receptionist

value VisitRow
  appointmentId Appointment.Id
  patientName string

aggregate Appointment
  id uuid
  @hint("As the patient gave it on the phone")
  patientName string

  index byPatient(patientName)

  @mcp("The day's visits")
  query(receptionist) Day(pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .page(pageReq)
      .select(VisitRow(appointmentId: id, patientName: patientName))

  @mcp("Books a visit")
  @create
  command(receptionist) Book(patient string)
    booked(name: patient)

  event booked(name string)
    patientName = name

@title("Today")
screen Today
  @hint("The visits of the day, the earliest first")
  Table(Appointment.Day)
    Columns
      patientName

@title("Book a visit")
screen BookVisit
  Form(Appointment.Book, onDone: Today)
    patient

@title("Reception") @language(en)
app(receptionist) Reception
  Menu
    Today
    BookVisit

@title("Your first day at the reception")
tour FirstDay(receptionist) in Reception
  when first visit
  step Today "The visits of the day"
  step Today at Appointment.Day "Open a visit to see its patient"
  step BookVisit at Appointment.Book do "Book a visit for a caller"
    then "Booked: the patient gets a reminder the day before"
```

## Read it

- `tour FirstDay(receptionist) in Reception`: for receptionists, in the reception app; `when first visit` starts it once.
- `step Today at Appointment.Day "…"`: the step lights the node that reads the day's visits.
- `do` waits until the person books; then the `then` line shows.
- `@hint("…")` on a field or a line: the *?* menu's help mode marks it.

## The limit and why

**A step points at a node the model has, not at a spot on the page.** The compiler checks that every step's screen is the app's and that its anchor is one node of it; a screen changed under a tour breaks the check, not the tour in a person's hands.

Why: tours rot when they point at pixels. Anchored to the model, a tour follows the screens it shows, in every language and on every catalog.

## Check it

**Ask the agent:** "check the model, then play the tours" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`, `reasonrd test --driver web --tours .`.

The play signs in as a receptionist, starts the tour and checks each step's text and node, up to the booking a person does.

## When it goes wrong

A step at a node the screen does not have:

```rr fails E0720
role receptionist

value VisitRow
  appointmentId Appointment.Id
  patientName string

aggregate Appointment
  id uuid
  patientName string

  index byPatient(patientName)

  @mcp("The day's visits")
  query(receptionist) Day(pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .page(pageReq)
      .select(VisitRow(appointmentId: id, patientName: patientName))

  @mcp("Books a visit")
  @create
  command(receptionist) Book(patient string)
    booked(name: patient)

  event booked(name string)
    patientName = name

@title("Today")
screen Today
  Table(Appointment.Day)
    Columns
      patientName

@title("Reception") @language(en)
app(receptionist) Reception
  Menu
    Today

tour FirstDay(receptionist) in Reception
  step Today at Appointment.Book "Book a visit"
```

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0720`.

## Try it

Add a tour `WhatIsNew` of the reception that starts when the flag `reminders` turns on and points at the visits' table. Answer: [appendix E, 5.7](../appendix/e-answers.md#57-guiding-a-person-through-the-app).

Next: [part 6, the outside world](../6-outside/1-notifications.md).
