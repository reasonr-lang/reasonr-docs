# A. I want to… → use…

Every task of the guide, with its tool and where to read more: the lesson, then the engineering page.

## Data

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| keep track of a kind of thing | `aggregate` with fields | [1.1](../1-one-thing/1-a-patient-card.md) | [aggregates](../../02-language/aggregates.md) |
| say that a field may be missing | `T?`, `none`, `?.`, `??` | [1.1](../1-one-thing/1-a-patient-card.md) | [types](../../02-language/types.md) |
| store money | `decimal`, `round(x, 2)` | [1.2](../1-one-thing/2-numbers-and-money.md) | [types](../../02-language/types.md) |
| give a fixed list of choices | `enum` | [2.8](../2-many-things/8-values-and-enums.md) | [values and enums](../../02-language/values-and-enums.md) |
| group fields that go together, always valid | `value` with `check` | [2.8](../2-many-things/8-values-and-enums.md) | [values and enums](../../02-language/values-and-enums.md) |
| link one record to another | an identifier field, `Patient.Id?` | [2.1](../2-many-things/1-references.md) | [types](../../02-language/types.md) |
| forbid duplicates | `@unique(error) index` | [2.7](../2-many-things/7-uniqueness.md) | [aggregates](../../02-language/aggregates.md) |
| keep parts with their own identity inside a record | an inner `entity` | [2.5](../2-many-things/5-where-a-rule-lives.md) | [inner entities](../../02-language/inner-entities.md) |
| number records 1, 2, 3 | `id sequence` with `@create` | [1.6](../1-one-thing/6-creating.md) | [aggregates](../../02-language/aggregates.md) |
| keep a moment and show local time | `timestamp`, `zone`, `timeIn`, `dateIn` | [3.4](../3-time/4-time-zones.md) | [history, time, files](../../02-language/history-time-files.md) |
| keep an uploaded file | `file` | — | [history, time, files](../../02-language/history-time-files.md) |

