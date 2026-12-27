## 22. Interface (UI)

### 22.1. The idea and the levels

The product engineer assembles the interface from **primitives** — display patterns ("a table with filters and pagination") and controls ("a multiselect with autocomplete"). UI developers build primitives: a primitive's interface is declared in the model, its implementation lives on the platform (TypeScript + React, React Native, Swift, Kotlin). The implementation decides how a primitive looks; the model decides which primitives are on a screen and which queries and commands they are bound to.

| Notion | What it is |
|---|---|
| **App** (`app`) | A frontend: who signs in, the menu, screens. Any number of apps over one model: passenger, driver, admin, corporate customer portal |
| **Screen** (`screen`) | A layout: a tree of primitives bound to queries, commands and their fields |
| **Primitive** (`primitive`) | A ready screen block: what it binds to, its parameters, parts and events |

Three levels, one mechanism:

| Level | What the product engineer writes | What for |
|---|---|---|
| Automatic UI | `@auto app …` or omitted layout parts — the engine completes them by types (§22.9) | A quick start, trying a feature, a rarely used admin app |
| Layout from primitives | The screens of this section | The main way |
| Own primitive | Nothing: a UI developer builds a primitive for the case, and the layout uses it like any other | What cannot be assembled from ready primitives |

If a primitive is missing, the product engineer **orders** it: writes the declaration (§22.7) or asks a UI developer to. Until the implementation is ready, the layout compiles and the automatic UI is drawn in its place — as an external system runs on a fake until the integration is ready.

A layout has no styles, sizes, loops or arbitrary expressions: only primitives, bindings, labels, display conditions and transitions. Texts and their translations — §22.11. Whatever is missing is a new primitive, not a new language construct.

### 22.2. App

```rr fragment
@title("Admin") @language(en) @platforms(web)
app(Staff, admin, support) Admin
  default(Customer.Id, EntityPicker(search: Customer.FindByPhone(phoneNumber: text)))
  Menu
    AdminOrders
    NewDriver
    AdminProfile
```

- The parentheses say who signs in, like command access (§19): roles, an actor type. The actor type sets `me` in the app's screens; an actor may have roles too, so `app(Staff, admin, support)` admits staff and callers with roles `admin` and `support`. `@title("…")` above the app is its title.
- `language` is the base language: the app's layout strings are written in it (§22.11); `en` by default.
- `platforms` are the app's platforms (`web`, `mobile`, `desktop` — the web runtime in the desktop shell); `web` by default. At build time the engine checks that every primitive of the app is implemented on each of its platforms.
- `default(Type, Primitive(…))` is the default primitive for a type in this app. Top-level `default` declarations (in `primitives/` or a bounded context, §23) apply in every app of the project; the standard ones are in the catalog (§22.8).
- Next comes the layout of the app root, usually the menu. A screen belongs to every app from which it can be reached (menu, transitions, embedding).

### 22.3. Screen

The example is the taxi admin app: an "Orders" section with a list, a card, editing and creating an order, and a "Profile" section with the staff member's data and an email change. The taxi models (§25) need additions for it:

```rr from=compiler:examples/taxi/src/contexts/Ordering/staff.rr
# taxi/contexts/Ordering/staff.rr

## A staff member
actor Staff
  id uuid
  name string
  @sensitive email string?

  ## Hire a staff member
  @mcp("Hire a staff member")
  command(admin) Hire(staffName string)
    if [id]
      alreadyHired()
      return
    hired(staffName: staffName)

  ## Change the email
  @mcp("Change the email")
  command(self) ChangeEmail(@sensitive newEmail string)
    emailChanged(newEmail: newEmail)

  event hired(staffName string)
    name = staffName

  event emailChanged(@sensitive newEmail string?)
    email = newEmail

  error alreadyHired
  error notStaff

  ## My profile
  @mcp("My profile")
  query(Staff) Profile() StaffProfile
    let s = [me]
    if s == none
      notStaff()
      return
    return StaffProfile(name: s.name, email: s.email)
```

The additions to the taxi models are in their files (§25.1–25.3):

