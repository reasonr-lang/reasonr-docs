# Why: the alternatives and the risks

What ReasonR was compared with before it was built, and what could go wrong with it. RFC [§2](../06-specification/rfc/02-motivation.md#2-motivation), [§35](../06-specification/rfc/35-alternatives-considered.md#35-alternatives-considered), [§36](../06-specification/rfc/36-risks.md#36-risks).

## The problem

In a typical backend, business logic is mixed with technology (an ORM, transactions, retries, serialization, queues, caches), so every feature goes through every layer anew; a requirement passes from analyst to backend to frontend to tester and loses meaning at each step; whoever understands the requirement cannot read the code; the non-functional requirements are smeared across the code; and an AI agent asked to add a feature can break transactionality, add an N+1 or store sensitive data in the clear without its author noticing.

## The alternatives

| Alternative | Why not |
|---|---|
| YAML or JSON with expressions in strings | no typing of expressions, poor errors, awkward to write logic in |
| BPMN, DMN, low-code tools | poorly versioned and reviewed in git, awkward for AI agents |
| Frameworks in Go, Kotlin or C# (Axon, EventFlow) | a product engineer cannot write or review such code, and technology leaks into the logic |
| Context Mapper (CML) | describes structure, not executable logic |
| Embedded languages (Lua, Starlark, CEL) | no domain concepts; Lua and Starlark are dynamically typed |
| A general-purpose language with linters | the restrictions can be bypassed: no guarantees by construction |
| Dynamic fields for customization (EAV) | typing and static checks are lost; extensions in code give the same with guarantees |

## The costs accepted

- Building the engine takes senior people: distributed systems, compilers, Go performance, the frontend platform, cryptography.
- The language is deliberately limited: what does not fit goes to external services or native modules.
- A new layer of abstraction: an engine's bug affects every model.
- The tools need investment: the language server, the diagnostics, debugging.

## The risks and their answers

| Risk | Answer |
|---|---|
| The language is not expressive enough | an RFC process for changes; what does not fit goes outside |
| The engine is complex | a narrow interface, two engine kinds, conformance suites |
| Generic storage is slow | typed key columns, indexes from the model, benchmarks, compilation to Go later |
| UI tests are brittle | labels from the model instead of CSS selectors |
| The layout language grows into a general one | primitives, bindings, labels, conditions and transitions only; anything new is a primitive |

## Still open

- **Ordering an integration:** how a product engineer orders a system's implementation, with the `external` declaration and its fake as the order, and how the model and tests work meanwhile.
- **Ordering from engine developers:** where a need the language and the engine cannot meet is recorded, and how the model works until it is met.

The software factory (the compiler's plan 0038) is the proposed answer to both.
