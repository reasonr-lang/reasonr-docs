# 0.4. How to read a model

You will read far more models than you write. A few rules make any model readable.

## A model in pieces

```rr
role receptionist

## A person who comes to the clinic
aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    if fullName == ""
      nameRequired()
      return
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  error nameRequired
```

Read it from the top:

| Line | Reads as |
|---|---|
| `role receptionist` | There is a role "receptionist": a kind of user |
| `## A person who comes to the clinic` | A comment for people: it explains the next declaration |
| `aggregate Patient` | The system keeps patients |
| `id uuid` | Each patient has an identifier, a long unique number |
| `name string` | ...and a name, which is text |
| `command(receptionist) Register(fullName string)` | A receptionist may ask to register a patient, giving a full name |
| `if fullName == ""` | If the full name is empty... |
| `nameRequired()` | ...the answer is the error "name required"... |
| `return` | ...and nothing more happens |
| `registered(fullName: fullName)` | Otherwise, the fact "registered" happens, with the full name |
| `event registered(fullName string)` | When "registered" happens... |
| `name = fullName` | ...the patient's name becomes the full name |
| `error nameRequired` | "Name required" is one of the possible refusals |

## The rules of the text

- **Indentation is structure.** Two spaces deeper means "inside". The lines under `aggregate Patient` belong to the patient; the lines under `if` happen only when the condition holds. There are no braces and no `end`.
- **The case of the first letter is visibility.** `Register` starts with a capital: users and other systems may call it. A name that starts with a small letter is private: only the model itself uses it. Everything is private until you open it, because everything public is a promise: users, apps, partners' programs and AI agents can call it, so who may call it must be thought out, and changing it may break somebody's work. A private method promises nothing to anyone, and you change it freely. Open a name only when people truly need it ([lesson 4.1](../4-people/1-roles-and-actors.md) shows who may call what).
- **A name and then its type**, with no colon: `name string`, `fullName string`.
- **Arguments are always named**: `registered(fullName: fullName)`. The name before the colon is the parameter, the value after it is what is passed. Here both are called `fullName`, which looks odd at first and is common.
- **`##` explains, `#` notes.** A `##` line documents the declaration under it, and the tools show it: in hints, in the API description, in `reasonr explain`. A `#` line is a note for whoever reads the code.

## Let the tools read with you

- `reasonr explain Patient.Register` tells in plain words who may call the command, what it checks and what it changes.
- `reasonr graph` draws the commands, events and their links: an event-storming board made from the code.
- In VS Code with the ReasonR extension, hovering over a name shows its type and its `##` description.

## Try it

Read [the clinic's patient](../../examples/clinic/src/contexts/Clinic/model/patient.rr) and say, without looking anything up, what `ChangePhone` checks and who may call it.

Next: [working with an agent](5-working-with-an-agent.md).