```rr skip
# Taxi model additions for the admin app (in full in §25.1–25.3)

# taxi/contexts/Ordering/order.rr — additions

  index byStatus(status, desc(placedAt))

  ## Change the route and class while no driver is found
  command(admin, support) Edit(orderRoute Route, requestedClass CarClass)
    if status != searching
      cannotEdit(currentStatus: status)
      return
    let perKm = perKmRate(requestedClass: requestedClass)
    edited(
      orderRoute: orderRoute,
      requestedClass: requestedClass,
      orderPrice: Money(amount: 100 + perKm * decimal(orderRoute.distanceKm), currency: rub),
    )
    writeMart()

  event edited(orderRoute Route, requestedClass CarClass, orderPrice Money)
    route = orderRoute
    carClass = requestedClass
    price = orderPrice

  error cannotEdit(currentStatus OrderStatus)

  ## Orders by status, newest first
  query(admin, support) List(wanted OrderStatus = searching, pageReq PageRequest) page<OrderRow>
    return [Order]
      .where(status == wanted)
      .sort(desc(placedAt))
      .page(pageReq)
      .select(OrderRow(orderId: id, status: status, price: price, placedAt: placedAt))

  ## The whole order
  query(admin, support) Details(orderId Order.Id) OrderDetails
    let o = [orderId]
    if o == none
      orderNotFound()
      return
    return OrderDetails(
      orderId: orderId,
      status: o.status,
      orderRoute: o.route,
      requestedClass: o.carClass,
      price: o.price,
      placedAt: o.placedAt,
      driverName: o.driverName,
    )

  ## Cancelling an order by the customer, support or an administrator
  command(customer, support, admin) Cancel(reason string)

# taxi/contexts/Ordering/customer.rr — staff also place an order for a customer

  command(self, admin, support) OrderTaxi(orderId Order.Id, orderRoute Route, requestedClass CarClass)

  ## Find a customer by phone
  query(admin, support) FindByPhone(@sensitive phoneNumber string) list<CustomerRow>
    return [Customer]
      .where(phone == phoneNumber)
      .limit(10)
      .select(CustomerRow(customerId: id, phone: phone))

# taxi/contexts/Ordering/types.rr — additions

value StaffProfile
  name string
  email string?

## Fields are named like the parameters of Order.Edit, so the edit form fills itself
value OrderDetails
  orderId Order.Id
  status OrderStatus
  orderRoute Route
  requestedClass CarClass
  price Money
  placedAt timestamp
  driverName string?

value CustomerRow
  customerId Customer.Id
  phone string?
```

The admin app itself. The app lives in its own directory `apps/Admin/`, its screens in the bounded context, next to the model (§23):

```rr from=compiler:examples/taxi/src/apps/Admin/app.rr
# taxi/apps/Admin/app.rr

@title("Admin") @language(en) @platforms(web)
app(Staff, admin, support) Admin
  default(Customer.Id, EntityPicker(search: Customer.FindByPhone(phoneNumber: text)))
  Menu
    AdminOrders
    NewDriver
    AdminProfile
```

```rr from=compiler:examples/taxi/src/contexts/Ordering/admin.rr
# taxi/contexts/Ordering/admin.rr
# Admin app screens (apps/Admin)

@title("Orders")
screen AdminOrders
  Toolbar
    Link(AdminNewOrder)
  Table(Order.List, onOpen: AdminOrder)          # no Filters written: the wanted filter is automatic
    Columns
      placedAt
      status
      price
    RowActions
      Confirm(Order.Cancel, visible: status in [searching, offered, assigned])  # the target is the row's orderId # AdminOrder(orderId) ← the row

@title("Order")
screen AdminOrder(orderId Order.Id)
  Card(Order.Details)                            # orderId ← the screen parameter
    status
    price
    orderRoute
    requestedClass
    placedAt
    driverName
    Actions
      Edit(Order.Edit, label: "Edit", visible: status == searching)                              # orderRoute, requestedClass ← card fields
      Confirm(Order.Cancel, label: "Cancel", visible: status in [searching, offered, assigned])  # reason is a confirmation field

@title("New order")
screen AdminNewOrder
  Form(Customer.OrderTaxi(orderId: new), onDone: AdminOrder)  # the customer target is a form field, the app's EntityPicker # AdminOrder(orderId) ← the form values

@title("Profile")
screen AdminProfile
  Card(Staff.Profile)
    Actions
      Edit(Staff.ChangeEmail(newEmail: email), label: "Change email")  # the names differ, so the link is explicit
```

Acceptance tests of the new commands and queries are like any model's; `--driver web` runs the same tests through the UI (§27.3):

