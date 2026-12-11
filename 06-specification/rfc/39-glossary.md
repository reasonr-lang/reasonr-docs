## 39. Glossary

| Term | Meaning |
|---|---|
| **Model** | A ReasonR program — a description of the business logic of a bounded context |
| **Engine** | The implementation of everything technological: storage, commit, delivery, the API, UI, encryption, tenants |
| **Interpreter** | The core that runs the model; a pure function "command → unit of work" |
| **Env** | The interface through which the interpreter gets data from the engine (`Load`, `Find`, `NewID`) |
| **SPI** | Service Provider Interface — an interface the provider (the engine) **implements** and the core calls, unlike an API the core provides. Here the SPI is `Env` |
| **Unit of work (UoW)** | All the effects of handling one external command; applied together or not at all |
| **Existence** | An entity exists if at least one event has happened to it |
| **Snapshot** | The immutable state of an entity when a command starts |
| **after** | The entity state with the events the command has already raised |
| **Actor** | An entity that is a user of the system |
| **Subject** | The entity that owns sensitive data; each subject has its own key |
| **Crypto-shredding** | Deleting data by destroying its encryption key |
| **Tenant** | A client of a multitenant system with its own isolated data; served by the base model or a model with an extension |
| **Extension** | A customization for a customer: `extend`, `on`, `rule` and its own declarations on top of the base model, directory `extensions/<name>/` |
| **Rule** | A pure function with default behavior that an extension may override |
| **App** | A frontend over the model: who signs in, the menu, screens |
| **Screen** | A layout of primitives bound to queries and commands |
| **Texts** | Interface labels: layout strings and `texts` blocks per language |
| **Place** | A layout node bound to a query or command; UI tests go through places |
| **Product engineer** | The author of a whole feature: the model, the interface from primitives, acceptance tests; knows only ReasonR |
| **UI primitive** | A display pattern or a control: declared in the model, implemented on the platform by UI developers |
