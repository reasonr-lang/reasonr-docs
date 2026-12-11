# 6. A platform change

Sometimes the model cannot do what the business needs: the language has no way to say it, a store is missing, or the system is not fast enough. That is a request to the platform engineers, and the feature does not wait for it.

## When it is a platform request

| The sign | An example |
|---|---|
| The language cannot say it | A computation no rule can express; a kind of search a query cannot do |
| A store or a channel is missing | Reports need an analytics database; events must go to a bus the platform has no adapter for |
| It is too slow | A load test fails, and the model is already as simple as it can be ([lesson 8.4](../8-quality/4-load.md)) |
| The engine does not do it | A new kind of sign-in; a new deployment target |

## The steps

1. **The product engineer writes the request** as an issue in the platform's repository, with what the business needs, why the model cannot do it, and the evidence: the model sketch that does not compile, the failing test, or the load test's report.
2. **Meanwhile, the feature goes on** with the best stand-in:
   - a computation the language lacks goes to an **external system** for now: the model declares it, a fake does it in tests ([5](5-integration.md));
   - a slow path gets a **simpler model**: a projection instead of a search, a counter instead of a count;
   - a missing store is replaced by the **default one**: correct, if not as fast.
3. **The platform engineers decide**: a configuration, an adapter or a plugin of the engine; or a change of the language or the engine, which goes through the framework's own plans and the specification ([the specification](../../06-specification/README.md)).
4. **The model switches** from the stand-in to the real thing when it is released, and the same tests show nothing broke.

## Who decides what

- The product engineer decides **what** is needed and how urgent it is.
- The platform engineers decide **how**, and whether it is a platform change at all: often a different model does the job, and they say so.
- A change of the language itself is decided by the framework's authors, in the open, because every product depends on it.

Next: [a customer's special behavior](7-customer-behavior.md).
