# C. What the language does not have, and why

| Not there | Instead | Why |
|---|---|---|
| `null` | `T?` with `none`, checked by the compiler | Using what is not there is the commonest failure of ordinary code ([1.1](../1-one-thing/1-a-patient-card.md)) |
| Changing a field in a command | An event that assigns it | Every change has a name and a place in the history ([1.3](../1-one-thing/3-commands-and-events.md)) |
| Decisions in an event | Decide in the command, record in the event | Events are applied again to rebuild a record, and must give the same result ([1.3](../1-one-thing/3-commands-and-events.md)) |
| Catching an error | Errors refuse the whole request; records react through commands | No half-done changes ([1.5](../1-one-thing/5-errors.md)) |
| Reading another record's fields in a command | Its command decides; or `prepare` reads before | The owner of the data keeps the rule; commands stay fast and safe to repeat ([2.2](../2-many-things/2-another-record.md)) |
| Searching in a command | A query on the screen; `prepare` | A command touches a known, small set of records ([2.2](../2-many-things/2-another-record.md)) |
| Waiting for another system | A request, then an answer command, and a timeout | Nothing hangs on someone else's slowness ([3.3](../3-time/3-waiting-for-others.md)) |
| "Select all" | Pages, or `limit` up to 100 | Nobody can pull a million rows by accident ([2.6](../2-many-things/6-search-and-lists.md)) |
| "Or" in a search, comparing two fields | `in` with a list; `value?` for an optional condition; a projection | A search must be able to use an index ([2.6](../2-many-things/6-search-and-lists.md)) |
| Bulk updates | `fanout`, a record at a time | One failure does not stop the rest ([3.6](../3-time/6-fanout.md)) |
| Deleting a record | A status; `forget` for sensitive data | A record is its history ([1.6](../1-one-thing/6-creating.md)) |
| Background jobs | Timers on records | Saved with the record, run once ([3.1](../3-time/1-timers.md)) |
| Inheritance | Traits | A record with a trait is just a record with more members ([7.6](../7-growing/6-reuse.md)) |
| Styles, sizes, loops in screens | Primitives and their settings; a new primitive | The look belongs to the UI developers, in one place ([5.2](../5-interface/2-screens.md)) |
| SQL, files, HTTP calls | The engine's stores; `file`; external systems | The model stays small and checkable ([0.2](../0-start/2-what-reasonr-is.md)) |
| A copy of the model for a customer | An extension | One model; every fix reaches everyone ([7.3](../7-growing/3-extensions.md)) |
| Mixing types silently | `decimal(x)`, `int(x)`, `string(x)` | A conversion nobody sees is where money goes ([1.2](../1-one-thing/2-numbers-and-money.md)) |
| Unnamed arguments | `name: value` everywhere | Two arguments cannot be swapped by accident ([0.4](../0-start/4-reading-a-model.md)) |
