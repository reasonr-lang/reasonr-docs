# 2. The four parts of a project

A product made with ReasonR has four parts, each usually in a repository of its own, each owned by a role.

| Part | Repository (as in the pilot) | Owner | Holds |
|---|---|---|---|
| **The model** | `<product>-model` | Product engineers | `src/`: the bounded contexts, the apps and screens, the tests, the demos, the extensions; `api/`: the API contract |
| **The integrations** | `<product>-integrations` | Integration developers | The services that connect the model's external systems to the real ones |
| **The interface** | `<product>-ui` | UI developers | The implementations of the primitives the model declares, the theme |
| **The platform** | `<product>-platform` | Platform engineers | The engine's build and configuration, the environments, the release |

```text
             orders primitives                  orders integrations
  ┌──────────┐ ───────────────►  ┌──────────┐    ┌───────────────┐
  │  model   │                   │    UI    │    │ integrations  │
  └──────────┘ ◄─── contract ─── └──────────┘    └───────────────┘
       │                                                ▲
       │ runs on                    contract from model │
       ▼                                                │
  ┌──────────────────────────────────────────────────────┐
  │ platform: the engine, its stores, the servers        │
  └──────────────────────────────────────────────────────┘
```

## How the parts stay in step

Every link between the parts is a contract made from the model, and checked:

- **Model → interface**: the types of every primitive's data (`reasonr build --ui-types`); the UI build refuses an implementation that does not match.
- **Model → integrations**: the OpenAPI of the integration service (`reasonrd openapi --integrations`); the model's fakes say what each request should cause.
- **Model → platform**: `reasonrd check --config engine.yaml` checks the configuration against the model before a server starts.
- **Model → partners**: the API contract ([partners and the API](8-partners-api.md)).

So a product engineer changes the model freely, and the other parts learn of a change that concerns them at build time, not in production.

Next: [a feature from the requirement to production](3-feature-lifecycle.md).
