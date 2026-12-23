# Primitives

A **primitive** is a ready block of a screen: a display pattern ("a page of rows with filters") or a control ("pick an entity by typing"). Its declaration in the model says what it binds to, what it can be configured with, its parts and its events; its implementation on each platform (React on the web) decides how it looks. Screens use the [standard catalog](catalog.md), and when a feature needs a block the catalog lacks, the product engineer declares a new primitive and orders its implementation. RFC [§22.7](../06-specification/rfc/22-interface-ui.md#227-primitives), [§22.8](../06-specification/rfc/22-interface-ui.md#228-the-standard-catalog).

```rr
role dispatcher

value RideView
  pickupLat float
  pickupLon float
  driverLat float?
  driverLon float?

## The ride on a map: the pickup and the driver coming to it
primitive RideMap(follow bool = true)
  binds(RideView)

## A rating from one to five stars
primitive Stars
  binds(field int)

aggregate Ride
  id uuid
  pickupLat float
  pickupLon float
  stars int

  query(dispatcher) View(rideId Ride.Id) RideView
    let r = [rideId]
    return RideView(pickupLat: r?.pickupLat ?? 0, pickupLon: r?.pickupLon ?? 0)

  query(dispatcher) Rating(rideId Ride.Id) RideRating
    return RideRating(stars: [rideId]?.stars ?? 0)

value RideRating
  stars int

@title("Ride")
screen RideOnMap(rideId Ride.Id)
  RideMap(Ride.View, follow: false)
  Card(Ride.Rating)
    stars(Stars)
```

## A declaration

| Question | Declared by |
|---|---|
| What does it bind to? | `binds(…)` |
| What can be configured? | parameters in parentheses, as a command's, with defaults |
| What is it made of? | `children(…)`, `part Name(…)` |
| What can the user do? | `event name(parameters)` |

### Bindings

| `binds` | Fits | Catalog examples |
|---|---|---|
| `page<Row>`, `list<R>`, `V` | a query with that result | `Table`, `List`, `Card` |
| `command` | a command: a form or a button | `Form`, `Edit`, `Confirm`, `Button` |
| `field T` | a field of the data: display | `Text`, `Tag`, `StateBadge` |
| `input T` | a parameter: input | `Select`, `EntityPicker` |
| `screen` | a screen: a transition | `Link` |
| none | a layout | `Toolbar`, `Row` |

`T` is a type or a type variable, and `A | B` either. **Type variables** (`Table<Row>`, `Card<V value>`, `EntityPicker<R, K>`) are blanks the compiler fills by the primitive's place; the screen never writes them. A constraint after the variable (`id`, `enum`, `value`) narrows it. Type variables and `|` exist only in primitive declarations: business code has no generics.

A primitive made for one type of the model names it, as `RideMap` names `RideView`: it reads the type's fields, fits only a query returning it, and its implementation gets that type.

### Parameters

Besides the binding, a primitive takes parameters, passed by name in the layout:

| Parameter's type | Passed |
|---|---|
| `int`, `string`, `bool`, an enumeration | a value: `Table(size: 50)` |
| `list<R>`, `page<R>`, `V` | a query with that result |
| `name(params) list<R>` | a query the primitive calls with its own values: `search: Customer.FindByPhone(phoneNumber: text)` |
| `field<R>`, `field<R, K>` | the name of a row's field: `label: phone` |
| `screen` | a screen |

`= auto` lets the compiler choose when exactly one choice fits. A parameter named `key` or `ref` reaches React as `keyOf` or `refOf`, because React keeps those names.

### Parts and children

`part Name(what)` declares a zone of the primitive and what names inside it mean; `children(what)` does it for the lines right under it:

| `what` | A name inside is | Examples |
|---|---|---|
| a type variable | a field of that type; repeated per row for a page's rows | `Columns`, `RowActions` of `Table`; the children of `Card` |
| `params` | an argument of the bound query not passed | `Filters` of `Table` |
| `inputs` | an input of the bound command, in a `Section`, `Row` or `Stack` among them too | the children of `Form`, `Edit` |
| `screens` | a screen, a navigation item | the children of `Menu`, `Tabs` |
| nothing | primitives only | `Actions` of `Card`, `Toolbar` |

So `status` in `Columns` is the row's field and in `Filters` the query's argument. An omitted part that binds data fills itself: every argument, field or input.

### Events

`event open(row Row)`, `event picked(point GeoPoint)`. A layout handles one with `on<Event>: Screen`. A command primitive's `done` carries the form's values.

## Whose primitive

- **A context's own:** a primitive that names a context's type is declared in that context (`contexts/Booking/primitives/`), its full name `Booking.RideMap`; only that context's screens see it, by its short name first.
- **Shared:** a primitive in `src/primitives/` serves every context and names no context's type (E1425): it binds a type variable or basic types.
- **A module's:** a module adds primitives with their implementations.

A screen, an app or an own primitive named like a catalog primitive is an error; a model type may share a primitive's name.

## Defaults

`default(Type, Primitive(params))` sets the primitive a type gets where a layout names none, in an app, a context or `src/primitives/`. A type has two: one to display (`binds(field …)`) and one to input (`binds(input …)`), chosen by place. A constraint (`enum`, `value`, `id`) or `set<enum>` may stand for the type. The catalog's defaults are at the end of [the catalog](catalog.md#default-primitives-display).

**An identifier needs a picker** to be input: nobody types an identifier.

```rr skip
default(Customer.Id, EntityPicker(search: Customer.FindByPhone(phoneNumber: text), label: phone))
```

The compiler infers the picker's blanks: `K` from the input's type, `R` from the search's rows, `key` as the only field of type `K`, `label` as the first string field.

## Implementing a primitive

`reasonr build --ui-types` writes the TypeScript props of every primitive a model uses, its own and the catalog's, with the model's types in them; a UI developer implements each as a React component of a **catalog**, a design system's set of implementations. There is no model in an implementation: the runtime has resolved the bindings.

```tsx
// web: from primitive EntityPicker
export interface EntityPickerProps<R, K> {
  value: K[];                          // the chosen ones; at most one for an input K
  multiple: boolean;                   // K or set<K>
  onChange(value: K[]): void;
  search(text: string): Promise<R[]>;  // the runtime calls the bound query
  keyOf(row: R): K;
  label(row: R): string;
  rr: RR;                              // the labels for the web test driver
}
```

A catalog that hides some of a primitive's children behind a control — a "⋯" menu, a collapsed group, a wizard's later steps — puts `rr.holds(items)` on the control, and the test driver presses it to reach a label it holds. A primitive's control that calls a command parameter carries `rr.calls(param, row, values)`: a thumb up passes `{score: 1}`. `reasonr-ui test` checks every implementation's test for what a UI test could not reach: a label hidden by `display` or `visibility` with no shown holder, a submit disabled while the primitive is not busy.

Until a primitive is implemented, the layout compiles and the runtime draws the automatic interface in its place, as a fake stands for an external system until its integration is ready. [The web interface](../05-modules/README.md) covers the catalogs, `reasonr-ui`, the themes and testing an implementation.

## Why

- [Primitives, not a UI language](../07-why/interface.md#screens-from-primitives-not-pixels): what is missing is a new primitive, never a new construct.

## In the guide

For product engineers, by task: [5.4. When the block you need does not exist](../08-guide/5-interface/4-ordering-a-primitive.md).