## Changing data

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| let a user change something | a `command` that raises an `event` | [1.3](../1-one-thing/3-commands-and-events.md) | [commands](../../02-language/commands.md), [events](../../02-language/events.md) |
| create a record | its first event; `if [id]` to refuse twice | [1.6](../1-one-thing/6-creating.md) | [aggregates](../../02-language/aggregates.md) |
| refuse a request | `error`, `hasErrors`, `return` | [1.5](../1-one-thing/5-errors.md) | [errors and notifications](../../02-language/errors-and-notifications.md) |
| check the result of a command | `after` | [1.4](../1-one-thing/4-the-snapshot.md) | [commands](../../02-language/commands.md) |
| change two records together | call the other's command | [2.3](../2-many-things/3-two-records-at-once.md) | [execution](../../02-language/execution.md) |
| ask another record to check something | call its command; it raises the error | [2.2](../2-many-things/2-another-record.md) | [commands](../../02-language/commands.md) |
| use another record's data in a command | `prepare` with a query | [2.4](../2-many-things/4-prepare.md) | [prepare](../../02-language/prepare.md) |
| keep a rule under concurrency | put it in the record that owns the data | [2.5](../2-many-things/5-where-a-rule-lives.md) | [aggregates](../../02-language/aggregates.md) |
| compute something by a named formula | `rule` | [2.9](../2-many-things/9-rules.md) | [tenants and extensions](../../02-language/tenants-and-extensions.md) |
| change many records | `fanout` | [3.6](../3-time/6-fanout.md) | [fan-out](../../02-language/fanout.md) |
| count without conflicts | a counter: events that only add | [3.7](../3-time/7-counters.md) | [counters](../../02-language/counters.md) |
| sums and counts by day, class or doctor for any period | a report: an aggregate search over the events | [3.8](../3-time/8-reports.md) | [reports](../../02-language/reports.md) |
| a dashboard that answers at once | a `rollup` of the events | [3.8](../3-time/8-reports.md) | [reports](../../02-language/reports.md#rollups) |
| a download of a whole report | a `stream<Row>` query and `ExportButton` | [3.8](../3-time/8-reports.md) | [reports](../../02-language/reports.md#the-answers) |
| allow only some status moves | `machine`, `@when` | [3.2](../3-time/2-state-machines.md) | [state machines](../../02-language/state-machines.md) |

## Reading data

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| show a record | a `query` returning a `value` | [1.7](../1-one-thing/7-queries.md) | [queries](../../02-language/queries.md) |
| list and search | `.where` (with `value?` for an optional filter), `.sort`, `.page`, `.limit`, `.select` | [2.6](../2-many-things/6-search-and-lists.md) | [queries](../../02-language/queries.md) |
| search by words | `@text index`, `.matches` | [2.6](../2-many-things/6-search-and-lists.md) | [queries](../../02-language/queries.md) |
| report across several records | `projection` | [7.2](../7-growing/2-projections.md) | [projections](../../02-language/projections.md) |
| show who changed what | `history(...)`, `@title` on events | [3.5](../3-time/5-history.md) | [history, time, files](../../02-language/history-time-files.md) |

## Time

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| do something later | `schedule`, `cancel` | [3.1](../3-time/1-timers.md) | [timers](../../02-language/timers.md) |
| time out a status | `timeout(state, after: …)` | [3.2](../3-time/2-state-machines.md) | [state machines](../../02-language/state-machines.md) |
| wait for another system | a request, an answer command, a timeout | [3.3](../3-time/3-waiting-for-others.md) | [external systems](../../02-language/external-systems.md) |

## People

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| say who may do what | `role`, `actor`, the access parentheses | [4.1](../4-people/1-roles-and-actors.md) | [access](../../02-language/access.md) |
| restrict which records a user sees | `scope` | [4.2](../4-people/2-scopes.md) | [access](../../02-language/access.md) |
| let an administrator define roles | `@configurable`, `std.Role`, `std.HasRoles` | [4.3](../4-people/3-configurable-roles.md) | [access](../../02-language/access.md) |
| protect and forget sensitive data | `@sensitive`, `forget` | [4.4](../4-people/4-sensitive-data.md) | [sensitive data](../../02-language/sensitive-data.md) |
| tell a user something | `notification`, `to:` | [6.1](../6-outside/1-notifications.md) | [errors and notifications](../../02-language/errors-and-notifications.md) |

## Screens

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| give a group of users an app | `app` with a `Menu` | [5.1](../5-interface/1-apps.md) | [apps and screens](../../02-language/apps-and-screens.md) |
| get screens without writing them | `@auto` | [1.9](../1-one-thing/9-the-first-screen.md) | [apps and screens](../../02-language/apps-and-screens.md) |
| lay out a screen | `screen` with primitives | [5.2](../5-interface/2-screens.md) | [the catalog](../../02-language/catalog.md) |
| translate the apps | `texts` | [5.3](../5-interface/3-texts.md) | [texts](../../02-language/texts.md) |
| get a block the catalog lacks | declare a `primitive`; a task for the UI developers | [5.4](../5-interface/4-ordering-a-primitive.md) | [primitives](../../02-language/primitives.md) |

## The outside world

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| send something to another system | `external` with a `request` | [6.2](../6-outside/2-external-systems.md) | [external systems](../../02-language/external-systems.md) |
| test without that system | `fake` | [6.3](../6-outside/3-fakes.md) | [external systems](../../02-language/external-systems.md) |
| ask another system before acting | an external `query` in `prepare` | [6.4](../6-outside/4-external-queries.md) | [external systems](../../02-language/external-systems.md) |
| open an API to partners | `reasonr api publish`, `release`, `@was` | [6.5](../6-outside/5-api-for-partners.md) | [the API contract](../../03-engine/api-contract.md) |
| let AI agents use the system | nothing: MCP | [6.6](../6-outside/6-mcp.md) | [MCP](../../03-engine/mcp.md) |
| compute what the language cannot | a native module, a task for the platform engineers | — | [native modules](../../02-language/native-modules.md), [a platform change](../how-we-work/6-platform-change.md) |

## Growing

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| split the system by department | bounded contexts, `acl` | [7.1](../7-growing/1-bounded-contexts.md) | [contexts and the ACL](../../02-language/contexts-and-acl.md) |
| behave differently for one customer | an extension: `extend`, `rule`, `on`, `exclude` | [7.3](../7-growing/3-extensions.md) | [tenants and extensions](../../02-language/tenants-and-extensions.md) |
| ship unfinished work | `feature`, `@feature` in tests | [7.4](../7-growing/4-feature-flags.md) | [feature flags](../../02-language/feature-flags.md) |
| rename or change stored data | `@was`, migrations | [7.5](../7-growing/5-changing-production.md) | [operations](../../03-engine/operations.md) |
| reuse a part of a record | `trait` | [7.6](../7-growing/6-reuse.md) | [traits](../../02-language/traits.md) |
| use a ready module | `requires:` in `reasonr.yaml` | [7.6](../7-growing/6-reuse.md) | [modules](../../02-language/modules.md) |

## Quality

| I want to | Use | Lesson | In depth |
|---|---|---|---|
| prove a requirement | `test` with `given`, `when`, `then` | [1.8](../1-one-thing/8-the-first-test.md) | [tests](../../02-language/tests.md) |
| test through the apps | `--driver web` | [5.5](../5-interface/5-testing-screens.md) | [testing](../../04-tools/testing.md) |
| find what no test checks | `--coverage ui,transitions,model` | [8.1](../8-quality/1-test-levels.md) | [testing](../../04-tools/testing.md) |
| test two people at once | `meanwhile` | [8.2](../8-quality/2-races.md) | [tests](../../02-language/tests.md) |
| fill a demo | `demo` | [8.3](../8-quality/3-demo-data.md) | [demos and load tests](../../02-language/demos-and-load-tests.md) |
| check the speed | a `*.perf.rr` test, `reasonrd perf` | [8.4](../8-quality/4-load.md) | [demos and load tests](../../02-language/demos-and-load-tests.md) |
| understand a compiler message | `reasonr diag explain` | [8.5](../8-quality/5-compiler-messages.md) | [diagnostics](../../06-specification/diagnostics.md) |
| accept a release by hand | `--driver manual` | [8.6](../8-quality/6-acceptance.md) | [testing](../../04-tools/testing.md) |
