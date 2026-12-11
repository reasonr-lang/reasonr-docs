# Engine kinds

An **engine kind** is how an engine keeps state and orders calls. The model, the API, MCP, the apps and the tests are the same on every kind; what differs is where a unit of work commits and what that costs. `engine:` in `engine.yaml` chooses the kind.

## stateless

Every instance runs calls with the engine's kernel over the main store. A unit of work loads its entities, runs, and commits in one transaction that writes the entities with their versions, the synchronous projections, the timers, the outbox and the idempotent answer. A concurrent change of an entity fails the version check, and the kernel runs the call again; the model is deterministic, so a rerun is safe. Instances share timers and the effect stream through leases in the store.

**Roles.** An instance runs the roles `reasonrd --roles` names, all by default:

| Role | What it does |
|---|---|
| `api` | the ingress: the HTTP API, MCP, the apps, the notifications |
| `timers` | every second, leases the due timers and runs their commands; instances share them, and a fault postpones a timer |
| `dispatch` | the effect stream from the outbox: asynchronous projections, the event store, the bus, the forget journal, the reactions of other processes' contexts, the external requests |

So a deployment may run many `api` instances and a few `timers,dispatch` ones. `reasonrd timers retry` brings back the timers that failed every attempt, and `reasonrd dispatch retry` delivers the dead letters again once the recipient is fixed ([operations](operations.md)).

**A process per context.** `contexts: [Dispatch]` makes a process serve only some bounded contexts; it refuses the others' calls with 421, and a reaction across the border runs from the effect stream in the receiver's process, after commit ([contexts and ACLs](../02-language/contexts-and-acl.md#how-the-engine-runs-it)).

## Other kinds

A kind is a module registered like any plugin ([plugins](plugins.md)). A platform loads another kind from a binary plugin built for the official `reasonrd`, or links it by its own manifest; the kind reads its own section of `engine.yaml`, named after it. The model, its tests and its clients do not change, and `reasonrd test --driver api` runs the same tests on it. Start on stateless: it needs only a database, scales its `api` instances freely, and is what the tests run on.

## Why

- [A narrow engine interface, many kinds](../07-why/engine.md#engine-kinds).
