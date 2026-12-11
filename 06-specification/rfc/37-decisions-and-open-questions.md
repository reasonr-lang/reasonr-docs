## 37. Decisions and open questions

### 37.1. Decided

| Question | Decision |
|---|---|
| The name of the "after events" snapshot | `after` |
| Reading entity fields from outside | Only through the entity's own queries, which return value objects |
| Entity access | `[x]` → `T?`; `[x]?.cmd()` is safe; `[Type]` is a search |
| Entity existence | It exists if at least one event has happened to it |
| Zero identifiers | There are none: id types have no default, id fields are optional |
| Uniqueness | `@unique(<error>)` on an index, enforced by the engine |
| Timers | `schedule` returns a `Timer.Id`, deletion by id |
| Bulk projection updates | Not done |
| Incoming events of other bounded contexts | A public command call with a role |
| Processes and sagas between bounded contexts | Entities, timers and commands are enough |
| Reentrancy | Allowed; a nested call sees the current state |
| Navigation in UI tests | The direct screen address by default, `--navigate path` — from the menu |
| A UI place for a test step | A test does not know about places: the runner goes through all applicable places in k runs (§27.3); there is no `via` |
| Setup in UI tests | `given` goes through the API, only `when` and `then` through the UI |
| UI levels | The automatic UI, a layout of primitives, an own primitive — one mechanism (§22.1) |
| Typing primitives | Type variables with constraints (`<R, K id>`) and variants `A \| B` — only in primitive declarations; the compiler infers them in a layout (§22.7) |
| Interface texts | A layout string is a label in the app's base language; model texts and translations are `texts` blocks checked by the compiler; `##` is documentation only |
| Restricting access to individual records in the model (besides `public(<field>)` and checks in queries) | Maybe later |
| Localization | `texts` blocks of the model, by language (§22.11) |
| API versioning | Versions by date in the API contract next to the sources, translated by `@was` (§31.3.1) |
| Extending the standard library | Only through a PR to the language code |
| Storage, GC, journals, retention, keys | Decided entirely by the engine |
| Sensitive data | `@sensitive` + `forget`, leak control at compile time |
| Multitenancy | Isolation in the engine; customization through `extend`, `on`, `rule` |
| Implicit creation | The norm: `[x].cmd()` on an entity that does not exist creates it; existence is checked in commands (`if [id]`), and `?.` is used when the entity must already exist |
| Errors | Any error cancels the whole unit of work; entities react to each other with commands, not errors |
| The projection identifier | An own type `OrderMart.Id`, access `[martId]` |
| Dynamic extension fields without a deploy | Not needed |
| The order of `on` reactions | No explicit order needed |
| `decimal` precision | Fixed point: 18 digits after the point, up to 38 digits; `*` and `/` round half to even, `round` — away from zero |
| Iteration order of `set` and `map` | Insertion order; equality does not depend on order |
| Execution limits | Set by the engine; exceeding one is an execution fault; the value memory of a unit of work included (64 MB by default) |
| Strictness of `then` checks | Errors — exact, notifications and external requests — "contains" |
| Where access is checked | In the interpreter, at the start of a call from outside; the engine only authenticates |
| Value memory | The unit of work arena is shared by the interpreter and the engine; a result is valid until `Release` |
| The unit of work of a migration | Each command call from the migration |

### 37.2. Open

None now. The two questions that were open here, how a product engineer orders an integration and how they order from engine developers, were decided on 2026-12-10 (compiler plan 0039):

| Question | Decision |
|---|---|
| Ordering an integration | The `external` declaration, its fake (§18.1) and the tests on the fake are the order; the model and its tests work on the fake until the integration service, written against the generated contract, is accepted by the same tests ([an integration](../../08-guide/how-we-work/5-integration.md)) |
| Ordering from engine developers | A platform request in the platform's repository with the model sketch, the failing test or the load report; meanwhile the model works with a stand-in (an external system, a simpler model, the default store); the platform engineers decide, and a change of the language goes through the specification ([a platform change](../../08-guide/how-we-work/6-platform-change.md)) |