```rr from=compiler:examples/taxi/src/contexts/Ordering/admin.test.rr
# taxi/contexts/Ordering/admin.test.rr

let adminRide = Route(from: GeoPoint(lat: 55.75, lon: 37.62), to: GeoPoint(lat: 55.8, lon: 37.6), distanceKm: 10)

test "Staff change the route and class of an order being matched"
  let c1 = new Customer.Id
  let o1 = new Order.Id
  given
    [c1].SignUp(phoneNumber: "+79990000010").as(c1)
    [c1].OrderTaxi(orderId: o1, orderRoute: adminRide, requestedClass: economy).as(c1)
  when
    [o1].Edit(orderRoute: adminRide, requestedClass: comfort).as(support)
  then
    Order.Details(orderId: o1).as(support).matches(status: searching, requestedClass: comfort)

test "An order with an assigned driver does not change"
  let c1 = new Customer.Id
  let d1 = new Driver.Id
  let o1 = new Order.Id
  given
    [c1].SignUp(phoneNumber: "+79990000011").as(c1)
    [d1].Register(driverName: "John", driverCar: Car(plate: "B002BB77", model: "Kia Rio", carClass: economy)).as(admin)
    [d1].GoOnline().as(d1)
    [c1].OrderTaxi(orderId: o1, orderRoute: adminRide, requestedClass: economy).as(c1)
    [Trip.Id(o1)].DriverFound(driverId: d1).as(matching)
    [d1].Accept().as(d1)
  when
    [o1].Edit(orderRoute: adminRide, requestedClass: comfort).as(admin)
  then
    error(cannotEdit(currentStatus: assigned))

test "Staff place an order for a customer"
  let c1 = new Customer.Id
  let o1 = new Order.Id
  given
    [c1].SignUp(phoneNumber: "+79990000012").as(c1)
  when
    [c1].OrderTaxi(orderId: o1, orderRoute: adminRide, requestedClass: economy).as(admin)
  then
    Order.Details(orderId: o1).as(admin).matches(status: searching, requestedClass: economy)

test "An administrator cancels an order"
  let c1 = new Customer.Id
  let o1 = new Order.Id
  given
    [c1].SignUp(phoneNumber: "+79990000013").as(c1)
    [c1].OrderTaxi(orderId: o1, orderRoute: adminRide, requestedClass: economy).as(c1)
  when
    [o1].Cancel(reason: "at the customer's request").as(admin)
  then
    Order.Details(orderId: o1).as(admin).matches(status: cancelled)

test "A customer cannot look up other customers by phone"
  let c1 = new Customer.Id
  given
    [c1].SignUp(phoneNumber: "+79990000014").as(c1)
  when
    Customer.FindByPhone(phoneNumber: "+79990000014").as(c1)
  then
    error(forbidden)

test "A staff member changes their email"
  let s1 = new Staff.Id
  given
    [s1].Hire(staffName: "Anna").as(admin)
  when
    [s1].ChangeEmail(newEmail: "anna@taxi.example").as(s1)
  then
    Staff.Profile().as(s1).matches(name: "Anna", email: "anna@taxi.example")
```

A layout line is one of four:

| Line | What it is | Example |
|---|---|---|
| `Primitive[(binding, properties)]` | A primitive. The binding, the first argument, is a query (`Type.Query(arguments)`), a command (`Type.Command(arguments)` or `[target].Command(arguments)`), a screen (`Screen(arguments)`) or nothing — a layout | `Table(Order.List)`, `Edit(Order.Edit, visible: status == searching)`, `Link(AdminNewOrder)`, `Toolbar` |
| `name[(Primitive(parameters), properties)]` | A field — lowercase, like a field declaration `phone string?`: in data it shows the field, in a form it inputs the parameter. Without a primitive — the default primitive for the type | `price`, `customer(EntityPicker(search: Customer.FindByPhone(phoneNumber: text)))` |
| `Part` | A part of a primitive that holds the children (§22.7) | `Columns`, `Actions` |

The properties of a node are named arguments in its parentheses:

| Property | What |
|---|---|
| `label: "text"` | The node label in the app's base language; without it, the label comes from the model texts (§22.11) |
| `visible: condition` | The display condition |
| `on<Event>: Screen(arguments)`, `on<Event>: back` | A transition on a primitive event (§22.5): `onOpen: AdminOrder`, `onDone: back` |
| the primitive's parameters | As declared (§22.7): `Table(Order.List, size: 50)` |

A capitalized name is a primitive, a part or a screen: names are globally unique. A screen without a binding inside another screen is **embedding**: its layout is inlined, its parameters are taken by the rules of §22.4. To go to a screen — `Link(Screen)` or `onEvent: Screen`.

### 22.4. Binding

A screen is a hierarchy of **scopes**: screen parameters and `me` → data of the primitive's query → a table or list row → a command form. An inner scope sees everything the outer ones see. Hence the implicit filling rules — the compiler checks them, and `reasonr explain Admin.AdminOrder` shows where each argument comes from:

1. **A query or command argument** — by name:
   1. given explicitly in the binding — an expression (`newEmail: email`, `orderId: new`);
   2. otherwise the same-named value of the nearest scope: a row field, a data field, a screen parameter; another type is an error;
   3. otherwise — **input**: for a query, a filter or a search form; for a command, a form field. A `PageRequest` parameter is filled by the primitive (pagination).
