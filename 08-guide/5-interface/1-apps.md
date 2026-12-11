# 5.1. An app per audience

## The task

The clinic has three audiences: the patients (on their phones), the reception (at a desk) and the administrator. Each gets its own app, with only what it needs.

## The tool

An **app** says who signs in to it, its language, its platforms and its menu.

```rr
role receptionist
role admin

value VisitRow
  appointmentId Appointment.Id
  startsAt timestamp

actor Patient
  id uuid

aggregate Appointment
  id uuid
  patient Patient.Id?
  startsAt timestamp

  index byPatient(patient, desc(startsAt))
  index byTime(startsAt)

  query(Patient) Mine(pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .where(patient == me)
      .sort(desc(startsAt))
      .page(pageReq)
      .select(VisitRow(appointmentId: id, startsAt: startsAt))

  query(receptionist, admin) All(pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .sort(startsAt)
      .page(pageReq)
      .select(VisitRow(appointmentId: id, startsAt: startsAt))

@title("My visits")
screen MyVisits
  List(Appointment.Mine)

@title("Visits")
screen Visits
  Table(Appointment.All)

@title("My clinic") @language(en) @platforms(web, mobile)
app(Patient) MyClinic
  Menu
    MyVisits

@title("Reception") @language(en)
app(receptionist) Reception
  Menu
    Visits

@auto
@title("Administration")
app(admin) Admin
```

## Read it

- `app(Patient) MyClinic`: patients sign in to "My clinic"; inside it, `me` is the patient.
- `app(receptionist) Reception`: people with the role `receptionist`.
- `@platforms(web, mobile)`: the patients' app runs in a browser and on phones.
- `Menu`: the screens in the app's menu, in this order.
- `@auto` with no menu: the administrator's app is built from the model, from what an administrator may call, here the query `All` ([lesson 1.9](../1-one-thing/9-the-first-screen.md)).

## The limit and why

**An app reaches only the commands and queries on its screens.** The patients' app cannot call `All`, even if someone writes the request by hand, and the reception's cannot call `Mine`.

Why: each app is a door, and a door that opens only onto its own rooms is safer than one onto the whole building. The model's full API is still there for tests and other systems ([lesson 6.5](../6-outside/5-api-for-partners.md)).

## Check it

**Ask the agent:** "start the model so I can look"; it answers with the address of each app (the [`dev_start`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd dev .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

At `http://localhost:8080/ui/` each app is listed; signing in, you choose who you are.

## When it goes wrong

An app whose menu names a screen that needs a parameter it cannot get:

```rr fails E0710
role receptionist

value VisitCard
  startsAt timestamp

aggregate Appointment
  id uuid
  startsAt timestamp

  query(receptionist) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(startsAt: [appointmentId]?.startsAt ?? now)

screen Visit(appointmentId Appointment.Id)
  Card(Appointment.Card)

app(receptionist) Reception
  Menu
    Visit
```

```text
error E0710: screen Visit needs parameters appointmentId that cannot be taken from anywhere; pass them: Visit(appointmentId: …)
```

A screen of one visit is opened from a list of visits ([lesson 5.2](2-screens.md)), not from the menu.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0710`.

## Try it

Add a doctors' app, `DoctorDesk`, for an actor `Doctor`, with a screen of the doctor's own visits. Answer: [appendix E, 5.1](../appendix/e-answers.md#51-an-app-per-audience).

Next: [a screen](2-screens.md).
