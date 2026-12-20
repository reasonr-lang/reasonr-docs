# History, time zones and files

Three things most business systems need and few languages give: an entity's **history** as people read it, **local time** in the zone where the business happens, and **files** people upload. RFC [§15.2](../06-specification/rfc/15-timers.md#152-time-zones-and-aggregate-history).

## History

A query of an aggregate or an actor reads its events, newest first:

```rr
role dispatcher

value RideEvent
  name string
  text string
  at timestamp
  args map<string, string>
  by string

aggregate Ride
  id uuid
  fare decimal

  @title("Repriced to {amount}")
  event repriced(amount decimal)
    fare = amount

  query(dispatcher) History(rideId Ride.Id, pageReq PageRequest) page<RideEvent>
    return history(rideId, pageReq)

  query(dispatcher) Recent(rideId Ride.Id) list<RideEvent>
    return history(rideId, 20)
```

- `history(id, pageReq)` gives a page, `history(id, n)` the last `n`.
- A row is a value with any of `name` (the event), `text` (the event's `@title` with its arguments, or its name in words), `at` (when its unit of work committed), `args` (the arguments as text) and `by` (who made it: the actor, `Driver:<id>`; the roles, `role admin`; or `timer`, `migration`). Other fields are E1276; `history` outside such a query is E1275.
- Sensitive arguments read as empty ([sensitive data](sensitive-data.md)).
- A screen shows it with a `Timeline`.

**How the engine reads it.** From the event store, when `events:` in `engine.yaml` names one, written after commit: a query made right after a command waits until the store has that command's events, so a caller sees its own change. Without an event store, from the events the memory store keeps per entity.

## Time zones

`zone` is an IANA time zone, `zone"America/Chicago"`; its default is UTC. A `zone` argument is checked on input. `time"09:30"` is a time of day.

| Function | Result |
|---|---|
| `at.dateIn(z)`, `at.timeIn(z)`, `at.hourIn(z)` | the local date, time and hour of an instant |
| `at.weekdayIn(z)`, `day.weekday` | the ISO weekday: 1 is Monday, 7 Sunday |
| `day.at(t, z)` | the instant of a local date and time; a time in a gap moves forward, a time in an overlap is the first instant |
| `day.addMonths(n)`, `day.month` | months clamped to the month's end; the month's first day |

```rr continue
# file: night.rr
value Tariff
  zone zone

  isNight(at timestamp) bool
    let h = at.hourIn(zone)
    return h >= 22 || h < 6

  pickupAt(day date, t time) timestamp
    return day.at(t, zone)
```

The zone database is built into the engine, so a result depends only on the engine's version, not on the server's.

## Files

`file` is an uploaded file: `id`, `name`, `media` and `size`.

```rr continue
# file: photo.rr
aggregate Car
  id uuid
  @file(kind: image, max: 5MB) photo file?

  command(dispatcher) SetPhoto(@file(kind: image, max: 5MB) picture file)
    photoSet(picture: picture)

  event photoSet(picture file)
    photo = picture
```

- **Upload.** A client sends the content to `POST /api/files?name=…` with its `Content-Type` and gets the file's token; a command takes the token as a `file` argument. The engine checks that the tenant has the file and puts the stored name, type and size in its place.
- **Limits.** `@file(kind: image|pdf|any, max: 10MB)` on a field or a parameter (a `file`, or a list or a set of them) says what it takes; sizes are in `KB`, `MB` and `GB`. An upload for a parameter, `POST /api/files?name=…&for=Car.SetPhoto.picture`, is refused (415, 413) when its type — by the header and by the content — or its size is wrong; the command checks the stored file again, its arguments, its events' parameters and the state they make: `invalidArgument(path, "limits")`. On a field the limits hold whichever parameter fills it. `@file` on another type, or a size literal elsewhere, is E1243.
- **Who may pass a file.** A command takes a file the caller uploaded, or one a query showed them, passed back with its link's signature; an unknown file or another caller's upload is `invalidArgument(path, "file")`.
- **Reading.** A query returns a file as `{id, name, media, size, url}`, and `url` is a link the engine signs for an hour. So whoever may read the query may read the file, its scopes and permissions included, and an identifier alone reads nothing.
- An upload no command took within a day is deleted, and so is a file no row references any more: every few hours the engine counts the files the records and the projections hold, and a file none holds is removed a day later.
- **Sensitive files.** A file a command puts into a sensitive field (`@sensitive license License?`, a value with a photo included) is sealed with its subject's key in the file store before the commit. It reads as it was; after `forget` destroys the key it reads as none, in the store and in its backups ([sensitive data](sensitive-data.md)).
- `files:` in `engine.yaml` names the directory of the content; without it, the content stays in memory.
- A test makes a file without content: `file(name: "car.jpg", media: "image/jpeg", size: 1000)`.

Screens show files with `FileLink`, `Gallery` and `AudioPlayer`, and take them with `FileInput` and `FilesInput`.

## Why

- [History from events](../07-why/model.md#history-from-events-zones-in-the-engine-files-as-values): the audit trail people read, with no extra code.
- [Zones in the language](../07-why/model.md#history-from-events-zones-in-the-engine-files-as-values): business time is local, and its rules are the engine's, not the server's.

## In the guide

For product engineers, by task: [3.4. Clinics in several cities](../08-guide/3-time/4-time-zones.md), [3.5. Who changed what: history](../08-guide/3-time/5-history.md).
