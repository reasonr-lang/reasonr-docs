# B. From the analyst's artifacts

What you already write as an analyst has a place in a model. The table says where it goes, and the lesson that shows how.

| You write | In ReasonR | Lesson |
|---|---|---|
| A **user story**: "As a patient I want to cancel my visit, so that…" | A public command, with the actor in its access: `command(patient) Cancel(...)`; and its test | [1.3](../1-one-thing/3-commands-and-events.md), [4.1](../4-people/1-roles-and-actors.md) |
| **Acceptance criteria**: "Given…, when…, then…" | A test, almost word for word | [1.8](../1-one-thing/8-the-first-test.md) |
| A **business rule**: "a patient holds at most three open visits" | A check in the command of the record that owns the data, with an `error` | [1.5](../1-one-thing/5-errors.md), [2.5](../2-many-things/5-where-a-rule-lives.md) |
| A **calculation**: "the price by specialty" | A `rule` | [2.9](../2-many-things/9-rules.md) |
| A **status model** | A `machine` on an enum field, with `timeout` for "after 15 minutes" | [3.2](../3-time/2-state-machines.md) |
| A **BPMN process** | Commands for the tasks, events for what happened, timers for the timer events, external requests and answer commands for the message flows | [3.3](../3-time/3-waiting-for-others.md) |
| An **ER diagram** | Aggregates for the entities that change on their own; identifiers for the relations; values for the attributes that go together | [1.1](../1-one-thing/1-a-patient-card.md), [2.1](../2-many-things/1-references.md), [2.8](../2-many-things/8-values-and-enums.md) |
| A **report** | A query, or a projection when it spans several records | [2.6](../2-many-things/6-search-and-lists.md), [7.2](../7-growing/2-projections.md) |
| A **role matrix** | Roles and actors in the access parentheses; scopes for "only their own" | [4.1](../4-people/1-roles-and-actors.md), [4.2](../4-people/2-scopes.md) |
| A **data protection requirement** | `@sensitive`, `forget` | [4.4](../4-people/4-sensitive-data.md) |
| An **integration specification** | `external` and its fake | [6.2](../6-outside/2-external-systems.md), [6.3](../6-outside/3-fakes.md) |
| A **screen mock-up** | A `screen` of primitives; a missing block is a declared `primitive` | [5.2](../5-interface/2-screens.md), [5.4](../5-interface/4-ordering-a-primitive.md) |
| A **notification list** | Notifications with `to:`; text messages and e-mails as external requests | [6.1](../6-outside/1-notifications.md) |
| A **glossary of the domain** | The names of a bounded context; another department's words are another context | [7.1](../7-growing/1-bounded-contexts.md) |
| A **list of customer-specific requirements** | Rules in the base, extensions for the customers | [7.3](../7-growing/3-extensions.md) |
| **Non-functional requirements**: speed | Load tests | [8.4](../8-quality/4-load.md) |
| A **test plan** | The tests, their coverage, and the manual acceptance | [8.1](../8-quality/1-test-levels.md), [8.6](../8-quality/6-acceptance.md) |

## Event storming

A board of an event storming session maps one to one: orange stickies are events, blue are commands, yellow are actors, the large ones aggregates, pink are external systems, purple are rules ("policies"). `reasonr graph` draws the same board from a model, so the board and the code can be compared at any time.