2. **The target of command** `X` — by type: an explicit `[expression]` over constants, the screen's parameters and `me` (the server computes it from the parameters the client sends along: `[Policy.Id("policy")].SetCap` acts on that record, `[WeekPlan.Id(WeekKey(seller: seller, monday: monday))].Set` on the week of the screen, whatever target the client sends); otherwise the only value of type `X.Id` in the nearest scope that has one; otherwise `me` if `X` is the app's actor type — or one caller with it: an app the user enters as the actors of several bounded contexts (`app(Auth.User, Crm.Staff, Organization.Staff)`, each `actor Staff = Auth.User`) has one identifier, so a command on oneself takes `me`, and on a context's screen a layout reads `me` as that context's actor; a role that enters too has no `me`, and a place whose target is `me` is not its; otherwise a form field named after the type in lowercase (`customer`) with the default primitive for `X.Id`. Two `X.Id` values in one scope are an error with the fix "set the target explicitly".
3. **Fixed and editable.** Values from screen parameters, `me` and `new` are fixed: the form does not show them. Values from data (card fields, a row) are initial values of form fields and can be changed. So the `Edit(Order.Edit)` form opens with the current route and class.
4. **Names match through a value object.** A command parameter cannot share a name with a field of its entity (E0103), so the fields of the query's value object are named like the command parameters (`OrderDetails.orderRoute` — `Order.Edit(orderRoute)`). If the names differ — an explicit link `(newEmail: email)`.
5. **Ambiguity** — two same-named values in one scope — is an error with the fix "bind explicitly".
6. **After a command** the screen data is reread; the runtime shows the command's notifications and errors, and an `invalidArgument` error next to the field by `path` (§31.3).

Everything that comes from the client is user input, fixed values included: the command checks access and rules as on any call (§19).

### 22.5. Events and transitions

An event is declared on a primitive (§22.7) and carries data: `open` of a table — the row, `done` of a form — the form values. The property `onEvent: Screen` opens the screen; its parameters are taken by name — from the event data, then from the scopes (§22.4): `onOpen: AdminOrder` on the order table takes the row's `orderId`. `onEvent: back` returns to the previous screen.

Showing errors and notifications, rereading data and pagination are not events: the primitive and the runtime do them.

### 22.6. Access

1. **The app:** `app(Staff, admin, support)` — who signs in.
2. **A node bound to a query or command** is visible only if the caller has access to the method. Access comes from the model and is not repeated in the layout: the `NewDriver` screen with `Driver.Register` (`command(admin)`) is seen only by a staff member with role `admin`. A screen on which the caller sees nothing disappears from the menu and transitions.
   For a configurable actor (plan 0029) access includes the permission: a node whose method its roles do not grant is hidden, and so is a menu entry to a screen with no permitted query.
3. **`if`** is a display condition over the scope data. It is a display hint: the command checks the state itself anyway.
   A command with `@when` (§15.1) needs no condition: a node of the command is hidden when the record it shows, a card or a table row, has the machine's field in a state the guard does not list. A record without that field shows the node, and the command checks the state.
4. **An app's API** consists only of the operations of its screens (§31.4): the admin app cannot call a method that is not on its screens.
5. The compiler warns about a node that no one admitted to the app can access and about a screen that cannot be reached.

### 22.7. Primitives

A primitive declaration is written by a UI developer or by the product engineer who orders it. It answers four questions:

| Question | In the declaration |
|---|---|
| What the primitive binds to | `binds` |
| What can be configured | parameters in parentheses, as for a command |
| Which parts it consists of | `children` and `part` |
| What the user can do | `event` |

```rr fragment
## Table: a page of query results with filters and pagination
primitive Table<Row>(size int = 20)
  binds(page<Row>)                 # a query that returns page<Row>
  part Filters(params)             # query arguments not passed
  part Columns(Row)                # row fields
  part RowActions(Row)             # primitives in every row
  event open(row Row)              # a click on a row

## Card: a query result as "field — value"
primitive Card<V value>
  binds(V)                         # a query that returns the value object V
  children(V)
  part Actions

## A button that opens a command form in a dialog
primitive Edit
  binds(command)
  children(inputs)
  event done

## Choosing entities with autocomplete
primitive EntityPicker<R, K>(
  search(text string) list<R>,     # the candidates query; the primitive passes the typed text to it
  key field<R, K> = auto,          # the row field that names the entity, its identifier or a code — it goes to the form
  label field<R> = auto,           # the row field the user sees
)
  binds(input K | set<K>)          # input of one identifier or several
```

