# 6.6. AI agents of the users

## The task

A patient asks their own AI assistant: "book me a dentist for next week, any morning". The assistant should be able to do it, and only what the patient could do.

## The tool

Nothing to write. The engine serves the model to agents through **MCP**, the Model Context Protocol: every public command and query the signed-in person may call becomes a **tool** the agent can use, described by the `##` comments of the model.

```rr
actor Patient
  id uuid

aggregate Appointment
  id uuid

  ## Books a visit for the signed-in patient. Morning visits are 9:00 to 12:00.
  command(Patient) Book(visitAt timestamp)
    booked(at: visitAt)

  event booked(at timestamp)
```

## Read it

- The `##` line is what the agent reads to decide when to use the tool. Write it for a reader who knows nothing of the clinic.
- The agent signs in as the patient, so `command(Patient)` admits it, and `me` is the patient. It can do nothing the patient could not.
- A refused request reaches the agent as the model's error, with its `@title` text, and the agent can tell the person what went wrong.

## The limit and why

**An agent is a user like any other**: the same access, the same scopes, the same errors. There is no separate "API for robots".

Why: the rules of the model are enforced in one place for everybody. Adding agents as users needs no new code and opens no new door.

## Check it

```sh
reasonrd test --driver mcp .
```

runs the tests as an agent would: each step is a tool call by the step's user.

## Try it

Read the `##` comments of the clinic's [appointment](../../examples/clinic/src/contexts/Clinic/model/appointment.rr). Which commands would an agent find hard to use, and what would you add to their comments? Answer: [appendix E, 6.6](../appendix/e-answers.md#66-ai-agents-of-the-users).

Next: [part 7, growing the system](../7-growing/1-bounded-contexts.md).
