# 1.8. Proving it works: tests

## The task

The acceptance criteria of registration:

1. A receptionist registers a patient, and the card shows the patient's name.
2. A patient is registered once.
3. A registration without a name is refused.

Each one should be checked by the computer, every time anything changes.

## The tool

A **test** is an acceptance criterion written so that the engine can check it. It has three parts: **given** the situation, **when** someone does something, **then** this is the result.

```rr
role receptionist

value PatientCard
  name string

aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    if [id]
      alreadyRegistered()
    if fullName.trim() == ""
      nameRequired()
    if hasErrors
      return
    registered(fullName: fullName.trim())

  event registered(fullName string)
    name = fullName

  error alreadyRegistered
  error nameRequired

  query(receptionist) Card(patientId Patient.Id) PatientCard
    return PatientCard(name: [patientId]?.name ?? "")
```

```rr continue test
# file: patient.test.rr
test "A receptionist registers a patient"
  let p1 = new Patient.Id
  when
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(name: "Anna Smith")

test "A patient is registered once"
  let p1 = new Patient.Id
  given
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  when
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  then
    error(alreadyRegistered())

test "A registration needs a name"
  let p1 = new Patient.Id
  when
    [p1].Register(fullName: "  ").as(receptionist)
  then
    error(nameRequired())
```

## Read it

- `test "..."`: the criterion in words: it is what the report prints.
- `let p1 = new Patient.Id`: a new patient identifier for this test.
- `given`: what has already happened. Each line is a request, like the ones users make.
- `when`: the one action the test is about.
- `.as(receptionist)`: who makes the request: a role, or an actor ([lesson 4.1](../4-people/1-roles-and-actors.md)).
- `then`: what must be true afterwards:
  - `Patient.Card(...).as(receptionist).matches(name: "Anna Smith")`: the query's answer has these values;
  - `error(alreadyRegistered())`: the action was refused with exactly this error.

Tests live in files that end with `.test.rr`, next to the model.

## The limit and why

- **A test uses only what a user can use:** public commands and queries. It cannot set a field or call a private command. Why: so the same test checks the model in memory, the engine through its API, and the screens in a browser ([lesson 5.5](../5-interface/5-testing-screens.md)); and so a test does not break when the inside of the model changes while its behavior does not.
- **Errors are compared exactly.** The `when` step must give exactly the errors listed, no more and no fewer: an unexpected error is almost always a mistake, since it cancels everything.
- **An error in `given` fails the test**, with the step named: the situation the test describes did not happen.
- **Messages and requests to other systems are "contains"**: the listed ones must be among those sent; others may be sent too ([lesson 6.1](../6-outside/1-notifications.md)).

## Check it

**Ask the agent:** "run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)). The terminal prints:

```text
ok  	.	tests: 3
```

When a test fails, the report names the test, the line and the difference:

```text
--- FAIL: A receptionist registers a patient
    patient.test.rr:6: then: Patient.Card(patientId: p1) as receptionist matches (name: "Anna Smith"): field name = "Anna", expected "Anna Smith"
```

## When it goes wrong

A test that calls what users cannot:

```rr skip
  when
    [p1].registerQuietly(fullName: "Anna Smith")
```

```text
error E0802: when allows a public command, a public query or time offset
```

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

Write the test for the criterion "a name is stored without the spaces around it": a registration with `"  Anna Smith  "` shows `"Anna Smith"` on the card. Answer: [appendix E, 1.8](../appendix/e-answers.md#18-proving-it-works-tests).

Next: [the first screen](9-the-first-screen.md).
