# Apps and screens

The interface is part of the model, built from **primitives**: ready blocks such as a table, a card, a form, a map. The product engineer chooses which primitives a screen has and binds them to queries and commands; UI developers decide how primitives look. So a screen is a few lines that say what is shown and what can be done, and access, validation and messages come from the model. RFC [§22](../06-specification/rfc/22-interface-ui.md#22-interface-ui).

```rr
role dispatcher

enum RideStatus
  booked
  done
  cancelled

value RideRow
  rideId Ride.Id
  rider string
  status RideStatus
  bookedAt timestamp

value RideCard
  rider string
  status RideStatus
  bookedAt timestamp

aggregate Ride
  id uuid
  rider string
  status RideStatus
  bookedAt timestamp

  index byStatus(status, desc(bookedAt))

  @create
  command(dispatcher) Book(riderName string)
    booked(name: riderName, at: now)

  @when(booked)
  command(dispatcher) Cancel(reason string)
    cancelled(why: reason)

  event booked(name string, at timestamp)
    rider = name
    bookedAt = at

  event cancelled(why string)
    status = cancelled

  error notFound

  query(dispatcher) Board(withStatus RideStatus?, pageReq PageRequest) page<RideRow>
    return [Ride]
      .where(status == withStatus?)
      .sort(desc(bookedAt))
      .page(pageReq)
      .select(RideRow(rideId: id, rider: rider, status: status, bookedAt: bookedAt))

  query(dispatcher) Card(rideId Ride.Id) RideCard
    let r = [rideId]
    if r == none
      notFound()
      return
    return RideCard(rider: r.rider, status: r.status, bookedAt: r.bookedAt)

@title("Rides")
screen Rides
  Toolbar
    Link(NewRide)
  Table(Ride.Board, onOpen: RidePage)
    Columns
      bookedAt
      rider
      status(StateBadge)
    RowActions
      Confirm(Ride.Cancel, label: "Cancel")

@title("Ride")
screen RidePage(rideId Ride.Id)
  Card(Ride.Card, live: true)
    rider
    status
    bookedAt
    Actions
      Confirm(Ride.Cancel, label: "Cancel")

@title("New ride")
screen NewRide
  Form(Ride.Book, onDone: Rides)

@title("Dispatch") @language(en)
app(dispatcher) Dispatch
  Menu
    Rides
```

## Apps

An **app** is a frontend: who signs in, its menu, its screens. A model has any number: the rider's, the driver's, the office's.

- **`app(who) Name`**: the parentheses admit callers as a command's access does: roles and actor types. The actor type is `me` in its screens.
- **`@title`**, **`@language(en)`** (the base language of its layout strings) and **`@platforms(web, mobile, desktop)`** (checked: every primitive the app uses must be implemented on each; `desktop` — the app in the [desktop shell](../03-engine/interface.md#the-desktop-app), on the web runtime).
- **`default(Type, Primitive(…))`** sets the primitive for a type in this app; see [primitives](primitives.md#defaults).
- Its body is the root layout, usually a `Menu` of screens. A screen belongs to every app that reaches it: a menu, a link, a transition, an embedding.

An app lives in `src/apps/<App>/app.rr`; its screens live in the contexts whose methods they bind.

**An actor the user is by a field.** An actor with an id of its own that a user acts as by a field of it (`actor Owner = Auth.User by account`, [contexts and ACLs](contexts-and-acl.md)) is not `me` in a layout: the layout does not know its id. Its app is entered by the user (`app(Auth.User, Fleet.Account) Partner`); its screens read it through its own queries (`Card(Owner.Profile)`, `List(Vehicle.Owned)`), and the engine finds the owner whose `account` is the user. A command on it takes the id from such a query's data (`Edit([ownerId].Rename)`). The pilot's Partner app is one: a partner claims their owner with the office's code (`Account.ClaimOwner`), then sees their vehicles.

### How to check

**Ask the agent:** "Add an app for the owners of the vehicles and show that a partner sees only their own after claiming the owner."

**In the terminal:**

```sh
reasonr check src                                  # W1301 if the app's users cannot see a node
reasonrd test --driver web src                     # the owner's tests run through the Partner app
curl -H 'Authorization: Test actor=Auth.User:<user>' localhost:8080/app/Partner/Fleet.PartnerHome
```

## Screens

A **screen** is a tree of layout lines, with parameters as a command has (`screen RidePage(rideId Ride.Id)`). A line is:

- **a primitive**, `Table(Ride.Board, onOpen: RidePage)`: its binding first, then its properties;
- **a field** of the data in scope, `rider`, or with its primitive, `status(StateBadge)`;
- **a part** of the primitive above it, `Columns`, `RowActions`, `Actions`, `Filters`;
- **a screen** without a binding: embedded in place.

Properties are named arguments: `label: "…"`, `visible: condition`, `on<Event>: Screen` or `back`, and the primitive's own parameters (`size: 50`, `live: true`). A layout has no styles, sizes, loops or expressions beyond conditions: what it cannot say is a new primitive.

## Binding

A screen is nested **scopes**: the screen's parameters and `me`, then a primitive's query data, then a table's row, then a command's form. The compiler fills each argument and target from them:

1. **An argument, by name:** an explicit value (`newEmail: email`, `rideId: new`); else the same-named value of the nearest scope (a row's field, the data's, a screen parameter); else **input**, a filter of a query or a field of a command's form. A `PageRequest` is the primitive's.
2. **A command's target, by type:** an explicit `[expression]`; else the only `Ride.Id` in the nearest scope that has one; else `me` when the command is the app's actor's; else a form field with the type's picker. Two `Ride.Id`s in one scope are E0705.
3. **Fixed or editable:** values from parameters, `me` and `new` are fixed and not shown; values from data start a form's fields, so an edit form opens with the current values. Name a query's value fields like the command's parameters, and the form fills itself; else bind explicitly (E0706).
4. **After a command** the screen reads its data again; the runtime shows the command's notifications and errors, an `invalidArgument` next to its field.

Above, `Confirm(Ride.Cancel)` in a row targets that row's `rideId` and asks for `reason` in its dialog; on the card it targets the screen's `rideId`. `onOpen: RidePage` takes the row's `rideId`. `onDone: Rides` returns to the list after booking: a screen opened on done must get its parameters from the form, and a create command's new identifier is the engine's, not the form's (E0710).

`reasonr explain Dispatch.RidePage` shows where each argument comes from.

## Transitions and access

- **Events** of a primitive carry data: a table's `open` its row, a form's `done` its values. `on<Event>: Screen` opens a screen whose parameters come by name from the event and the scopes; `back` returns.
- **Access is the model's.** A node whose method the caller may not call is hidden, and a screen with nothing visible leaves the menu; for a configurable actor, its permissions decide. A command with `@when` is hidden when its record is in another state. `visible:` is a display hint: the command checks the state itself anyway.
- **An app's API** is only the operations of its screens: the dispatch app cannot call a method it does not show.
- The compiler warns about a node nobody admitted to the app can use (W1301) and a screen nothing reaches (W1302).

## Sections and embedded screens

A **section** is a page that several contexts add tabs to: settings, a record's page. It is declared once, and each screen joins it; the section does not list its members, so a new context adds a tab without touching the others.

```rr
# file: apps/Me/app.rr
app(Notifications.Person) Me
  Menu
    MySettings

# file: sections/settings.rr
## Your configuration
@title("Settings")
section MySettings

# file: contexts/Notifications/settings.rr
actor Person
  id uuid
  quiet bool

  @mcp("Turn the person's quiet hours on or off")
  command(self) SetQuiet(isQuiet bool)
    quietSet(isQuiet: isQuiet)

  event quietSet(isQuiet bool)
    quiet = isQuiet

@title("Notifications") @icon(bell)
screen NotificationSettings in MySettings(order: 60)
  Form(Person.SetQuiet)
```

- A shared section, in `src/sections/`, has no parameters. A context's own may have them and read the record its title names: `@title("{name}") section AgentPage(agentId Agent.Id) reads Agent.Card`. Mark it `@exported`, and another context joins it through its ACL (see [contexts](contexts-and-acl.md#screens-across-contexts)).
- A member has the section's parameters and an order of its own; its address, places and tests stay its own, so moving a screen into a section changes no test. A tab whose screen the caller may run nothing of is not shown.
- The section is a **primitive** its members go into — the standard `SectionTabs` (the title, the members as tabs, then the member), or a project's own: `primitive SideNav(collapsible bool = false) binds(section)` and `section MySettings = SideNav(collapsible: true)`. How it looks in a given situation — many members, a narrow window, a phone — is the primitive's.
- A menu item, a `Link` and `onOpen:` may name a section: it opens the first member the caller sees.
- **`EmbedScreen(Screen)`** shows another screen in place, with its own data, live updates and places, without its title.
- **`More`** holds a toolbar's, a card's or a row's secondary actions behind "⋯": the model says which actions are secondary.

## The automatic interface

- **Omitted parts fill themselves:** a `Table` without `Columns` shows every row field and filters by every argument not passed; a `Form` without children asks for every input; a field without a primitive gets its type's default.
- **`@auto app(…) Name`** with no layout builds the whole app: a screen per list or page query, a card per value query with an identifier parameter and the commands of that type on it, the actor's commands on a profile, rows that open cards. `reasonr explain` lists the commands it found no place for, and `reasonr ui eject Name` prints the layout it built, a start for your own.

## Places for tests

A **place** is a layout node bound to a query or command: `Dispatch.RidePage:Ride.Cancel`; a command a primitive calls is a place too, `Dispatch.Board:Ride.Board.move`. `reasonrd test --driver web` runs the acceptance tests' steps through the places in a browser, walking to each from the app's start — the menu, a link, a row, a section's tab, the "⋯" that holds an action — and `--coverage ui` lists the places and the transitions no test uses. The runtime labels a place's elements (`data-rr` on the web) for the test driver; a primitive's implementation puts the label it gets on its elements.

## How the engine runs it

The engine builds an interface program from the model (`reasonr build --dump-ui`): apps, screens, nodes, places and the types of their data. The web runtime (React) draws it with the catalog's implementations, reads the data through the app's API, submits commands, follows `live` queries and shows notifications. An app's API answers only the queries and commands its screens bind. [The web interface](../05-modules/README.md) covers the runtime, the catalogs and the themes.

## Why

- [Screens from primitives, not pixels](../07-why/interface.md#screens-from-primitives-not-pixels): a product engineer assembles, a UI developer draws.
- [Binding by name and type](../07-why/interface.md#binding-by-name-and-type): no glue code between a screen and its data.

## In the guide

For product engineers, by task: [1.9. The first screen](../08-guide/1-one-thing/9-the-first-screen.md), [5.1. An app per audience](../08-guide/5-interface/1-apps.md), [5.2. A screen](../08-guide/5-interface/2-screens.md).
