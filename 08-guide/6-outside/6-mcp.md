# 6.6. AI agents of the users

## The task

A patient asks their own AI assistant: "book me a dentist for next week, any morning". The assistant should be able to do it, and only what the patient could do.

## The tool

Almost nothing to write. The engine serves the model to agents through **MCP**, the Model Context Protocol: every public command and query the signed-in person may call becomes a **tool** the agent can use. What you write is how the agent should use each one: **`@mcp("…")`**.

```rr
actor Patient
  id uuid

aggregate Appointment
  id uuid

  ## A patient books a visit
  @mcp("Books a visit for the signed-in patient. Morning visits are 9:00 to 12:00; ask which morning suits them.")
  command(Patient) Book(@mcp("The visit's time, in the clinic's zone") visitAt timestamp)
    booked(at: visitAt)

  ## Removes the cancelled visits of past years
  @mcp(hidden)
  command(Patient) Tidy()
    booked(at: now)

  event booked(at timestamp)
```

## Read it

- **`@mcp("…")`** is what the agent reads to decide when to use the tool and what to ask the person first. Write it for a reader who knows nothing of the clinic, as you would brief a new colleague.
- **`@mcp("…")` in front of a parameter** says what to pass: here, that the time is the clinic's.
- **`##`** stays the documentation for people: the hover in the editor, the API's description, the tool's title.
- **`@mcp(hidden)`** keeps a public method from agents: it is no tool, and a call by its name is refused. Use it for what a person must do by hand.
- The agent signs in as the patient, so `command(Patient)` admits it, and `me` is the patient. It can do nothing the patient could not.
- A refused request reaches the agent as the model's error, with its `@title` text, and the agent can tell the person what went wrong.

## The limit and why

**An agent is a user like any other**: the same access, the same scopes, the same errors. There is no separate "API for robots". And a public method without `@mcp` is a warning (W1011): an agent that sees only a name guesses.

Why: the rules of the model are enforced in one place for everybody. Adding agents as users needs no new code and opens no new door. The description is an annotation, not the `##` comment, because an agent needs other words than a colleague reading the code, and a parameter needs its own.

## Check it

**Ask the agent:** "run the tests as an agent would" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test --driver mcp .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

Each step of each test is a tool call by the step's user.

## Try it

In the clinic, `Doctor.Hire` takes `workZone`, a time zone: describe the parameter so that an agent passes a zone such as `Europe/London`, not a city. And `Invoice.MarkPaid` is for the desk, after the money is counted: keep it from agents. Answer: [appendix E, 6.6](../appendix/e-answers.md#66-ai-agents-of-the-users).

Next: [part 7, growing the system](../7-growing/1-bounded-contexts.md).
