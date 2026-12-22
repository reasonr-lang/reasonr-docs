# 5.6. The same lines on many screens

## The task

The reception's lists — the doctors, the rooms, the services — are each a table that opens its card, with the same search above it. The lines repeat screen after screen.

## The tool

A **pattern** names layout lines once, with parameters, and a screen uses it as one line. A **page template** makes a whole screen of a usual shape; the screen fills its **slots**.

```rr
role receptionist

value DoctorRow
  doctorId Doctor.Id
  name string

aggregate Doctor
  id uuid
  name string

  index byName(name)

  @mcp("The doctors by name")
  query(receptionist) Find(text string, pageReq PageRequest) page<DoctorRow>
    return [Doctor]
      .where(name == text)
      .page(pageReq)
      .select(DoctorRow(doctorId: id, name: name))

  @mcp("A doctor")
  query(receptionist) Card(doctorId Doctor.Id) DoctorRow
    return DoctorRow(doctorId: doctorId, name: [doctorId]?.name ?? "")

## A list to search that opens its card
pattern SearchList(find query, open screen)
  Table(find, onOpen: open)
    Filters
      text
    Columns
      name

@title("Doctors")
screen Doctors
  SearchList(Doctor.Find, open: DoctorPage)

@title("All doctors")
screen AllDoctors = ListPage(Doctor.Find, card: DoctorPage)
  slot Filters
    text
  slot Columns
    name

@title("Doctor")
screen DoctorPage(doctorId Doctor.Id)
  Card(Doctor.Card)
    name

@title("Reception") @language(en)
app(receptionist) Reception
  Menu
    Doctors
    AllDoctors
```

## Read it

- `pattern SearchList(find query, open screen)`: two parameters, a query and a screen; inside, `Table(find, onOpen: open)` uses them.
- `SearchList(Doctor.Find, open: DoctorPage)`: one line of the screen; the first argument goes without its name.
- `screen AllDoctors = ListPage(…)`: the standard list template; the screen's lines are the slots it fills, the slots left out (`Toolbar`, `RowActions`) are not drawn.

## The limit and why

**A pattern is expanded where it is used: the app knows only primitives.** There is no pattern at run time, so a screen made with one looks, behaves and is tested exactly as if its lines were written there.

Why: the runtimes and the catalogs stay as they are — a pattern costs nothing on the web or on a phone — and the tests do not change when a screen is rewritten with a pattern: compare `reasonr build --dump-ui` before and after.

## Check it

**Ask the agent:** "check the model, then start it so I can look" (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`dev_start`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonrd dev .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

Both screens show a table of doctors; in the editor the hover on `SearchList` shows its lines.

## When it goes wrong

A pattern used without one of its parameters:

```rr fails E0717
role receptionist

value DoctorRow
  doctorId Doctor.Id
  name string

aggregate Doctor
  id uuid
  name string

  index byName(name)

  @mcp("The doctors by name")
  query(receptionist) Find(text string, pageReq PageRequest) page<DoctorRow>
    return [Doctor]
      .where(name == text)
      .page(pageReq)
      .select(DoctorRow(doctorId: id, name: name))

pattern SearchList(find query, open screen)
  Table(find, onOpen: open)
    Columns
      name

@title("Doctors")
screen Doctors
  SearchList(Doctor.Find)

@title("Reception") @language(en)
app(receptionist) Reception
  Menu
    Doctors
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0717`.

## Try it

Make the doctor's card a `CardPage(Doctor.Card)` that fills its `Fields` slot with `name`. Answer: [appendix E, 5.6](../appendix/e-answers.md#56-the-same-lines-on-many-screens).

Next: [guiding a person through the app](7-tours-and-hints.md).
