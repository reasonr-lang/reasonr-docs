## 5. Model overview

### 5.1. Building blocks

| Concept | Keyword | Purpose | Counterpart |
|---|---|---|---|
| Bounded context | directory `contexts/<Context>/` | Where a model lives: names and identifiers work only inside it | Bounded context (DDD) |
| ACL | `acl` | Translates another bounded context's model into this one's | Anti-corruption layer |
| Aggregate | `aggregate` | A model of a real object, a consistency boundary; public commands and queries belong to it | Aggregate (DDD) |
| Actor | `actor` | An aggregate that is a user of the system | Aggregate + identity |
| Inner entity | `entity Aggregate.Name` | A part of an aggregate with its own identity inside it | Entity inside an aggregate |
| Command | `command` | Runs business logic | Command handler |
| Event | `event` | A change of entity state | Domain event + apply |
| Notification | `notification` | A message to the client about the result | — |
| Error | `error` | A message to the client about a broken rule | Domain exception |
| Query | `query` | Reading and search; the result is a value object | Query handler (CQRS) |
| Index | `index` | A declared way to search; may be unique | — |
| Projection | `projection` | A denormalized schema for search | Read model |
| Timer | `schedule(...)` | Deferred execution of a command | Deadline / scheduler |
| Value object | `value` | An immutable value with logic | Value object |
| Enumeration | `enum` | A finite set of variants | — |
| External system | `external` | A request to someone else's system | Port |
| Role | `role` | The right to call public methods | — |
| Sensitive data | `@sensitive` | Data of a subject that can be crypto-shredded: personal data, tokens, secrets | — |
| Rule | `rule` | A pure function an extension may override | Strategy |
| Extension | `extend`, `on`, `rule` | Customization for a customer: own fields and behavior | — |
| App | `app` | A frontend: who signs in, the menu, screens | — |
| Screen | `screen` | A layout of primitives bound to queries and commands | — |
| Primitive | `primitive` | A display pattern or a control; UI developers implement it | UI component |
| Migration | `migration` | A manual data migration | — |
| Test | `test` | A Given / When / Then scenario | ES tests |

### 5.2. How it fits together

```mermaid
flowchart LR
    UI[Apps / API] -->|command| C[Aggregate command]
    UI -->|query| Q[Query]
    C -->|call| C2[Commands of other aggregates of the bounded context]
    C -->|event| A[ACL of another bounded context]
    A -->|command| C3[Commands of its aggregates]
    C -->|event| E[Events]
    E -->|change| S[(Entity fields)]
    C -->|upsert/delete| P[(Projections)]
    C -->|schedule/delete| T[(Timers)]
    C -->|request| X[External systems]
    C -->|notification / error| UI
    T -.->|at the moment at| C
    X -.->|public command| C
    Q -->|reads| S
    Q -->|reads| P
    Q -->|value object| UI
```