**Type variables** `<R, K>` are blanks the compiler fills by the place in the layout; the product engineer does not write them. After the name may come a constraint, like a type after a field name: `id` — an identifier, `enum` — an enumeration, `value` — a value object; without a constraint — any type. Type variables exist only in primitive declarations: business code has no generics.

**The binding** (`binds`) is what a primitive is put on in a layout:

| Form | What fits | Primitives |
|---|---|---|
| `binds(page<Row>)`, `binds(list<R>)`, `binds(V)` | A query with such a result: a bare type in `binds` is always a query result | `Table`, `List`, `Card` |
| `binds(command)` | A command: a form or a button | `Form`, `Edit`, `Confirm`, `Button` |
| `binds(field T)` | A data field — display | `Text`, `Tag`, `RouteMap` |
| `binds(input T)` | A command or query parameter — input | `Select`, `EntityPicker` |
| `binds(screen)` | A screen — a transition | `Link` |
| *(none)* | A layout | `Toolbar`, `Row` |

`T` is a language type (`Money`, `string`) or a type variable; `A | B` is one of them. Type variants (`|`) exist only in primitive declarations.

A primitive made for one type of the model names it instead of a variable: `primitive RideMap binds(Trip)` draws a ride and reads its fields (its status, its car), so it fits only a query that returns `Trip`, and its implementation gets that type (`reasonr build --ui-types`: `data?: Trip` in `Booking.ts`). A type variable is for a primitive that does not read the fields itself (`Card`, `Table`).

**A primitive belongs to a bounded context or is shared.** A primitive that names a context's type is that context's own: it is declared in `contexts/<Context>/` (its `primitives/` folder by convention), its full name is `Booking.RideMap`, and only the context's screens see it — by its short name, before the shared ones. Another context may have a primitive of the same name, as it may have a type of the same name. A shared primitive (`primitives/`, §23) serves every context, so it names no context's type (E1425): it binds a type variable or basic types.

**Parameters** are what a primitive needs besides the binding. `EntityPicker` is bound to an input (what we choose), and its `search` parameter says where to look for candidates. Parameters are declared and passed as for a command; with a default they are optional, `= auto` means the compiler chooses if exactly one option fits.

| Parameter type | What is passed | Example |
|---|---|---|
| A simple type (`int`, `string`, `bool`, an enumeration) | A value | `Table(size: 50)` |
| `list<R>`, `page<R>`, `V` | A query with such a result — as in `binds` | |
| `name(parameters) list<R>` | A query the primitive passes its values to; the query arguments bind to them by name (§22.4) | `search: Customer.FindByPhone(phoneNumber: text)` |
| `field<R>`, `field<R, K>` | The name of a field of row `R` — any, or of type `K` | `label: phone` |
| `screen` | A screen | |
| `name(parameters) command` | A command the primitive calls for a row of its data with the values it passes (a board moving a card to a column); a primitive beside the menu calls it with no row (a presence beacon, at `/app/{app}/_app/{node}`). The target and the other arguments come from the row, the passed values by name, the screen parameters and constants — there is no form to enter them in; an argument the primitive cannot fill is an error (E0708). Optional only with `= none` | `move: Participation.Move` (for `move(to K) command`) |

**Parts.** A complex primitive consists of zones: a table has filters, columns and row actions. `part Name(what)` declares a part and what lowercase names inside it mean; `children(what)` does the same for children written right under the primitive:

| `binds` | A name inside the part is | Example |
|---|---|---|
| a type variable | a field of a value of that type; if it is a row of the bound page or list, the part repeats in every row | `Columns`, `RowActions` of `Table`; children of `Card` |
| `params` | an argument of the bound query not passed | `Filters` of `Table` |
| `inputs` | an input of a parameter of the bound command; a layout container among them (`Section`, `Row`, `Stack`) holds inputs too | children of `Form`, `Edit`, `Confirm` |
| `screens` | a screen — a navigation item | children of `Menu`, `Tabs` |
| *(none)* | primitives only | `Actions` of `Card`, `Toolbar` |

Primitives may go in any part. So `status` in `Columns` is the field `OrderRow.status`, while `status` in `Filters` would be a query argument: the part sets the meaning of a name.

An omitted part that binds data fills automatically: all arguments not passed, all fields, all inputs. The value fields are shown by the first part of the primitive that binds them (children before parts): `RowActions` after `Columns` binds the same row fields only as a scope. A part of primitives only (`Actions`, `RowActions`) without lines is empty.

**Events** — `event name(parameters)`: `event open(row Row)`, `event picked(point GeoPoint)`. The `done` event of a primitive with `binds(command)` carries the form values. In a layout, a transition is the property `on<Event>:` of the node (§22.5): `onOpen:`, `onDone:`.

