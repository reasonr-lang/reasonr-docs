# 5. An integration

When the model needs another system, a payment service, an SMS provider, an insurer, an old system of the company, the work is split between the product engineer and an integration developer.

1. **The product engineer declares the external system** in the model: its requests, its queries, the role it answers with, and the commands it answers through ([lesson 6.2](../6-outside/2-external-systems.md)).
2. **The product engineer writes its fake** ([lesson 6.3](../6-outside/3-fakes.md)): what the system does with each request, as far as the model is concerned. The fake is the specification: "a charge up to the limit is paid, above it declined".
3. **The product engineer writes the tests** of the feature on the fake. Now the feature is complete in the model, and is tested and demonstrated without the real system.
4. **The order goes to the integration developers**: the declaration, the fake, the tests, and what is known of the real system (its documentation, its test account).
5. **The integration developer writes the integration service** against the contract the engine generates from the model (`reasonrd openapi --integrations`): it receives the requests, talks to the real system, and answers through the model's API with the system's role.
6. **They debug together** with `reasonrd dev --integrations Payments=http://localhost:9000`: the named system goes to the real service, the others stay on their fakes.
7. **Acceptance**: the same tests, with the integration in a preview environment; and a manual run against the real system's test account.

## Who decides what

- The product engineer decides **what** the model sends and what it expects back.
- The integration developer decides **how**: protocols, retries, mapping, credentials. If the real system cannot do what the fake does, they say so, and the declaration and the fake change first.

## What the integration developer gets for free

The engine signs every request with its key, retries until the model's deadline timer fires, gives every request an idempotency key, and keeps the personal values it carries encrypted until they leave. The integration service only translates.

Next: [a platform change](6-platform-change.md).
