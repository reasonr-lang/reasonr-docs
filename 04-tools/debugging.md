# Debugging and operating

"Why did this happen?" is answered from what the engine keeps, without production keys; around it, the operator's tools and the developer's (compiler plan 0051).

## The call journal

Every unit of work keeps, beside its events, the **call** that made it: the command, the fired timer or the event an ACL reacted to, its arguments with the values `prepare` read, the caller, the clock with the scenario's offset, the identifiers it issued and the program's hash. The outbox carries it sealed as the events are, and the event store keeps it (`ev_calls` in PostgreSQL) for `telemetry.calls.retention` — 90 days by default; `telemetry.calls: off` turns it off. A forgotten subject's arguments stay sealed with a key no store has any more.

```yaml
telemetry:
  calls: { retention: 30d }
```

## Replay

```sh
reasonrd replay --config engine.yaml --model src --tenant acme --entity Booking.Ride:9f1c… --event rideCompleted
reasonrd replay --config engine.yaml --model src --tenant acme --position 2877 [--no-keys] [--format json]
```

The unit's call runs again on the state its entities had before it, folded from their events, with the journaled inputs — the clock, the arguments, the identifiers — and the events it makes are compared with the ones kept: **exact**, or the first difference named. When the program changed since the unit ran, it says so and replays on the current one. `--no-keys` reads the values as a package without the keys has them: the replay stops at the first sealed value the call or its state needs and names it, never running on an empty value.

## The operator's tools

```sh
reasonrd entity correct --config engine.yaml --model src --tenant acme Booking.Ride 9f1c… --set fare=31.50 --reason "the wrong rate card" --operator ann
reasonrd query --config engine.yaml --model src --tenant acme '[Booking.Ride].where(status == booked).sort(-bookedAt).limit(20)'
reasonrd call --config engine.yaml --model src --tenant acme --role dispatcher Booking.Ride:9f1c….Cancel '{"cancelReason":"the rider phoned"}'
```

- **A correction** is the record's `_corrected` event — the operator, the reason and the fields set — so its history stays the truth, and a later replay folds it. A type marked `@nocorrect` refuses it (a ledger's lines: a mistake is put right by another line), and so does a sensitive field. The synchronous projections the type's events feed stay as they were: correct or rebuild them too.
- **A search** in the language, read-only, scanned without an index, logged with the operator's name.
- **A call** as an actor (`--as Type:id`) or a role (`--role r`): the unit's history names it "role dispatcher by operator ann".

## The debugger

`reasonrd debug` is a Debug Adapter Protocol server: the editor starts it and launches a test on the memory driver (`{"module": "src", "test": "…"}`) or a replay (`{"module": "src", "config": "engine.yaml", "tenant": "acme", "position": 2877}`). The model stops at breakpoints on its lines — a test's steps, a command's body, a reaction, an event's apply — and steps in, over and out, showing the variables and the record's fields. In VS Code the extension's `reasonr` debugger and the test explorer's **Debug** run do this ([the editor](editor.md)).

## What production never used

Every process records which parts of its program ran — a bit per command, query, reaction, rule, apply, event, error and arm of every `if` and `match` — set the first time it runs, flushed hourly and at the process's end into the main store, the days past the window merged into months. The cost is one load and one branch, no allocation: the VM's typical benchmark within 1–2%. `telemetry.usage: off` turns it off; `telemetry.usage.window` is 30 days by default.

```sh
reasonrd usage report --config engine.yaml --model src [--window 30d] [--format json]
reasonr usage import report.json src      # the editor greys the unused, reasonr mcp --dev lists them
```

Besides the program's own units it counts each enumeration value a unit writes into a record or an event, each screen the apps open and each place they call through the app API: a value no one ever writes, a screen no one opens and a button no one presses are in the report too, without a line of code.

The report lists the units that never ran in the whole window on any process or version of the program, by their names across releases (an arm by its ordinal in its declaration and the hash of its code: a changed body starts afresh); those younger than the window are "too young to tell", and a command or query marked `@rarely("the year-end closing")` is listed apart with its reason. Removing one stays a person's decision, with its tests.

## Tests as scenarios

```sh
reasonr scenarios [--context Booking] [--lang de] [--format md|gherkin|json] [--affected origin/main] [--strict] src
```

Every test in words, from the sources alone: a step's `##` text where written (its part in the language asked), else who does it, the app and screen of the place that calls the command, the command's title, the arguments and the checked fields by their labels; a check by its kind — shows, contains, does not contain, fails with the error's text, a notification sent, a request made. Markdown is a section per bounded context with each step's source line linked, Gherkin a feature per test file, JSON for the tools. It is never paraphrased: a check the test does not make cannot appear. A name without a text in the language asked is a warning (`--strict` fails on it).

## The model for an agent

A model larger than the context is read in three levels: `reasonr map` — the bounded contexts, aggregates, ACLs and apps; `reasonr map --surface Booking,Billing` — the public commands, queries, events and errors of the contexts a feature touches or calls, the ACLs they hold and who reacts to their events; `reasonr map --files Booking` — the files of the ones it changes. `reasonr map --find "…"` searches by name and by the model's texts. `reasonr mcp --dev` gives the same as tools (`model_map`, `context_surface`, `context_files`, `find`, `callers`, `tests_of`, `scenarios`, `unused`). On the pilot the map is 19 KB beside 1.25 MB of sources.
