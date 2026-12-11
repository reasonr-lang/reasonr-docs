# 7. Why

Every decision behind the language and the engine, with what it beat and why, by topic. The decisions were made in the plans of each repository; this part collects them, and a new plan's decisions join it with the plan's stage. Each feature's page links its own decisions here.

1. [The language's form](language.md): indentation, names, annotations, types, `decimal`, no `null`.
2. [The model](model.md): aggregates, commands, events, errors, queries, searches, projections, timers, machines, counters, fan-out, traits, native modules, access, scopes.
3. [Structure](structure.md): bounded contexts, ACLs, modules, extensions, tenants, feature flags, the API contract.
4. [The engine](engine.md): the interpreter's interface, the stores and the outbox, idempotency, timers, roles, plugins, engine kinds, repositories, migrations, scale.
5. [Integrations, the bus and MCP](integrations.md).
6. [Sensitive data](sensitive-data.md).
7. [The interface](interface.md).
8. [Tests](tests.md).
9. [Identity and sign-in](identity.md).
10. [The project and its tools](project.md).
11. [The alternatives and the risks](alternatives.md).

## Decisions by plan

| Plan | Repository | Where its decisions are |
|---|---|---|
| 0001 The compiler | compiler | [language](language.md), [sensitive data](sensitive-data.md#taint-checking-in-the-compiler) |
| 0002 The interpreter | compiler | [language](language.md#decimal-for-money), [model](model.md#access-in-the-model), [engine](engine.md#the-arena-shared-by-the-interpreter-and-the-engine), [tests](tests.md#errors-checked-exactly) |
| 0003 The engine | engine | [engine](engine.md), [structure](structure.md#isolation-in-the-engine), [model](model.md#notifications-are-not-storage) |
| 0004 Sensitive data | engine | [sensitive data](sensitive-data.md) |
| 0005 Integrations | engine | [integrations](integrations.md), [model](model.md#projections-written-whole-by-one-entity) |
| 0006 The interface | engine | [interface](interface.md) |
| 0007 The structure | compiler | [engine](engine.md#commands-that-need-the-engine-are-the-engines), [project](project.md) |
| 0008 Developer tools | compiler | [project](project.md), [tests](tests.md#drivers-not-engines) |
| 0009 Modules | compiler | [structure](structure.md#modules-translated-not-edited); its "systems" were superseded by plan 0011 |
| 0010 Feature flags | compiler | [structure](structure.md#feature-flags-in-the-language) |
| 0011 Contexts, ACLs, aggregates | compiler | [structure](structure.md), [model](model.md#aggregates-as-the-boundary-of-consistency) |
| 0012 API governance | compiler | [structure](structure.md#the-api-contract-beside-the-model) |
| 0013 MCP | engine | [integrations](integrations.md#mcp-from-the-model) |
| 0014 Impact analysis | compiler | [tests](tests.md#affected-tests-by-compiled-functions) |
| 0015 Scale | compiler, engine | [engine](engine.md#scale) |
| 0016 Demo data | engine | no decisions table; [tests](tests.md#demos-through-public-commands) |
| 0017 Load tests | engine | [tests](tests.md#load-tests-as-tests) |
| 0018 Test workers | engine | [tests](tests.md#workers) |
| 0019 The replicated kind | replicated | [engine](engine.md#the-replicated-kind) |
| 0020 The split | compiler | [engine](engine.md#repositories-versions-documentation), [project](project.md) |
| 0021 Contracts | compiler | [engine](engine.md#the-model-as-an-object), [identity](identity.md#no-keycloak-in-the-engine) |
| 0022 Plugins | compiler | [engine](engine.md#a-narrow-contract-for-plugins) |
| 0023 The private kind | replicated | [engine](engine.md#the-replicated-kind-is-private) |
| 0024 Binary plugins | compiler | [engine](engine.md#binary-plugins) |
| 0025 Syntax | compiler | [language](language.md#annotations-and-method-chains-v03) |
| 0026 Reading | compiler | [model](model.md#no-reads-of-other-entities-in-a-command) |
| 0027 Streams | compiler | [model](model.md#live-queries-by-rerun), [model](model.md#fan-out-not-bulk-updates) |
| 0028 History, time, files | compiler | [model](model.md#history-from-events-zones-in-the-engine-files-as-values) |
| 0029 Access | compiler | [model](model.md#scopes-as-filters-configurable-roles-as-data) |
| 0030 Extensibility | compiler | [model](model.md#traits-not-inheritance), [model](model.md#native-modules-not-a-richer-language) |
| 0031 State machines | compiler | [model](model.md#state-machines-as-declarations) |
| 0032 Counters | compiler | [model](model.md#counters-inferred-not-declared) |
| 0033 The platform's interface | web | no decisions table: the theme and the catalogs of [the web](../05-modules/web.md) |
| 0034 The pilot's features | replicated | no decisions table |
| 0035 Identity | auth | [identity](identity.md) |
| 0036 Manual tests | engine | [tests](tests.md#the-manual-driver) |
| 0040 Tools over MCP, descriptions for agents, sensitive data | compiler | [integrations](integrations.md#the-tools-over-mcp), [integrations](integrations.md#descriptions-for-agents-as-annotations), [sensitive data](sensitive-data.md#sensitive-not-personal) |
| 0041 Optional search conditions | compiler | [model](model.md#optional-conditions-written-value) |

The RFC's own decided and open questions ([§37](../06-specification/rfc/37-decisions-and-open-questions.md#37-decisions-and-open-questions)) are spread over the same pages.