**What the compiler infers and checks** — on the field `customer EntityPicker(search: Customer.FindByPhone(phoneNumber: text))` of the `AdminNewOrder` screen:

| Blank | From | Value |
|---|---|---|
| `K` | the type of input `customer` — the target of `Customer.OrderTaxi` | `Customer.Id` |
| `R` | the result of `FindByPhone` — `list<CustomerRow>` | `CustomerRow` |
| `key = auto` | the only field of `CustomerRow` of type `Customer.Id` | `customerId` |
| `label = auto` | the first string field of `CustomerRow` | `phone` |

A primitive's implementation gets each parameter as a prop of the same name, except `key` and `ref`, which React keeps for itself: they come as `keyOf` and `refOf`.

Errors: the result row has no field of type `K` ("set `key` or use another query"); `EntityPicker` is put on an input that is not an identifier; a query argument is neither passed nor bound to `text`.

**Implementation.** An interface for each platform is generated from the declaration; there is no model in it — the runtime has substituted everything:

```tsx
// web: from primitive EntityPicker
export interface EntityPickerProps<R, K> {
  value: K[];                          // the chosen ones; at most one for an input K
  multiple: boolean;                   // K or set<K>
  onChange(value: K[]): void;
  search(text: string): Promise<R[]>;  // the runtime calls FindByPhone(phoneNumber: text)
  key(row: R): K;                      // row => row.customerId
  label(row: R): string;               // row => row.phone
  rr: RR;                              // labels for UI tests (§22.10)
}
```

A command parameter comes as a function of the row (for a primitive bound to a list or a page) and the values it passes; it resolves to `true` when the command is accepted, and the runtime itself says why it is refused:

```tsx
// web: from primitive Kanban<Row, K enum>(column field<Row, K>, move(to K) command = none) binds(list<Row>)
move?: (row: Row, to: K) => Promise<boolean>;  // POST /app/{app}/{screen}/{node}?param=move
```

The look, the component library and changing it are inside the implementations. Implementations change one at a time, so some primitives may be on one library and some on another while the layout stays the same.

### 22.8. The standard catalog

The catalog is declared in the compiler (file `std/ui.rr`, implicitly part of every module) and implemented by the engine's UI developers; a module adds its own primitives. A model type may be named like a catalog primitive (`value Row`): a type and a primitive stand in different places of the code. A screen, an app or an own primitive named like a catalog one is an error.

