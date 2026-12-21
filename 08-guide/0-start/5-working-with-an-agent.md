# 0.5. Working with an agent

An AI agent writes most of a model; you decide what it should do and whether it does. The routine below keeps you in charge without reading every line as it is typed.

## 1. Give it the skills

The agent learns ReasonR from the skills in [reasonr-skills](https://github.com/reasonr-lang/reasonr-skills) and from the compiler's own help (`reasonr docs`, `reasonr diag explain`). Copy the skills into your project once (for Claude Code: `.claude/skills/`), and connect the tools ([lesson 0.3](3-install-and-loop.md#connect-the-agent)), so the agent checks, tests and runs the model itself. See [agents](../../04-tools/agents.md).

## 2. State the requirement

Say what should happen in business words, with the people, the rule and the outcome:

> A patient may cancel their own visit while it is booked; the reception may cancel any visit. A cancelled visit frees its slot for others. The reason for the cancellation is kept and shown in the visit's history.

Name what you do not know yet instead of guessing: "What happens to a paid deposit when the patient cancels? Ask me."

## 3. Ask for the tests first

Before any model code, ask the agent for the **acceptance tests** of the requirement, and read them. A test reads like an acceptance criterion:

```rr skip
test "A cancelled visit frees its slot"
  given
    [a1].Book(withDoctor: d1, visitAt: visit).as(p1)
    [a1].Cancel(reason: "changed plans").as(p1)
  when
    [a2].BookFor(forPatient: p2, withDoctor: d1, visitAt: visit).as(receptionist)
  then
    Appointment.Card(appointmentId: a2).as(receptionist).matches(status: booked)
```

Check that the tests say what you meant, including the refusals: who may not cancel, what cannot be cancelled. **The tests are the contract**: once you approve them, the agent's job is to make them pass. [Lesson 1.8](../1-one-thing/8-the-first-test.md) teaches you to read them.

## 4. Let it change the model

The agent writes the model and goes around [the loop](3-install-and-loop.md) until the check is clean and every test passes. You do not need to watch.

## 5. Review

Read what changed, in this order:

1. **The tests** you approved still pass, and none was changed to make them pass.
2. **The new commands, events and errors**: does each name say what it does? `reasonr explain` helps.
3. **The limits**: who may call each new command (the parentheses after `command`).
4. **The screens**: ask the agent to start the model (`dev_start`, or `reasonrd dev .`), open the app's address and do the task by hand.

## 6. Accept

Ask for the tests through the screens (`test` with the web driver, or `reasonrd test --driver web`), or click them through yourself with a manual run (`manual_test`, [lesson 8.6](../8-quality/6-acceptance.md)). The feature is done when the tests pass and you have seen it work.

When something is wrong, say what you expected and what you saw, as you would to a developer: the agent turns it into a failing test first, then fixes it.

Next: [part 1, one thing and its life](../1-one-thing/1-a-patient-card.md).
