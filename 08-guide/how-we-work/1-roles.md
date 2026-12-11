# 1. The roles

A ReasonR product is made by a few roles. One person may hold several; an agent helps each of them.

| Role | Answers for | Writes | Does not touch |
|---|---|---|---|
| **Customer** or **product owner** | What the business needs, and whether it got it | Requirements; acceptance notes | Code |
| **Product engineer** | A feature as a whole: its rules, its screens, its tests | The model, the screens from primitives, the acceptance tests, the tasks for others | How primitives look, how systems are connected, how servers run |
| **UI developer** | How the apps look and feel | The implementations of primitives, the design system, the app's theme | The model |
| **Integration developer** | The links to other systems: payments, messages, insurers, the old systems | Integration services, against the contract generated from the model | The model |
| **Platform engineer** | The engine, its stores and servers, the environments, the releases | The engine's configuration, its adapters and builds; the release | The model's rules |
| **Tester** | That what was asked works on the real apps | Manual acceptance runs and their notes; bugs as failing tests | — |
| **Reviewer** | That a change is right before it is merged | Review comments | — |
| **Agent** | The work it is given, at any of the roles above | Whatever that role writes, checked by the same tools | Decisions that belong to people |

## Who decides what

- **What** the system does: the customer and the product engineer, together. The tests are where they agree ([a feature](3-feature-lifecycle.md)).
- **How it looks**: the UI developers, within the screens the product engineer laid out.
- **How it is connected and run**: the integration developers and the platform engineers, within what the model asks of them.
- **Whether it is done**: the customer, against the tests.

## The product engineer in the middle

Most work starts and ends with the product engineer. They write the model and the screens, and when the model needs something it cannot do itself, they **set a task** for another team: a primitive for the UI developers ([4](4-new-ui-element.md)), an integration for the integration developers ([5](5-integration.md)), a change of the platform for the platform engineers ([6](6-platform-change.md)). A task is never a document alone: it is a declaration in the model that already compiles, with tests that show what is expected.

## Who is responsible for what: RACI

**R** does the work, **A** answers for the result (one per row), **C** is consulted before, **I** is told after.

| Work | Customer | Product engineer | UI developer | Integration developer | Platform engineer | Tester | Reviewer |
|---|---|---|---|---|---|---|---|
| The requirement and its priority | A | R | I | I | I | C | — |
| The acceptance tests (gate 1) | A | R | — | — | — | C | C |
| The model and the screens | I | A, R | C | C | C | — | C |
| A new primitive | — | C | A, R | — | — | I | — |
| An integration | — | C | — | A, R | C | I | — |
| The engine, the environments, the configuration | — | C | — | C | A, R | — | — |
| The review of a change | — | A | — | — | — | — | R |
| The manual acceptance (gate 2) | A | C | — | — | — | R | — |
| A bug, as a failing test | I | A, R | C | C | C | R | — |
| A release | C | C | I | I | A, R | C | — |

An **agent** can do the R of any row it is given, checked by the same tools; the A of a row is always a person.

Next: [the four parts of a project](2-four-parts.md).
