# The unit of work

Every call from outside (a client's command, a timer, an external system's answer, a migration) is one **unit of work**. The model's code runs as a pure function of the call and the state it reads, and returns either all its effects or its errors. The engine applies the effects in one commit and only then lets anything out. This is what makes a model safe to write without thinking about transactions, retries or partial failures. RFC [§24](../06-specification/rfc/24-execution-semantics.md#24-execution-semantics).

## What a unit of work is

```text
unit of work = {
  entities:          (type, id, version at load, events, state after them) …
  projections:       upserts and deletes
  timers:            scheduled and cancelled
  notifications:     …
  external requests: …
  forget:            subjects
}
```

The interpreter builds it in memory: it loads each entity the call reaches once (a second `[id]` gives the same one, with its events so far), runs the commands, nested calls and reactions, and collects their effects. It reads nothing else, issues nothing itself and touches no store.

## The guarantees

1. **All or nothing.** A call that ends with an error, a uniqueness violation or a fault applies none of its effects: no event, row, timer, request or notification.
2. **Outside only after commit.** Notifications and external requests leave after the engine commits, so nobody hears of a change that did not happen.
3. **Determinism.** The same call on the same state gives the same unit of work. The engine supplies `now` (one for the whole unit) and new identifiers, and collections iterate in a defined order. So the engine may run a call again (on a conflict with a concurrent change, after a crash) and get the same result.
4. **Access first.** The interpreter checks a public method's access at the start of the call, with the entity already loaded for field access; a failure is `forbidden` and nothing else. The engine only authenticates the caller.

## The order of execution

- Nested commands run where they are called; a command of the same entity starts from the state with every event raised so far.
- ACL reactions and extensions' `on` reactions run after the command that raised the event, in the order of the events; the reactions they trigger come next.
- A state machine's `on enter` and `on leave` run after the command that made the transition.
- Recursion of the same command (A → … → A) is a compile error; a reentrant call of another command of the same entity is allowed.

## The limits

The engine bounds a unit of work, and going over a bound is a fault (`internalError`). The defaults: 100,000 loop iterations, a call depth of 64, 10,000 events, 1,000 each of timers, notifications and requests, 64 MB of values.

## How the engine runs it

```mermaid
sequenceDiagram
    participant E as Engine
    participant R as Interpreter
    E->>R: Execute(command, arguments, caller, now)
    loop the first access to [id] in the unit of work
        R->>E: Load(type, id)
        E-->>R: state, version, whether it exists
    end
    R-->>E: the unit of work, or the errors
    Note over E: Errors: the effects are dropped.<br/>Otherwise the engine commits the unit of work,<br/>checking uniqueness and versions,<br/>then sends notifications and requests.
```

What a commit is depends on the engine kind. The **stateless** kind loads entities from the database and commits a unit of work in one database transaction, checking each entity's version; a concurrent change makes it run the call again on the new state. The effects that leave (requests, asynchronous projections, the event store, the bus) are written to an **outbox** in the same transaction and delivered from it, at least once and in order. Other kinds keep state elsewhere with the same guarantees. [The engine](../03-engine/README.md) describes each.

## Why

- [All or nothing, outside after commit](../07-why/model.md#errors-are-collected-never-caught).
- [A pure interpreter behind a narrow engine interface](../07-why/engine.md#a-pure-interpreter-behind-a-narrow-interface): one model on many engines.

## In the guide

For product engineers, by task: [1.4. What a command sees](../08-guide/1-one-thing/4-the-snapshot.md), [2.3. Two records at once](../08-guide/2-many-things/3-two-records-at-once.md).
