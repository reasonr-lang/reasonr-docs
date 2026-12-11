# Projections

A **projection** is a table shaped for a search that spans several entities: a board of rides with their drivers' names, a report's rows. An entity's query reads only its own type; a projection holds a copy of what several types know, written by the commands that know it, so one query searches it through its indexes. RFC [§16](../06-specification/rfc/16-projections.md#16-projections).

```rr
role dispatcher

value BoardRow
  rideId Ride.Id
  rider string
  driverName string?

## The dispatch board: a ride with its driver's name
projection RideBoard
  id Ride.Id
  rider string
  driverName string?
  bookedAt timestamp

  index byBookedAt(desc(bookedAt))

  query(dispatcher) Rows(pageReq PageRequest) page<BoardRow>
    return [RideBoard]
      .sort(desc(bookedAt))
      .page(pageReq)
      .select(BoardRow(rideId: Ride.Id(id), rider: rider, driverName: driverName))

aggregate Driver
  id uuid
  name string

  command take(rideId Ride.Id)
    [rideId].assign(driverId: id, driverName: name)

aggregate Ride
  id uuid
  rider string
  driver Driver.Id?
  bookedAt timestamp

  command(dispatcher) Book(riderName string)
    booked(name: riderName, at: now)
    RideBoard(id: RideBoard.Id(id), rider: riderName, bookedAt: now)

  command assign(driverId Driver.Id, driverName string)
    assigned(to: driverId)
    RideBoard(id: RideBoard.Id(id), rider: rider, driverName: driverName, bookedAt: bookedAt)

  event booked(name string, at timestamp)
    rider = name
    bookedAt = at

  event assigned(to Driver.Id)
    driver = to
```

## The rules

1. **An identifier of its own**, as an entity's: `uuid`, `sequence`, `string`, a value, or one more, **an entity's identifier**: `id Ride.Id` makes a row per ride, and `RideBoard.Id` is a type of its own with a `Ride.Id` inside. The conversion is explicit both ways: `RideBoard.Id(rideId)`, `Ride.Id(boardId)`.
2. **A command writes a row whole**, by a call of the projection's name: every field is passed except optional ones and those with a `= value` (E0305), and a field not passed gets its default, not its old value. So a row is written by the entity that has all its data, and the others pass theirs to it as arguments: above, the driver passes its name to the ride.
3. **`delete(boardId)`** deletes a row.
4. **Indexes and queries** as an entity's; unique indexes too.
5. **No bulk update.** A row changes only by its identifier; many rows are a [fan-out](fanout.md).

## How the engine runs it

**Order does not matter.** A row has a version, the position of the unit of work that wrote it, and a write applies only over an older version. A deleted row remembers its deletion's version, so a late write does not bring it back. Writes may arrive in any order or twice.

So a projection may live in another store and be **asynchronous**. In `engine.yaml`, `projections:` maps a projection (or `default`) to a store. A projection in the state's store is written in the same transaction as the command; one in another store gets its rows from the outbox after commit, at least once. A new projection over existing data is filled by a migration.

## Why

- [Projections written whole by one entity](../07-why/model.md#projections-written-whole-by-one-entity): rows that converge whatever the order.

## In the guide

For product engineers, by task: [7.2. The administrator's report: projections](../08-guide/7-growing/2-projections.md).
