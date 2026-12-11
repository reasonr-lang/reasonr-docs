## 24. Execution semantics

### 24.1. Unit of work

Handling one external command — from the API, UI, a timer, an external system or a migration — is a **unit of work** (UoW). The interpreter runs it **purely** and returns to the engine either effects or errors:

```
UoW = {
  entities:      [(type, id, version at load, events, state after events)],
  projections:   [upsert | delete],
  timers:        [schedule | delete],
  notifications: [...],
  external requests: [...],
  forget:        [subjects]
}
```

### 24.2. Interpreter and engine interaction

```mermaid
sequenceDiagram
    participant E as Engine
    participant R as Interpreter
    E->>R: Execute(command, arguments, caller, now)
    loop on the first access to [id] in the unit of work
        R->>E: Load(type, id)
        E-->>R: state, version, whether it exists
    end
    opt new T.Id / schedule
        R->>E: NewID(type)
        E-->>R: identifier
    end
    R-->>E: UoW or an error list
    Note over E: Errors → the effects are dropped.<br/>Otherwise the engine commits the UoW (checking uniqueness),<br/>then sends notifications and external requests.
    E->>R: Query(query, arguments, caller)
    loop
        R->>E: Load / Find
        E-->>R: records
    end
    R-->>E: a value object or errors
```

The interpreter **does not know** how storage, transactions, retries, delivery, encryption and journals work. The model guarantees only one thing: if there are errors (a uniqueness violation included), the effects are not applied, and external effects leave after commit. How to achieve that is up to the engine.

### 24.3. Execution rules

- An entity is loaded once per unit of work. A repeated `[id]` returns the same one — with the accumulated events.
- Extension `on` reactions run after the command that raised the event, in the order the events were raised.
- Recursion of the same command (A → … → A) is forbidden statically. A reentrant call of another command of the same entity is allowed.
- `now` is one for the whole unit of work.
- Execution is deterministic, so the engine may safely repeat it, for example on a conflict of concurrent changes. The iteration order of collections is defined ([§7.2](07-type-system.md#72-composite-and-built-in-types)); the engine issues `now` and identifiers.
- Access to a public command or query called from outside is checked by the interpreter at the start of the call: the entity state for field access (`command(customer)`) is already loaded. A violation is the error `forbidden`, with no effects. The engine only authenticates the caller.
- **Execution limits** are set by the engine; exceeding one is an execution fault (`internalError`). The defaults per unit of work: 100,000 loop iterations, nesting depth of command calls 64, 10,000 events, 1,000 each of timers, notifications and external requests, 64 MB of value memory of the unit of work.
