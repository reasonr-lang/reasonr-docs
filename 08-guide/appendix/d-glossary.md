# D. Glossary

| Term | Meaning | Lesson |
|---|---|---|
| **ACL** (anti-corruption layer) | The file where one bounded context translates another's facts into its own words | [7.1](../7-growing/1-bounded-contexts.md) |
| **Actor** | A record that is also a user: a patient, a doctor | [4.1](../4-people/1-roles-and-actors.md) |
| **after** | In a command, the record as it will be once the command's events apply | [1.4](../1-one-thing/4-the-snapshot.md) |
| **Aggregate** | A kind of thing the system keeps track of; one record is the unit of consistency | [1.1](../1-one-thing/1-a-patient-card.md), [2.5](../2-many-things/5-where-a-rule-lives.md) |
| **App** | What a group of users opens: its menu and screens | [5.1](../5-interface/1-apps.md) |
| **Bounded context** | A part of the system with its own model and words | [7.1](../7-growing/1-bounded-contexts.md) |
| **Command** | A request to change something; it may refuse | [1.3](../1-one-thing/3-commands-and-events.md) |
| **Coverage** | The list of what no test reached | [8.1](../8-quality/1-test-levels.md) |
| **Demo** | Steps that fill a tenant with plausible data | [8.3](../8-quality/3-demo-data.md) |
| **Driver** | How a test is run: in memory, through the API, through the apps, by a person | [8.1](../8-quality/1-test-levels.md) |
| **Engine** | The program that runs a model: storage, API, screens, messages | [0.2](../0-start/2-what-reasonr-is.md) |
| **Enum** | A fixed list of choices | [2.8](../2-many-things/8-values-and-enums.md) |
| **Error** | A named refusal; any error cancels the whole request | [1.5](../1-one-thing/5-errors.md) |
| **Event** | A fact that happened; the only way a field changes | [1.3](../1-one-thing/3-commands-and-events.md) |
| **Extension** | A customer's additions and replaced rules on top of the base model | [7.3](../7-growing/3-extensions.md) |
| **External system** | Another system the model sends requests to, or asks | [6.2](../6-outside/2-external-systems.md) |
| **Fake** | A stand-in for an external system in tests | [6.3](../6-outside/3-fakes.md) |
| **Fan-out** | A command run on every row of a query, each separately | [3.6](../3-time/6-fanout.md) |
| **Feature flag** | A switch that turns new behavior on by customer, role or person | [7.4](../7-growing/4-feature-flags.md) |
| **Identifier** | What tells one record from another: `Patient.Id` | [2.1](../2-many-things/1-references.md) |
| **Index** | How the database finds records quickly; `@unique` forbids duplicates | [2.6](../2-many-things/6-search-and-lists.md), [2.7](../2-many-things/7-uniqueness.md) |
| **Machine** (state machine) | A status field with its allowed moves | [3.2](../3-time/2-state-machines.md) |
| **Migration** | A change of stored data the engine cannot make by itself | [7.5](../7-growing/5-changing-production.md) |
| **Model** | A program in ReasonR: the business logic of a system | [0.2](../0-start/2-what-reasonr-is.md) |
| **Module** | A ready piece of a model from another repository | [7.6](../7-growing/6-reuse.md) |
| **Notification** | A message to people now; not stored | [6.1](../6-outside/1-notifications.md) |
| **Sensitive data** | A person's data, encrypted with their own key and forgettable | [4.4](../4-people/4-sensitive-data.md) |
| **Place** | A spot on a screen bound to a command or query; UI tests go through places | [5.5](../5-interface/5-testing-screens.md) |
| **prepare** | The part of a command that reads, before it acts | [2.4](../2-many-things/4-prepare.md) |
| **Primitive** | A ready block of a screen: a table, a form, a map | [5.2](../5-interface/2-screens.md), [5.4](../5-interface/4-ordering-a-primitive.md) |
| **Product engineer** | The author of a whole feature: model, screens, tests | [0.1](../0-start/1-product-engineer.md) |
| **Projection** | A table made for reading, written by commands | [7.2](../7-growing/2-projections.md) |
| **Query** | A question; it returns a value and changes nothing | [1.7](../1-one-thing/7-queries.md) |
| **Record** | One aggregate: one patient, one visit | [1.1](../1-one-thing/1-a-patient-card.md) |
| **Role** | A kind of user, given at sign-in | [4.1](../4-people/1-roles-and-actors.md) |
| **Rule** | A named computation; an extension may replace it | [2.9](../2-many-things/9-rules.md) |
| **Scope** | A restriction of which records an actor sees and changes | [4.2](../4-people/2-scopes.md) |
| **Screen** | A layout of primitives bound to queries and commands | [5.2](../5-interface/2-screens.md) |
| **Tenant** | A customer of the service, with its data kept apart | [7.3](../7-growing/3-extensions.md) |
| **Test** | A requirement the engine can check: given, when, then | [1.8](../1-one-thing/8-the-first-test.md) |
| **Timer** | A command of a record, run at a given time | [3.1](../3-time/1-timers.md) |
| **Trait** | A named part of a record, taken in by several | [7.6](../7-growing/6-reuse.md) |
| **Unit of work** | Everything one request causes: applied together, or not at all | [2.3](../2-many-things/3-two-records-at-once.md) |
| **Value** | A group of fields that go together, checked when made | [2.8](../2-many-things/8-values-and-enums.md) |
