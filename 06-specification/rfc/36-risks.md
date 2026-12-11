## 36. Risks

| Risk | Mitigation |
|---|---|
| The language turns out not expressive enough | An RFC process for language changes; everything extra goes to external services |
| Engine complexity | A narrow `Env` interface, two implementations from day one, engine compatibility tests |
| Performance of generic storage | Typed index key columns, indexes from the model, benchmarks, compilation to Go |
| Brittle UI tests | Stable labels from the model instead of CSS selectors |
| The layout language grows into a general-purpose one | A layout has only primitives, bindings, labels, `if` and transitions: no styles, loops or expressions; anything new is a new primitive |
| The primitive catalog cannot keep up with product engineers | The automatic UI in place of a primitive not yet built; an order is a primitive declaration that already compiles |
| Extension sprawl | Additions and rules only; explicit `exclude(test: …, reason: …)` is visible in review |
| Cryptography mistakes | Encryption only in the engine, standard primitives, a KMS; the model only says "whose data" |
