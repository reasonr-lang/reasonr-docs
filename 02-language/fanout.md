# Fan-out

A command changes one aggregate, but some decisions concern many: an announcement to every offline driver of a base, a price change for every open booking. A **fan-out** runs a command on each row of a query, each in its own unit of work, after the deciding command commits. RFC [§15.8](../06-specification/rfc/15-timers.md#158-fan-out).

```rr
role admin

value UnitRow
  unitId Unit.Id

aggregate Unit
  id uuid
  base string
  online bool
  inbox list<string>

  index byBase(base, online)

  query offline(atBase string, pageReq PageRequest) page<UnitRow>
    return [Unit]
      .where(base == atBase && online == false)
      .page(pageReq)
      .select(UnitRow(unitId: id))

  command deliver(text string)
    delivered(text: text)

  event delivered(text string)
    inbox = inbox.with(text)

aggregate Base
  id uuid
  code string
  lastRun Fanout.Id?

  command(admin) Announce(body string)
    let r = fanout(over: Unit.offline(atBase: code), run: deliver(text: body))
    announced(run: r)

  event announced(run Fanout.Id)
    lastRun = run
```

## The rules

1. **`over`** is a query of a type of the same context that returns `page<Row>` and takes a `PageRequest`; `Row` has a field of the type's identifier (E1280).
2. **`run`** is a command of that type, usually private, with every argument passed. Both are evaluated when the deciding command runs.
3. **`let r = fanout(…)`** gives the run's `Fanout.Id`, which the command may keep. `cancelFanout(r)` in a command of the same type stops the run before its next page, and a new run of the same `fanout` statement replaces the old one.
4. **Progress.** When the type declares `command fanoutProgress(fanoutId Fanout.Id, done int, failed int)`, each page calls it with the rows started so far.

## How the engine runs it

After the command commits, the engine reads the query page by page (100 rows), as the system, and runs `run` on each row's record in its own unit of work, through a timer. So rows run in parallel, a failed row does not stop the others (it is a failed timer, kept by the timers' dead letters), and a crash resumes from the timers. `pageRequest(size: n, cursor: c)` builds a page request in code.

`fanout.rate` in `engine.yaml` paces each tenant's fan-outs, in rows a second: the next page's timer is set when the tenant's rate allows its 100 rows, so a fan-out over a million rows takes neither every timer of the environment nor another tenant's turn ([configuration](../03-engine/configuration.md)).

In tests a fan-out runs when the clock moves: `when clock(+1s)`.

## Why

- [Fan-out, not bulk updates](../07-why/model.md#fan-out-not-bulk-updates): many records, each changed by its own rules.

## In the guide

For product engineers, by task: [3.6. The doctor fell ill: many records at once](../08-guide/3-time/6-fanout.md).
