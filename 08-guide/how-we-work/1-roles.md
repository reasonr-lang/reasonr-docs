# 1. The roles

A ReasonR product is made by a few roles. One person may hold several; an agent helps each of them.

| Role | Answers for | Writes | Does not touch |
|---|---|---|---|
| **Customer** or **product owner** | What the business needs, and whether it got it | Requirements; acceptance notes | Code |
| **Product engineer** | A feature as a whole: its rules, its screens, its tests | The model, the screens from primitives, the acceptance tests, the orders to others | How primitives look, how systems are connected, how servers run |
| **UI developer** | How the apps look and feel | The implementations of primitives, the design system, the app's theme | The model |
| **Integration developer** | The links to other systems: payments, messages, insurers, the old systems | Integration services, against the contract generated from the model | The model |
| **Platform engineer** | The engine, its stores and servers, the environments, the releases | The engine's configuration, its adapters and builds; the release | The model's rules |
| **Tester** | That what was asked works on the real apps | Manual acceptance runs and their notes; bugs as failing tests | — |
| **Reviewer** | That a change is right before it is merged | Review comments | — |
| **Agent** | The work it is given, at any of the roles above | Whatever that role writes, checked by the same tools | Decisions that belong to people |

## Who decides what

- **What** the system does: the customer and the product engineer, together. The tests are where they agree ([a feature](3-feature-lifecycle.md)).
- **How it looks**: the UI developers, within the screens the product engineer laid out.
- **How it is connected and run**: the integration developers and the platform engineers, within what the model orders.
- **Whether it is done**: the customer, against the tests.

## The product engineer in the middle

Most work starts and ends with the product engineer. They write the model and the screens, and when the model needs something it cannot do itself, they **order** it: a primitive from the UI developers ([4](4-new-ui-element.md)), an integration from the integration developers ([5](5-integration.md)), a change of the platform from the platform engineers ([6](6-platform-change.md)). An order is never a document alone: it is a declaration in the model that already compiles, with tests that show what is expected.

Next: [the four parts of a project](2-four-parts.md).
