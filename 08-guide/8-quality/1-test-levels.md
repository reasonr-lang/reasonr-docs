# 8.1. Tests at every level, and what they miss

## The task

Before a release, the team wants to know: do the tests check every command, every status move and every button of the apps?

## The tool

The same tests run on several **drivers**, and **coverage** lists what no test reached.

| Driver | Runs the test | Checks |
|---|---|---|
| `memory` | in memory, in milliseconds | the logic |
| `api` | through the engine's HTTP API | the logic, the API, access, the data's format |
| `web` | through the apps, in a browser | all of it, plus the screens |
| `mcp` | as an AI agent's tool calls | what agents get |
| `manual` | by a person, clicking | the acceptance ([lesson 8.6](6-acceptance.md)) |

```sh
reasonrd test --driver memory,web --coverage ui,transitions,model .
```

| Coverage | Lists |
|---|---|
| `model` | commands no test calls, events no test raises, errors no test expects |
| `transitions` | moves of a state machine no test makes |
| `ui` | places of the apps no test uses |

On the clinic:

```text
transitions not covered: 2
    Clinic.Appointment.status: awaitingPayment → booked
    Clinic.Appointment.status: awaitingPayment → cancelled
model members not covered: 3
    command Clinic.Appointment.Declined: no test calls it
    event Clinic.Appointment.declined: no test raises it
    event Clinic.Appointment.paid: no test raises it
ok  	src	tests: 30
ok  	src [northside]	tests: 33
```

## Read it

- The base clinic takes no deposit, so its tests cannot reach "awaiting payment": only Northside's can, and in Northside's run they do. The list is the honest answer: the base has code it never uses itself.
- Each line is either a missing test or code nobody needs. Both are worth knowing before a release.

## The limit and why

**An error nobody can cause must be marked, not left untested.** Sometimes a check guards something the model already keeps elsewhere: "a card that pays rides is active", because removing a card also drops it from rides. No sequence of requests reaches that error. Mark it `@invariant` and say which invariant in its `##`: coverage does not ask for a test, and lists it if a test ever does reach it, because then it was not an invariant.

Why: coverage is useful only if its list can be brought to zero. Marking the unreachable explicitly keeps the list meaningful, and documents a rule a reviewer should know.

**A test is chosen by line**, `reasonrd test booking.test.rr:42`, and only the tests a change can affect run with `--affected`: the engine knows exactly what each test executes ([affected tests](../../04-tools/testing.md)).

## Check it

**Ask the agent:** "run the tests on memory and the API, with the coverage of transitions and the model" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test --driver memory,api --coverage transitions,model .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

On the clinic: `make examples` in the documentation's repository, or the command above in [`examples/clinic`](../../examples/clinic).

## Try it

The clinic's `Patient.alreadyRegistered` was once uncovered. Write the test that covers it. Answer: [appendix E, 8.1](../appendix/e-answers.md#81-tests-at-every-level-and-what-they-miss).

Next: [two people at once](2-races.md).
