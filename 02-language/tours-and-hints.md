# Tours and hints

A **tour** guides a person through an app: on a first visit, when a feature turns on, or from the help menu, it shows each step's text beside the node it is about — "open a ride to see its route" — and a step that acts waits until the person does it. A **hint** is a note on a layout line or a field that the app's help mode shows. Both are part of the model: the compiler checks that every step's screen is the app's and its node is there, and the tests play them.

```rr
role dispatcher

value RideRow
  rideId Ride.Id
  rider string

aggregate Ride
  id uuid
  @hint("As the rider gave it on the phone")
  rider string

  index byRider(rider)

  @mcp("The rides by their rider")
  query(dispatcher) Board(pageReq PageRequest) page<RideRow>
    return [Ride]
      .page(pageReq)
      .select(RideRow(rideId: id, rider: rider))

  @mcp("Books a ride")
  @create
  command(dispatcher) Book(riderName string)
    booked(name: riderName)

  event booked(name string)
    rider = name

@title("Rides")
screen Rides
  @hint("The rides of the day, the newest first")
  Table(Ride.Board)
    Columns
      rider

@title("Book a ride")
screen BookRide
  Form(Ride.Book, onDone: Rides)
    riderName

@title("Dispatch") @language(en)
app(dispatcher) Dispatch
  Menu
    Rides
    BookRide

@title("Your first dispatch")
tour FirstDispatch(dispatcher) in Dispatch
  when first visit
  step Rides "The rides waiting for a car"
  step Rides at Ride.Board "Open a ride to see its rider"
  step BookRide at Ride.Book do "Book a ride for a caller"
    then "The ride is booked: the nearest car is offered it"
```

## A tour

`tour Name(roles) in App` names the app and the roles or actors it is for; `@title` above it is its name for people. What starts it:

- `when first visit` — a person's first visit of the app;
- `when feature <flag>` — the flag turning on for the person: what is new;
- nothing — only from the help menu (and the assistant).

Each line `step <Screen> [at <anchor>] [label: "…"] [do] "text"` is a step. The screen is one of the app's; `at` points at the one node of it that calls a method (`at Ride.Board`) or shows a field (`at rider`), `label:` choosing one of several. A step **shows** by default: its text and *Next*. A step marked `do` **acts**: it waits for the person to call the node's command, then shows the text of its `then` line.

### From a lesson

A [lesson](../04-tools/training.md) already says each step a person takes and where. `reasonr tour draft --from "Taking an order by phone" src` writes a tour from it: each step with its `##` text becomes a `do` step at the place of the caller's app that calls the step's command, the text the step's. The draft starts only by hand: add `when first visit`, the steps that only show, and shorten what it says.

## Hints

`@hint("…")` above a layout line or a field. A field's hint shows wherever the field is shown or entered: the row's field of that name, else the field of the type the node binds. In the app the help menu (*?*) switches the help mode, which marks every node with a hint; a click shows it.

## How the runtime plays them

The web runtime starts a first visit's or a feature's tour once — or the one the assistant offers when a question names it — opens a step's screen when it needs no parameters, lights its node and keeps the text beside it; *Skip* ends the tour. What a person finished or skipped is kept in their browser, and in the model when the app has `TourProgress` beside the menu: then a tour does not start again on another device, and a manager sees who took it. With the training module ([reasonr-training](https://github.com/reasonr-lang/reasonr-training)) it is one line:

```rr skip
app(Auth.User, Organization.Employee) Office
  TourProgress(progress: Training.Trainee.MyTours, done: done, skipped: skipped, finish: Training.Trainee.FinishTour)
  Menu
    Rides
```

Its query gives the tours taken and skipped (the fields `done` and `skipped`, sets of the tours' names), its command records each one (`tour`, `skipped`); any model's query and command of that shape do. The runtime waits for the query before a tour starts by itself, records each tour when it ends, and records the ones the device took while the model was away — a tour played in a training tenant is recorded at home.

A tour with a step that acts plays in a **training tenant**: before its first step the app moves the person, with their own roles, to a new tenant filled by the tour's demo scenario (`@demo("…")` above the tour; else the model's first), under the banner *Training: nothing here is real*, and brings them back when the tour ends. What they do there leaves their own data as it was. In test mode (`reasonr dev`, the tests) each such tour gets a new tenant; a production engine with `training:` in `engine.yaml` gives each person their own, made new once a day ([operations](../03-engine/operations.md#training-tenants)); without it such a tour plays where the person is. The phone's runtime plays the tours the same way, in a panel over the app; its help menu's *Show hints* puts a *?* beside every node with a hint, and the screen reader says a node's hint always. A tour that acts moves to its training tenant on the phone too, under the same banner. A page a UI test drives starts no tour by itself; `reasonrd test --driver web --tours` (or `--driver mobile`) plays every tour to its end: a step that acts presses its place's submit, and when its inputs are a person's the app is told its command ran.

## Errors

E0720: a tour of an app the model has not, a role it has not, a flag it has not; a step's screen not the app's, an anchor with no node or several, a `do` step not at a command, a step without its text, two tours of one name.

## How to check it

**Ask the agent:** "Add a tour of the dispatch app for a dispatcher's first visit, and a hint on the rides' table." Then open the app as a new dispatcher: the tour starts; the *?* menu lists it and shows the hints.

**In the terminal:** `reasonr check` checks every step against the app; `reasonr build --dump-ui src` shows the tours with each step's node; `reasonrd test --driver web --tours src` plays every tour in a browser, signed in with its first role in a test tenant — each step's text must show and its node light — up to its first step that acts, a tour that acts in its training tenant.
