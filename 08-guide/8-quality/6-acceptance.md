# 8.6. Acceptance by a person

## The task

Before a release, the product owner wants to see the new feature work with their own eyes, on the real apps, against the tests they approved.

## The tool

The **manual driver** turns the tests into a checklist a person clicks through.

```sh
reasonrd test --driver manual --notes acceptance.md .
```

It serves a page with every test. The tester picks one; the engine prepares its `given` (or, with `--mode steps`, lets the tester click those too); the tester does the `when` step in the app as written, looks at the result, and marks the step passed or not, with a comment. `--notes` writes the run, with the comments, to a file for the release.

## Read it

The checklist shows each step by its command's `@title`, with who does it:

```text
admin: Hire Dr. Brown as a therapist
Anna Smith: Book a visit to Dr. Brown at 2027-03-02 10:00
receptionist: Cancel the visit: the patient called        ← do this in the Reception app
then: the visit is cancelled
```

So the titles of commands are worth writing well: they are what a person reads at acceptance and in every test report.

## The limit and why

**A person accepts against the same tests the machines run.** There is no separate acceptance script that drifts from the tests.

Why: the tests are the contract you approved at the start ([working with an agent](../0-start/5-working-with-an-agent.md)). Accepting against them closes the loop: what was asked is what was built, and what was seen working is what the machines will keep checking after the release.

## Check it

**Ask the agent:** "start a manual run of the acceptance tests"; it answers with the checklist's address and, once you finish, with the report (the [`manual_test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test --driver manual .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The run's notes go with the release; a step marked failed is a bug, which becomes a failing test before it is fixed ([a bug](../how-we-work/10-bugs.md)).

## Try it

Write the `@title` of the clinic's `Visit()` command, so that a doctor's step reads well in the checklist. Answer: [appendix E, 8.6](../appendix/e-answers.md#86-acceptance-by-a-person).

Next: [how we work](../how-we-work/1-roles.md).
