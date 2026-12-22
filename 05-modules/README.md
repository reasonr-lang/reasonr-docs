# 5. Modules

The standard modules: what each gives, how it is configured, how it is checked. Some are **model modules** a project requires in `reasonr.yaml` ([modules](../02-language/modules.md)); the others are **engine plugins** a binary links ([plugins](../03-engine/plugins.md)), and the standard `reasonrd` has most of them already.

| Module | Kind | What it gives |
|---|---|---|
| [Training](training.md) (`reasonr-training`) | a model module | the courses of a product's lessons, the trainees, the attempts, the exams and their questions |
| [Authentication](authentication.md) (`reasonr-auth`) | a model module, a tool, a service, an npm package | people's accounts and sign-in through Keycloak: a realm per tenant from the model, phones, machines, agents, the sign-in portal |
| [The web](web.md) (`reasonr-web`) | npm packages, engine plugins | the React runtime, the standard catalog, `reasonr-ui`, the web test driver |
| [The apps for phones](mobile.md) (`reasonr-mobile`) | npm packages, an engine plugin | the React Native runtime, the standard catalog on the phone, `reasonr-mobile`, the mobile test driver |
| [stateless](stateless.md) (`reasonr-stateless`) | an engine kind | the default engine kind: transactions in the database |
| [replicated](replicated.md) (`reasonr-replicated`, private) | an engine kind, a binary plugin | a replicated state machine: linearizable commands with no conflicts, on the same model |
| [PostgreSQL](postgres.md) (`reasonr-postgres`) | engine adapters | every store, the notification hub |
| [MongoDB](mongodb.md) (`reasonr-mongodb`) | engine adapters | every store |
| [Kafka](kafka.md) (`reasonr-kafka`) | engine adapters | the bus, the requests' transport |
| [Vault](vault.md) (`reasonr-vault`) | an engine adapter | the sensitive data's master key |
| [The distribution](distribution.md) (`reasonr-dist`) | a binary | the standard `reasonrd` with the official plugins |

Each module's repository holds its own development notes and tests; these pages are what its users need.
