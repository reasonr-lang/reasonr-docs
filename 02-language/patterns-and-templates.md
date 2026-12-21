# Patterns and page templates

Primitives are the component library: the smallest units of a screen. Two levels stand above them. A **pattern** is a named fragment of layout with parameters — a searchable table that opens a card, a pair of tabs — used as one layout line. A **page template** makes a whole screen from a query, with **slots** the screen fills. Both are expanded by the compiler where they are used: the checks, the screens' descriptions and the runtimes see primitives only, so the web and the phones render a pattern's screen exactly as if its lines were written there.

```rr
role admin

aggregate Rider
  id uuid
  name string

  index byName(name)

  @mcp("Riders by name")
  query(admin) Find(text string, pageReq PageRequest) page<RiderRow>
    return [Rider]
      .where(name == text)
      .page(pageReq)
      .select(RiderRow(riderId: id, name: name))

  @mcp("A rider")
  query(admin) Card(riderId Rider.Id) RiderRow
    return RiderRow(riderId: riderId, name: [riderId]?.name ?? "")

value RiderRow
  riderId Rider.Id
  name string

## A list to search that opens a card
pattern SearchList(find query, open screen)
  Section
    Table(find, onOpen: open)
      Columns
        name

@title("Riders")
screen Riders
  SearchList(Rider.Find, open: RiderPage)

@title("All riders")
screen AllRiders = ListPage(Rider.Find, card: RiderPage)
  slot Columns
    name
  slot Filters
    text

@title("Rider")
screen RiderPage(riderId Rider.Id) = CardPage(Rider.Card)
  slot Fields
    name

@title("Office") @language(en)
app(admin) Office
  Menu
    Riders
    AllRiders
```

## Patterns

`pattern Name(param kind, …)` holds layout lines — primitives, fields, parts, other patterns — and is used as a layout line: `SearchList(Rider.Find, open: RiderPage)`. The first argument may go without its name, the others by name; each parameter is of a **kind**:

| Kind | An argument | Used in the pattern as |
|---|---|---|
| `query` | `Type.Query` | a node's binding: `Table(find)` |
| `command` | `Type.Command`, `[target].Command` | a node's binding: `Edit(change)` |
| `screen` | a screen's name | `onOpen: open`, a line of its own: `open(label: "Open")` |
| `field` | a field's name | a field line |
| `text` | `"…"` | `label: title` |
| `value` | any value | a property's value |

`kind?` is optional: when a use leaves it out, the lines, properties and arguments that use it go. A pattern may use other patterns, but not itself (E0718); a pattern no screen uses is W1305. A pattern lies beside the screens of its bounded context, or in `primitives/` for every context; `@hint` above its use goes to its first line.

## Page templates

`template Name(param kind, …)` is a pattern for a whole screen: `screen Riders = ListPage(Rider.Find, card: RiderPage)`. Its lines may hold `slot Name` with the lines it shows by default; the screen's lines are the slots it fills, `slot Columns` with the lines under it. A line of the template that holds only slots goes when they stay empty, so an `Actions` part with nothing in it is not drawn. A tenant's `extend Riders.Columns` adds to a slot the screen fills.

The standard library has five:

| Template | Makes | Its slots |
|---|---|---|
| `ListPage(rows query, card screen?)` | an action bar and a table of the rows, a click opening the row's card | `Toolbar`, `Filters`, `Columns`, `RowActions` |
| `CardPage(data query)` | a card of a record, live, its actions, what follows below it | `Fields`, `Actions`, `Below` |
| `MasterDetail(rows query, data query, open screen)` | a table beside the card of the row opened: the screen itself again with the row's id, an optional parameter its card's query reads | `Filters`, `Columns`, `Fields`, `Actions` |
| `Wizard(run command)` | a command's inputs in steps, a `Section` each, Back and Next between them, the last one submits | `Steps` |
| `Dashboard` | a row of figures over the charts | `Tiles`, `Charts` |

They were chosen by counting the pilot's 123 screens: 41 are a card with its fields and actions, 31 a table with its filters and columns.

A list beside its card is one screen: the card reads the screen's optional parameter, and opening a row opens the screen again with the row's id; until then the card waits, empty. A wizard's steps are the sections of its form, each holding its inputs — a form without steps shows the same sections one under another:

```rr
role admin

aggregate Rider
  id uuid
  name string
  phone string

  index byName(name)

  @mcp("Riders by name")
  query(admin) Find(text string, pageReq PageRequest) page<RiderRow>
    return [Rider]
      .where(name == text)
      .page(pageReq)
      .select(RiderRow(riderId: id, name: name))

  @mcp("A rider")
  query(admin) Card(riderId Rider.Id) RiderRow
    let r = [riderId]
    return RiderRow(riderId: riderId, name: r?.name ?? "")

  @create
  @mcp("Adds a rider")
  @title("Add a rider")
  command(admin) Add(riderName string, riderPhone string)
    added(newName: riderName, newPhone: riderPhone)

  event added(newName string, newPhone string)
    name = newName
    phone = newPhone

value RiderRow
  riderId Rider.Id
  name string

screen Riders(riderId Rider.Id?) = MasterDetail(Rider.Find, data: Rider.Card, open: Riders)
  slot Columns
    name

screen AddRider = Wizard(Rider.Add)
  slot Steps
    Section(label: "Who")
      riderName
    Section(label: "How to reach")
      riderPhone

@title("Office") @language(en)
app(admin) Office
  Menu
    Riders
    AddRider
```

## Errors

- E0717: a use of a pattern or a template — a parameter missing, unknown or of the wrong kind; a template used as a line, a pattern as a screen.
- E0718: a pattern that uses itself, directly or through another.
- E0719: a slot the template does not have, or a slot outside a template; a screen made by a template holds only its slots.
- W1305: a pattern or a template no screen uses.

## How to check it

**Ask the agent:** "Make the riders' list a `ListPage` and show me the screen." Then open it: it looks as before.

**In the terminal:** `reasonr build --dump-ui src` shows the screens expanded — primitives only, no pattern; a screen rewritten with a pattern gives the same description as before, so its tests do not change. In the editor, the hover on a pattern's use shows its lines.

## In the guide

- [Screens](../08-guide/5-interface/2-screens.md): the layout lines a pattern is made of.
