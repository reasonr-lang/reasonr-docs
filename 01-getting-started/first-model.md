# A first model

A dispatcher books rides for riders and may cancel a booked one. The model is one directory with `*.rr` files: such a flat directory is a module of its own.

## The model

`rides.rr`:

```rr
## Who books rides
role dispatcher

enum RideStatus
  booked
  done
  cancelled

value RideRow
  rideId Ride.Id
  rider string
  status RideStatus

## A ride a dispatcher books for a rider
aggregate Ride
  id uuid
  rider string
  status RideStatus
  bookedAt timestamp

  index byBookedAt(desc(bookedAt))

  @create
  @title("Book a ride for {riderName}")
  command(dispatcher) Book(riderName string)
    if riderName.trim() == ""
      nameRequired()
      return
    booked(name: riderName.trim(), at: now)

  @title("Cancel the ride")
  command(dispatcher) Cancel()
    if status != booked
      notBooked()
      return
    cancelled()

  event booked(name string, at timestamp)
    rider = name
    bookedAt = at

  event cancelled()
    status = cancelled

  @title("Enter the rider's name")
  error nameRequired
  @title("Only a booked ride can be cancelled")
  error notBooked

  ## The rides, newest first
  query(dispatcher) Rides(pageReq PageRequest) page<RideRow>
    return [Ride]
      .sort(desc(bookedAt))
      .page(pageReq)
      .select(RideRow(rideId: id, rider: rider, status: status))

@title("Rides") @auto
app(dispatcher) Dispatch
```

What it says, from the top:

- **`role dispatcher`**: who may call what. `command(dispatcher)` and `query(dispatcher)` admit only callers with that role.
- **`enum` and `value`**: a set of states, and an immutable value with fields. A query returns values; the entity's own fields stay private.
- **`aggregate Ride`**: a ride with its identifier (`id uuid`) and fields. A ride changes only through its commands.
- **Commands decide, events apply.** `Book` checks its argument and raises the event `booked`; only an event's body assigns fields. `now` is the time the engine fixed for the call.
- **An error is collected, not thrown.** `nameRequired()` adds an error to the call, and `return` ends it. A call that ends with an error changes nothing.
- **`@create`**: the engine issues a new ride's identifier when a client calls `Book`.
- **A query** searches the rides through an index (`.sort` by `bookedAt` is covered by `byBookedAt`) and returns a page of rows.
- **`@title`** is what people read: a command's label, an error's message.
- **`app`** is a frontend. `@auto` builds its screens from the model: a table of rides, a form to book and a button to cancel.

Format and check it:

```sh
reasonr fmt -w .
reasonr check .
```

`reasonr check` prints nothing and exits with 0 when the model is right. A mistake is a code and a place, `rides.rr:28:5: error E0201: unknown name "riderNam"`, and `reasonr diag explain E0201` explains the code with an example and its fix.

## The tests

An acceptance test calls the model as its users do and checks what they see. `rides.test.rr`:

```rr continue test
# file: rides.test.rr
let r1 = new Ride.Id

test "A dispatcher books a ride and cancels it"
  given
    [r1].Book(riderName: "Emma").as(dispatcher)
  when
    [r1].Cancel().as(dispatcher)
  then
    Ride.Rides().as(dispatcher).contains(rideId: r1, rider: "Emma", status: cancelled)

test "A ride needs a rider"
  when
    [r1].Book(riderName: " ").as(dispatcher)
  then
    error(nameRequired())

test "A cancelled ride cannot be cancelled again"
  given
    [r1].Book(riderName: "Emma").as(dispatcher)
    [r1].Cancel().as(dispatcher)
  when
    [r1].Cancel().as(dispatcher)
  then
    error(notBooked())
```

`given` brings the system to a state, `when` is the one call under test and `then` checks it. `.as(dispatcher)` calls as a caller with that role. A test names the new ride's identifier itself (`r1`), so it can refer to it later.

```sh
reasonrd test .
```

```text
ok	.	tests: 3
```

The tests run in memory in milliseconds. The same tests run through the HTTP API (`--driver api`) and through the interface in a browser (`--driver web`), and `--coverage` lists what no test reaches. See [tests](../02-language/tests.md).

## Run it

```sh
reasonrd dev .
```

`reasonrd dev` runs the model in memory in test mode and reloads it when a file changes. The interface is at `http://localhost:8080/ui/`: sign in as a dispatcher, book a ride, cancel it.

The same model has an HTTP API. In test mode a caller names itself in the `Authorization` header:

```sh
curl -X POST localhost:8080/api/Ride/Book -H 'Authorization: Test role=dispatcher' \
  -H 'Content-Type: application/json' -d '{"riderName": "Emma"}'
```

```json
{"status":"accepted","position":"1","id":"d4ccce6f-1b0d-4bf4-b8b4-c2d44b84d35d","notifications":[]}
```

```sh
curl localhost:8080/api/Ride/Rides -H 'Authorization: Test role=dispatcher'
```

```json
{"items":[{"rideId":"d4ccce6f-1b0d-4bf4-b8b4-c2d44b84d35d","rider":"Emma","status":"booked"}],"next":null}
```

A command answers whether it was accepted, and errors if not; it returns no data. A query returns the data. In production, callers sign in instead (see [sign-in](../05-modules/README.md)), and the data lives in a database the engine's configuration names, not in memory: the model does not change.

## What the engine did

Nothing in the model says how a ride is stored, how a call becomes a transaction, how the API or the screens look. The engine derived them:

- the storage of rides and the index `byBookedAt`;
- each command as one unit of work: all its events or none;
- the HTTP API with its OpenAPI description (`reasonrd openapi .`), and an MCP server for agents;
- the interface: the app's menu, the table, the forms with their checks and messages.

Next: [a project](project.md), then [the language](../02-language/README.md).
