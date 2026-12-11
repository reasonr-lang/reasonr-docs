# 2. The language

A page per feature, in reading order. Each says what the feature is for, shows a model the compiler builds, gives its rules and edge cases, and says what the engine does with it. The exact rule is the [specification](../06-specification/README.md); the whole language on one page is the [cheat sheet](cheatsheet.md).

## The core

1. [Syntax](syntax.md): indentation, names, literals, annotations.
2. [Types and expressions](types.md): the types, optionals, the operators, the standard library.
3. [Values and enumerations](values-and-enums.md): the domain's vocabulary.
4. [Aggregates and actors](aggregates.md): identifiers, fields, existence, indexes.
5. [Commands](commands.md): what a call may do, errors that do not stop it, `after`.
6. [Events](events.md): the only way state changes.
7. [Errors and notifications](errors-and-notifications.md): what a call tells, and texts for people.
8. [Queries](queries.md): reading, searching through indexes, pages, sorting, words.
9. [The unit of work](execution.md): all or nothing, outside after commit, determinism.

## Structure

10. [Inner entities](inner-entities.md): parts of an aggregate with an identity.
11. [Projections](projections.md): tables for searches across entities.
12. [Bounded contexts and ACLs](contexts-and-acl.md): one model per context, translation at the border.
13. [Traits](traits.md): shared shapes of types.
14. [Modules](modules.md): models other projects use.

## Behavior over time

15. [Timers](timers.md): commands that run later.
16. [State machines](state-machines.md): life cycles, guards, timeouts.
17. [History, time zones and files](history-time-files.md).
18. [Fan-out](fanout.md): a command over many records.
19. [Counters](counters.md): numbers many callers change at once.

## Reading and the outside world

20. [prepare](prepare.md): what a command reads before its unit of work.
21. [External systems](external-systems.md): requests, queries, fakes, the integration contract.
22. [Native modules](native-modules.md): Go functions the model calls.

## People and organizations

23. [Access](access.md): roles, actors, configurable roles, scopes.
24. [Sensitive data](sensitive-data.md): marking, leak checks, forgetting.
25. [Tenants and extensions](tenants-and-extensions.md): isolation and per-customer changes.
26. [Feature flags](feature-flags.md): shipping switched off, rolling out, removing.

## The interface

27. [Apps and screens](apps-and-screens.md): layouts, binding, access, the automatic interface.
28. [Primitives](primitives.md): declaring, implementing, defaults; the [standard catalog](catalog.md).
29. [Texts and languages](texts.md).

## Tests

30. [Tests](tests.md): given, when, then; drivers, coverage, affected tests.
31. [Demos and load tests](demos-and-load-tests.md).
