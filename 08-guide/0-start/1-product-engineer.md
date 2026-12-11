# 0.1. Who a product engineer is

A **product engineer** is the author of a whole feature: its rules, its screens and its tests. Not a specification for somebody else to build, but the working thing.

You may have been an analyst or a product manager. You know the domain, you write user stories and acceptance criteria, you draw status models and data diagrams. A product engineer does the same work, and what comes out runs: the rules you write are the system's rules, your acceptance criteria are tests that pass or fail, and your screens are the screens people use.

## Your responsibility

| You answer for | Others answer for |
|---|---|
| The **model**: what the system keeps, what it allows, what happens when | How data is stored, how servers talk, how a page is drawn |
| The **screens**: which blocks show what, and what a user can do there | How a block looks: colors, sizes, fonts |
| The **tests**: what must be true when the feature works | How the tests are run on servers and browsers |
| The **tasks for other teams**: a missing screen block, an integration, a platform change | Doing them |

The right column belongs to developers, who do the tasks your model sets them: the **UI developers** build screen blocks, the **integration developers** connect other systems, the **platform engineers** run the engine and its servers. [How we work](../how-we-work/1-roles.md) describes each role, who is responsible for what (a RACI matrix) and how the work passes between them.

## You and the agent

Most of the code you will not write yourself: an AI agent will. Your work is to say what you want, to read what the agent wrote, and to accept it or ask for changes. So this guide teaches **reading first**: every lesson shows code and explains it line by line before it asks you to write anything. [Working with an agent](5-working-with-an-agent.md) shows the routine.

## How the guide goes

Each lesson takes one task of a clinic: patients, doctors, appointments, reminders, payments. The clinic grows from lesson to lesson, and its finished model is in [`examples/clinic`](../../examples/clinic), where it builds and its tests pass.

A lesson has the same parts:

1. **The task**, in business words.
2. **The tool**: the part of the language that does it, in the smallest working code.
3. **Read it**: the code line by line.
4. **The limit and why**: what the tool does not allow, and the reason.
5. **Check it**: the test that proves it works.
6. **When it goes wrong**: the message you will meet, and what it means.
7. **Try it**: a small exercise; the answers are in [appendix E](../appendix/e-answers.md).

Next: [what ReasonR is](2-what-reasonr-is.md).