| Group | Primitives |
|---|---|
| Navigation and layout | `Menu`, `Tabs` (`children(screens)`), `MenuGroup(collapsed)` (screens used about as often, inside `Menu`; a rare group starts collapsed), `Link` (`binds(screen)`), `Toolbar`, `Row`, `Stack`, `Section`. The web runtime's menu has a search over its items and the items the user pins, reordered by dragging and kept in the browser |
| Data | `Table<Row>` (`binds(page<Row>)`; `Filters`, `Columns`, `RowActions`, `open`; pages by number with the total, or a More button with `pages: false`; a column whose name is an order of the query's `@sorts` sorts by a click on its header, and `<name>Desc` is its reverse; an order named as no column is chosen among the filters), `List<Row>` (`binds(page<Row> \| list<Row>)`; children per row, `RowActions`, `open`), `Card<V value>` (`binds(V)`; children are fields, `Actions`) |
| Data over time | `Timeline<Row>` (`binds(page<Row> \| list<Row>)`; children per row, in time order, such as an aggregate's history), `Chart<Row>(label, amount)` (`binds(list<Row>)`; a bar per row) |
| Field display | `Text<T>`, `Tag<E enum>`, `DateTime` (`timestamp`), `Fields<V value>` (nested fields), `Items<T>` (`list<T> \| set<T>`), `StateBadge<E enum>` (a machine's state with a tone by its place), `Stepper<E enum>` (every state, the current one marked), `Countdown` (`timestamp`, ticking), `KpiTile<T>` (a large number), `Color` (`string`: a hex code with its swatch), `FileLink` (`file`), `Gallery` (`list<file>`) — `binds(field …)` |
| Commands | `Form` (on the screen; `steps: true` — a wizard, each of its sections a step with Back and Next, the last one submits), `Edit` (a button and a form in a dialog), `Confirm` (a button and a confirmation; parameters not passed go to the dialog), `Button` (all parameters set) — `binds(command)`, children `inputs`, event `done` |
| Input | `TextInput` (`string`, and `zone`, `Permission`, `Scope` written as text), `ZoneInput` (`zone`, chosen by name), `CountryInput` (`string`: an ISO 3166-1 alpha-2 code, chosen by name), `NumberInput` (`int \| bigint \| decimal \| float`), `Checkbox` (`bool`), `Select<E enum>`, `MultiSelect<E enum>` (`set<E>`), `DateInput`, `TimeInput`, `DateTimeInput`, `DurationInput`, `EntityPicker<R, K>` (an entity chosen by its identifier or another key, such as a code), `Group<V value>` (children are fields), `ListInput<T>` (`list<T> \| set<T>`), `FileInput` (`file`: uploads and passes the token), `FilesInput` (`list<file>`: several uploads, images as thumbnails), `PermissionTree` (`set<Permission>`: the model's permissions as a tree), `ScopeInput` (`set<Scope>`: the model's scopes a role may grant), `PhoneInput` (`string`), `ColorInput` (`string`: a hex code from a palette), `SuggestInput<R, K>(suggest, key, label)` (typed text with suggestions from a query or an external system's query) — `binds(input …)` |

Default primitives for types — `default(type, Primitive(parameters))`; instead of a type, a constraint (`enum`, `value`, `id`) or `set<enum>` may be written:

```rr fragment
default(string, Text)
default(string, TextInput)
default(enum, Tag)
default(enum, Select)
default(set<enum>, MultiSelect)
default(timestamp, DateTime)
default(timestamp, DateTimeInput)
default(value, Fields)
default(value, Group)
default(id, Text)
```

There are two for one type: display (`binds(field …)`) and input (`binds(input …)`) — the right one is chosen by place. An identifier input without its own `default` is an error: identifiers are not typed by hand, a picker primitive is needed:

```rr fragment
default(Customer.Id, EntityPicker(search: Customer.FindByPhone(phoneNumber: text)))
```

### 22.9. Automatic UI

**Omitted parts.** A bound primitive without children fills itself: `Table(Order.List)` — filters by the arguments not passed, columns by all row fields; `Form(Customer.OrderTaxi(orderId: new))` — fields by all inputs; a field without a primitive — the default primitive for the type.

**A whole app** — `@auto` above `app(Staff, admin, support) Admin`, without a layout:

1. The public queries and commands available to those admitted to the app are taken.
2. For each type with a page query or a list query without identifier parameters — a screen in the menu: a `Table` or `List` per such query, a `Card` per value query without identifier parameters (for example, a profile).
3. For each type `X` with a value query that has an `X.Id` parameter — a card screen with an `X.Id` parameter: a `Card` per such query, and in `Actions` an `Edit` or `Button` for each command of `X` whose target is that parameter.
4. Rows with an `X.Id` field open the card of `X` (`onOpen:`).
5. Commands whose target is `me` go to `Actions` of the profile screen; commands whose target or identifier parameter cannot be taken from a scope — a `Form` in the menu if the identifier has a `default`, otherwise the parameter gets `new` (creation).
6. A command with no place to go does not get into the app; `reasonr explain Admin` lists such commands.

`reasonr ui eject Admin` prints the layout `auto` builds — a convenient start for your own. In a project with parts (§23) the layout is split across files: the app — `apps/Admin/app.rr`, screens — in the bounded context of the type whose methods they are bound to (`contexts/Ordering/admin.rr`).

### 22.10. Places and labels for UI tests

A **place** is a layout node bound to a query or command: `Admin.AdminOrder:Order.Edit`; a second node with the same method on a screen is `#2`. A command parameter a primitive calls (a board's `move`, an answer's `rate`) is a place of its own, `Admin.Board:Deal.Board.move`, unless the primitive calls it on its own (`@background`). The compiler lists places and the app's **graph**: its transitions — a menu item, a link, a row opened, a section's tab, an embedded screen. The runner calls test steps through the UI by them (§27.3).

The runtime sets labels itself; a primitive implementation only puts the `rr` it gets on its elements: on the web — `data-rr`, on mobile — `testID` / accessibility id.

| Element | Label |
|---|---|
| Screen | `screen:Admin.AdminOrder` |
| Place (the node root) | `place:Admin.AdminOrder:Order.Edit` |
| Input | `input:Admin.AdminOrder:Order.Edit.orderRoute` |
| Command submit | `submit:Admin.AdminOrder:Order.Edit` |
| Query result, with the serialized value | `result:Admin.AdminOrder:Order.Details` |
| Result row | `item:Admin.AdminOrders:Order.List:<id>` |
| A link to a screen (a menu item, `Link`, a section's tab) | `link:Ordering.AdminOrder` |
| A primitive's control that calls its command, with the values it passes | `call:Admin.Board:Deal.Board.move:<id>` (`data-rr-values`) |
| A control that hides labels (a "⋯" menu, a closed group, a wizard's Next) | `data-rr-holds` — the labels it shows when pressed (`rr.holds`) |
| Notification, error | `notification:orderPlaced`, `error:cannotCancel` |

A catalog that hides some of its children behind a control gives that control `rr.holds(items)`, and the runner presses it on its way. The catalog's tests check that every label a primitive renders is shown or held by a shown control, and that no submit is disabled while the primitive is not busy (`expectReachable`, compiler plan 0067).

In development mode the engine checks that primitive implementations set every label.

### 22.11. Texts and languages

`##` is code documentation (`explain`, LSP hints); the user does not see it. Interface texts are set in two ways:

1. **A string in the layout** — a label in the app's base language (`@language(en)`): `@title("Admin")` of an app, `@title("Orders")` of a screen, `Edit(Order.Edit, label: "Edit")`.
2. **A `texts` block** — model texts and translations. The key is a path to a model name or a layout node:

```rr from=compiler:examples/taxi/src/contexts/Ordering/texts.en.rr
# taxi/contexts/Ordering/texts.en.rr
# Model texts in the apps' base language

texts en
  Order.Cancel "Cancel order"
  Order.cannotCancel "Cannot cancel an order with status {currentStatus}"
  Order.cannotEdit "Cannot change an order with status {currentStatus}"
  Order.driverOnTheWay "The driver is on the way"
  Order.orderPlaced "Order placed, price {price}"
  Order.LeaveTip "Leave a tip"
  Order.tipsDisabled "Tips are not available yet"
  Order.cannotTip "Tips come after the ride is paid, now {currentStatus}"
  OrderStatus.searching "Looking for a driver"
  OrderStatus.offered "Offered to a driver"
  OrderStatus.assigned "The driver is on the way"
  OrderStatus.completed "Ride completed"
  OrderStatus.paid "Paid"
  OrderStatus.unpaid "Not paid"
  OrderStatus.cancelled "Cancelled"
  OrderStatus.noDrivers "No drivers"
  OrderRow.placedAt "Placed"
  Customer.OrderTaxi.requestedClass "Class"
  Customer.OrderTaxi.orderRoute "Route"
```

```rr fragment
# A German translation — an example; the taxi has none
texts de
  Admin "Verwaltung"
  AdminOrders "Bestellungen"
  AdminOrder:Order.Edit "Bearbeiten"
  Order.Cancel "Bestellung stornieren"
  Order.cannotCancel "Eine Bestellung im Status {currentStatus} kann nicht storniert werden"
  OrderStatus.searching "Fahrer wird gesucht"
```

| Key | What it labels |
|---|---|
| `Type`, `Type.member`, `Type.Method.parameter`, `Enumeration.value` | A type, field, command, query, error, notification, parameter, enumeration value — wherever they are shown |
| `App`, `Screen` | The app title, the screen title |
| `Screen:binding` | A layout node: `AdminOrder:Order.Edit`, `AdminOrders:AdminNewOrder`; a node without a binding — `Screen:Primitive` (`AdminOrders:Toolbar`), a part — `Screen:Part`, a field line — `Screen:field`; a second node with the same key on a screen — `#2` |

A label in the user's language is looked up as: `texts` of that language → the layout string or `texts` of the base language → the name split into words (`placedAt` → "Placed at"). So the automatic UI works without texts too. Errors, notifications and events are looked up the same way, with their `@title` (§14) as the base-language text before the name in words (`noRates` → "No rates"), and the runtime has its own texts for the built-in errors: `forbidden`, `invalidArgument`, `wrongState`, `wrongTransition`, `unavailable`.

A text of an error, a notification or an event (and its `@title`) may hold an ICU argument: `{n, plural, =0 {…} one {# ride} other {# rides}}` by the language's plural rules (CLDR's categories, `#` the number, `offset:`), `{n, selectordinal, …}` by its ordinal rules, `{kind, select, car {…} other {…}}` by the value. `other` is required and a plural's parameter is a number; in code it is an error.

The runtime's own texts — signing in, the menu, the presets, the built-in errors — are the compiler's `std/runtime.rr` in English, German and Russian, keys `ui.<name>` (`ui.signIn`, `ui.error.forbidden`); a model's `texts` give them in another language or other words, those no context owns in the project's `i18n/` folder. The manifest names the model's languages and carries the runtime's texts in the user's language. The language of an app is the one the user chose, otherwise the browser's (the phone's) among the model's, otherwise the app's base language: a German app opened in an English browser speaks German. A language written right to left lays the app out so.

The compiler checks that a key refers to an existing name or node and that `{…}` substitutions refer to error or notification parameters, warns about base-language texts missing from another language a context or an app is translated into, and about the runtime's texts a model language misses.
