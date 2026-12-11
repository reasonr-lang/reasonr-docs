# Inner entities

An **inner entity** is a part of an aggregate with an identity of its own inside it: an offer of a trip to a driver, a stop of a route, a line of an invoice. It keeps the aggregate small to read, while the aggregate stays the one thing clients call and the one unit that changes consistently. RFC [§10.7](../06-specification/rfc/10-aggregates-and-entities.md#107-inner-entities).

```rr
enum OfferOutcome
  pending
  accepted
  declined

actor Driver
  id uuid

role matching

aggregate Trip
  id uuid

  command(matching) OfferTo(driverId Driver.Id)
    closeOffers(result: declined)
    [new Offer.Id].open(offeredTo: driverId)

  command(matching) Accept()
    closeOffers(result: accepted)

  command closeOffers(result OfferOutcome)
    for o in [Offer]
      if o.outcome == pending
        [o.id].close(result: result)

## An offer of the trip to a driver
entity Trip.Offer
  id sequence
  driver Driver.Id?
  outcome OfferOutcome

  command open(offeredTo Driver.Id)
    opened(offeredTo: offeredTo)

  command close(result OfferOutcome)
    closed(result: result)

  event opened(offeredTo Driver.Id)
    driver = offeredTo

  event closed(result OfferOutcome)
    outcome = result
```

An inner entity is usually its own file named after both, `trip.offer.rr`.

## The rules

- **Its aggregate** is an `aggregate` or an `actor` of the same context (E1420). Inside the aggregate the short name works, `Offer` and `Offer.Id`; outside it is `Trip.Offer`.
- **Its identifier** is unique within the aggregate: `uuid`, `string`, a value, or `sequence`, the number after the largest in this aggregate (`new Offer.Id` gives 1, 2, 3…).
- **It has** fields, private commands, events, errors and rules. It has no public commands, no queries and no indexes (E1421): clients call the aggregate, and the aggregate calls its parts.
- **Only its aggregate reaches it** (E1422). The aggregate's commands, rules and reactions, and the other inner entities, read `[offer]` (the record or `none`), loop over `for o in [Offer]`, and call `[offer].close(…)` or `[new Offer.Id].open(…)`. A query does not: a query belongs to the type, not to an aggregate's instance. What a query needs of the parts, the aggregate keeps in its own fields.
- **Only its aggregate keeps its identifier** in fields, events, parameters and results (E1423). A value may hold it, but such a value in another aggregate is an error: an inner entity is not addressable from outside.
- **No machine or timeout of its own.** The aggregate schedules a timer that names the part: `schedule(at: now + 31s, run: offerExpired(offerId: o))`.

## How the engine runs it

An inner entity is stored **inside its aggregate's document**: the aggregate has a map from the part's identifier to its state. Its events are the aggregate's, written `Trip.Offer.closed(id: 1, result: accepted)` with the part's identifier first, so projections, history and the bus see them. A call commits the aggregate with all its parts together.

## Why

- [Inner entities, not small aggregates](../07-why/model.md#inner-entities-not-small-aggregates): one consistency boundary for a thing and its parts.

## In the guide

For product engineers, by task: [2.5. Where a rule lives](../08-guide/2-many-things/5-where-a-rule-lives.md).
