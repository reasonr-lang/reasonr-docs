## 2. Motivation

### 2.1. The problem

In a typical backend, business logic is mixed with technology: ORM, transactions, retries, serialization, queues, caches. As a result:

- every feature goes through the data layer, the integration layer, the UI layer and the business logic layer anew, although 95 % of that work is the same from feature to feature;
- a requirement travels a chain of hand-offs, analyst → backend → frontend → tester → analyst, and loses meaning at every step;
- whoever understands the requirement cannot read the code and check that it is implemented correctly;
- non-functional requirements (consistency, idempotency, audit, sensitive data protection, performance) are smeared across the code;
- an AI agent asked to "add a feature" can break transactionality, introduce an N+1 or store sensitive data in the clear, and the feature author will not notice.

### 2.2. Value by role

| Role | What they get |
|---|---|
| **Product engineer** | Clear top-level code that can be read and reviewed. One person builds and owns a whole feature — logic, interface, tests. Vibe coding without the risk of catastrophic mistakes with technology |
| **Engine, integration and UI developers** | Less repetitive code: technology is written once — in the engine, the integration service and UI primitives — not in every feature. Work comes as orders from product engineers, not with every feature |
| **Architect** | Non-functional requirements live inside a comparatively small engine and are easier to watch. The model is analyzed statically: the call graph, data access and sensitive data flows are visible before the first run |
| **Business** | Fewer hand-offs between people. Most of the program is business logic, so it needs fewer programmers and more product engineers who vibe-code and gather requirements. More predictability: the same person describes the requirements and the code |

### 2.3. Downsides

- Building the engine takes senior specialists: distributed systems, compilers, Go performance, the frontend platform, cryptography.
- The language is deliberately limited. Whatever does not fit goes to external services.
- A new abstraction layer appears, and engine bugs affect every model.
- Tooling needs investment: LSP, diagnostics, debugging.
