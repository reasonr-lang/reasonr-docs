# Bounded contexts and ACLs

A large system speaks several languages: to booking, a ride is what a rider ordered; to dispatch, it is a job to give a driver. A **bounded context** is where one model lives, with its own meaning for each name. An **anti-corruption layer** (ACL) is the one place where a context reads another's model and translates it into its own, so a change in one context does not ripple through the others. RFC [§23](../06-specification/rfc/23-project-parts-and-directories.md#23-project-parts-and-directories), [§23.1](../06-specification/rfc/23-project-parts-and-directories.md#231-bounded-contexts), [§23.2](../06-specification/rfc/23-project-parts-and-directories.md#232-anti-corruption-layer).

```rr
# file: contexts/Booking/ride.rr
role rider

aggregate Ride
  id uuid
  pickup string
  driverName string?

  @create
  command(rider) Book(address string)
    booked(at: address)

  command assigned(name string)
    driverAssigned(name: name)

  event booked(at string)
    pickup = at

  event driverAssigned(name string)
    driverName = name

# file: contexts/Dispatch/job.rr
role dispatcher

aggregate Job
  id uuid
  pickup string
  driver string?

  command open(from string)
    opened(from: from)

  command(dispatcher) Assign(driverName string)
    driverSet(name: driverName)

  event opened(from string)
    pickup = from

  event driverSet(name string)
    driver = name

# file: contexts/Dispatch/booking.acl.rr
acl Booking
  ## A booked ride is a job to dispatch, with the same identifier
  on Booking.Ride.booked
    [Job.Id(id)].open(from: at)

# file: contexts/Booking/dispatch.acl.rr
acl Dispatch
  ## The dispatcher's choice is the ride's driver
  on Dispatch.Job.driverSet
    [Ride.Id(id)].assigned(name: name)
```

## Contexts

- **A context is a directory** `src/contexts/<Context>/`, named by one capitalized word (E1402), unique in the project with its modules' contexts.
- **A one-level namespace.** Its declarations are `Booking.Ride`, `Booking.Money`. A short name is looked up in its own context first. A type is not named like a context (E1406).
- **A context owns its model.** Its identifiers, types and methods work only inside it: a `Dispatch.Job.Id` field in `Booking`, or a call of a Dispatch command from Booking, is E1407. Same-named types of two contexts are two types, and each context declares its own common types (money, a point), so a change in one breaks no other.
- **Shared by the project:** roles (sign-in issues them), the apps (`src/apps/`), the shared primitives (`src/primitives/`), the traits (`src/traits/`). Tests see the whole project.
- **A flag** belongs to a context: `Booking.tips`.

## ACLs

An ACL lives in the **receiving** context, in a `*.acl.rr` file, and names its source: `acl Booking` in `contexts/Dispatch/` (E1412–E1414). Of the source it sees the entities' and actors' identifiers, events and public commands, the values and the enumerations; never their fields, projections or external systems (E1407). Its members:

- **`on Source.Type.event`** reacts to a source event (E1415, E1416). The body sees the event's arguments and `id`, the source entity's identifier. It runs in the **same unit of work**, after the root command, in event order, and its error cancels the source command too.
- **`actor Rider = Auth.User`**: a source actor acts as this context's actor with the same identifier (E1417). It passes `self` and `(Rider)` access, and `me` is the rider.
- **`actor Owner = Auth.User by account`**: the actor has an identifier of its own, and its field `account` holds the source actor's (E1426) — of its kind (`uuid?`), or the identifier of an actor of this context with the same one (`account Account.Id?` with `actor Account = Auth.User`, set to `me` in a command of `Account`). A unique index by the field alone finds the owner of a caller before its access is checked; a caller with none is no owner.
- **`query name(params) Result`**: a private query of this context that may call the source's queries and translate their answers. This context's queries, scopes and `prepare` call it by name; a command's body may not, and nothing else in the context reads the source's queries.

```rr skip
acl Geo
  ## The name of a zone, as Booking knows it
  query zoneName(zone string) ZoneRef
    let z = Geo.Zone.byCodeOf(zone: zone)
    return ZoneRef(name: z.name)
```

### Translating

