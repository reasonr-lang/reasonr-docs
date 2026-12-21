# 5.5. Testing through the screens

## The task

The clinic's tests pass in memory. Do they pass for a receptionist who clicks through the real app? And is every button and table of the apps used by some test?

## The tool

The same tests run through the apps in a browser with `--driver web`. You write nothing new.

```sh
reasonrd test --driver memory,web --coverage ui,transitions,model .
```

For each step, the runner finds the **places**, the spots on the apps' screens where that command or query is bound, that the step's user can reach, and does the step there: it opens the screen, fills the form, presses the button, reads the table or the card.

Take this test of the clinic:

```rr skip
test "The reception cancels a visit"
  given
    [d1].Hire(fullName: "Dr. Brown", field: therapist, workZone: london).as(admin)
    [p1].Register(fullName: "Anna Smith", phoneNumber: "+447700900001").as(p1)
    [a1].Book(withDoctor: d1, visitAt: visit).as(p1)
  when
    [a1].Cancel(reason: "the patient called").as(receptionist)
  then
    Appointment.Card(appointmentId: a1).as(receptionist).matches(status: cancelled)
```

- `given` prepares the situation directly, through the engine's API: it is not what the test checks.
- `when`: the runner signs in as a receptionist, opens the visit's screen in the Reception app, presses "Cancel", types the reason and submits.
- `then`: it opens the screen where `Appointment.Card` is shown and reads the status there.

## Read the report

```text
--- FAIL: The doctor sees the patient and the visit is counted and billed
    doctor.test.rr:16: then: run 2 (web): Clinic.Appointment.Card(appointmentId: a1) as d1 — the action is not available in the UI: no place Clinic.Appointment.Card for Clinic.Doctor
UI places not covered: 2
    Admin.Invoices:Invoice.MarkPaid
    Reception.Today:Appointment.Cancel
```

- **"the action is not available in the UI"**: the model lets a doctor read the card, but no app shows a doctor that card. Either a screen is missing, or the doctor should not see it.
- **"UI places not covered"**: buttons and tables that no test used. Each needs a test step, or it is a part of the app nobody checks.
- **"run 2 (web)"**: a command on two screens is tried on each, in separate runs: the test runs as many times as the busiest step has places.

## The limit and why

**A test does not name screens.** It says what a user does, not where they click; the runner finds where.

Why: the same test checks the logic, the API and every way into the feature through the apps. When a screen is redesigned, the tests stay as they are, and when a button disappears by mistake, they fail.

## Check it

**Ask the agent:** "run the tests through the apps, with the coverage of the screens" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test --driver memory,web --coverage ui,transitions,model .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

On the clinic, in [`examples/clinic`](../../examples/clinic):

```sh
reasonrd web install --with-deps      # the browser, once
reasonrd test --driver memory,web --coverage ui,transitions,model examples/clinic
```

## Try it

In the clinic's reception screen `Visit`, remove the `Edit(Appointment.Cancel)` button and run the web tests. Which test fails, and with what message? Answer: [appendix E, 5.5](../appendix/e-answers.md#55-testing-through-the-screens).

Next: [the same lines on many screens](6-patterns-and-templates.md).
