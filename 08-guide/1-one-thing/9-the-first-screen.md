# 1.9. The first screen

## The task

The reception needs a screen: a form to register a patient and the list of patients.

## The tool

An **app** is what a group of users opens: the reception's app, the patients' app. Marked `@auto`, an app builds its screens by itself from the model: every query a receptionist may call becomes a list or a card, every command a form or a button.

```rr
role receptionist

value PatientRow
  patientId Patient.Id
  name string

aggregate Patient
  id uuid
  name string

  index byName(name)

  command(receptionist) Register(fullName string)
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  query(receptionist) List(pageReq PageRequest) page<PatientRow>
    return [Patient]
      .sort(name)
      .page(pageReq)
      .select(PatientRow(patientId: id, name: name))

@auto
@title("Reception")
app(receptionist) Reception
```

When you want to decide what is on a screen, you write the screen yourself, from ready blocks called **primitives**:

```rr continue
# file: screens.rr
@title("Patients")
screen Patients
  Form([new Patient.Id].Register, label: "New patient")
  Table(Patient.List)
    Columns
      name
```

And the app lists its screens in a menu, instead of `@auto`:

```rr skip
@title("Reception")
app(receptionist) Reception
  Menu
    Patients
```

## Read it

- `app(receptionist) Reception`: the app "Reception", for receptionists.
- `screen Patients`: a screen.
- `Form([new Patient.Id].Register, label: "New patient")`: a form for the command `Register` on a new patient; its fields come from the command's parameters, here `fullName`.
- `Table(Patient.List)`: a table of the query's rows; it pages by itself.
- `Columns` / `name`: the table shows the name. Without `Columns`, it shows every field of the row.

Run `reasonrd dev .`, open `http://localhost:8080/ui/`, sign in as a receptionist, and register a patient.

## The limit and why

**A screen says what is on it, never how it looks**: no colors, no sizes, no fonts. How a table or a form looks is decided by the UI developers, once, for every screen.

Why: your screens stay short and readable, a whole product can change its look without anybody touching a screen, and the computer can check a screen like the rest of the model: every block is bound to a real command or query, and a user sees only what they may do.

## Check it

**Ask the agent:** "run the tests through the app in a browser" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test --driver web .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The tests of the model are the tests of the screens too: this run goes through the app in a browser: the runner opens the screen, fills the form, presses the button and reads the table. [Lesson 5.5](../5-interface/5-testing-screens.md) explains how.

## When it goes wrong

A screen bound to a query that does not exist:

```rr fails E0703
role receptionist

screen Patients
  Table(Patient.All)
```

The compiler checks every binding of a screen: here, `Patient.All` names nothing it knows.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0703`.

## Try it

Add a second screen, `Doctors`, with a table of doctors (a `Doctor` aggregate with a name and a query `List`), and put both screens in the menu. Answer: [appendix E, 1.9](../appendix/e-answers.md#19-the-first-screen).

Next: [part 2, many things](../2-many-things/1-references.md).