- **An identifier, 1:1:** the same value as another type, `Job.Id(id)` from a `Ride.Id`. Only ACLs and tests may do this. Two actors of one context that the same source actor acts as are one user, so their identifiers translate anywhere in the context.
- **A reference by field,** when the correspondence is not 1:1: the receiver keeps the source's identifier as plain data and its events carry it back.
- **Values** by the receiver's own constructor, `GeoPoint(lat: p.lat, lon: p.lon)`; **enumerations** by value names, `CarClass(requestedClass)`, the receiver's enumeration having every source value (E1418).

The receiver keeps what it needs of the source in its own fields, from events; it never reads the source's state.

### Screens across contexts

A context's screen names its own context's screens. Another context's screen comes through the ACL, as its queries do: under a local name, its parameters translated — a local parameter as is, an identifier or an enumeration 1:1, a constant. Only a screen marked `@exported` may be imported; its parameters are then part of its context's interface.

```rr
# file: contexts/Agents/acl/knowledge.acl.rr
acl Knowledge
  ## A knowledge base's page
  screen BasePage(baseId Base.Id) = Knowledge.BasePage(baseId: Knowledge.KnowledgeBase.Id(baseId))

# file: contexts/Evals/acl/agents.acl.rr
acl Agents
  ## The agent's page: Evals adds its tab
  section AgentPage(agentId Agent.Id) = Agents.AgentPage(agentId: Agents.Agent.Id(agentId))

# file: contexts/Knowledge/base.rr
role admin

value BaseCard
  title string

aggregate KnowledgeBase
  id uuid
  title string

  query(admin) Card(baseId KnowledgeBase.Id) BaseCard
    let b = [baseId]
    return BaseCard(title: b?.title ?? "")

@title("Base") @exported
screen BasePage(baseId KnowledgeBase.Id)
  Card(KnowledgeBase.Card)

# file: contexts/Agents/agent.rr
value AgentCard
  name string

aggregate Agent
  id uuid
  name string

  query(admin) Card(agentId Agent.Id) AgentCard
    let a = [agentId]
    return AgentCard(name: a?.name ?? "")

aggregate Base
  id uuid

@title("{name}") @exported
section AgentPage(agentId Agent.Id) reads Agent.Card

@title("Overview")
screen AgentOverview(agentId Agent.Id) in AgentPage(order: 10)
  Card(Agent.Card)

@title("A base")
screen OpenBase(baseId Base.Id)
  Toolbar
    Link(BasePage, label: "The base")

# file: contexts/Evals/suite.rr
aggregate Agent
  id uuid

@title("Evaluations")
screen AgentEvals(agentId Agent.Id) in AgentPage(order: 40)
  Toolbar
```

The local name works in `Link`, `onOpen:`, `onDone:`, `Tabs` and `EmbedScreen`; a section joined this way gets the context's screens as tabs (`screen AgentEvals(agentId Agent.Id) in AgentPage(order: 70)`). The foreign screen's nodes keep their own access: an app that shows it must admit one of its context's actors (E0721).

## Tools

- `reasonr graph --contexts` draws the context map: the ACLs from source to receiver, with their events and actors.
- `reasonr extract Dispatch` lists what changes if Dispatch runs as a separate process or keeps a store of its own: the reactions across its border, their commands and the errors that would no longer cancel the source command, and the steps of the move — or why not yet (its sensitive data).

## How the engine runs it

All contexts compile into one program and one store, and a reaction runs in the source's unit of work, so a booking and its job commit together. An engine process may serve only some contexts (`contexts: [Dispatch]` in `engine.yaml`). It refuses the others' calls (HTTP 421), and a reaction across the border then runs in the receiver's process, from the effect stream after commit: at least once, without running twice. Its error no longer cancels the source command (it becomes a dead letter), and other commands may come between. So a context can move to its own process without a change of the model, and `reasonr extract` says what to check first. A context may keep a database of its own too (`contexts: {Billing: {main: billing}}`), its reactions with the others crossing through the effect stream or the bus, and `reasonrd context move` moves it there while it works ([stores](../03-engine/stores.md#a-bounded-contexts-own-main-store)).

## Why

- [Bounded contexts in the language](../07-why/structure.md#bounded-contexts-in-the-language): the borders the compiler keeps.
- [Reactions in one unit of work](../07-why/structure.md#reactions-in-one-unit-of-work): consistency by default, a process split when it is needed.

## In the guide

For product engineers, by task: [7.1. Billing apart from the clinic](../08-guide/7-growing/1-bounded-contexts.md).
