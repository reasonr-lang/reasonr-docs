# 7.5. Changing a model in production

## The task

The clinic has run for a year. Now: the field `notes` becomes `remarks`, every patient gets a new field `language`, and a rule changes so that some visits need their price recomputed.

## The tool

The engine compares the new model with the one in production and changes the data itself, where it can:

| You change | The engine does |
|---|---|
| A new record type, field, command, event, query, screen | Nothing to do: a new field has its default |
| A rename: `@was(notes) remarks string` | Reads the old name as the new one |
| A new index, even unique | Builds it; a unique one with duplicates stops with the list |
| A new parameter of an event, with a default | Old events read with the default |
| `int` to `bigint` | Nothing to do |
| A field becomes `@sensitive` | Encrypts the existing values |
| A field's type, or anything above that is not | A **manual migration** you write |

```rr
role receptionist

aggregate Patient
  id uuid
  @was(notes) remarks string
  language string

  command(receptionist) SetLanguage(code string)
    languageSet(code: code)

  event languageSet(code string)
    language = code
```

A manual migration is written in the language: it goes through records and calls their commands.

```rr skip
## Every patient speaks English unless told otherwise
migration setLanguages
  for patientId in all Patient
    [patientId].SetLanguage(code: "en")
```

## Read it

- `@was(notes) remarks string`: the field was called `notes`; the stored values are kept.
- `migration setLanguages`: a manual migration; `reasonrd migrate --run setLanguages` runs it.
- `all Patient`: every patient, allowed only in migrations. Each command call is its own unit of work.

## The limit and why

- **An event's parameter is never removed or changed in type.** The history must stay readable: an old event is applied again when a record is rebuilt. A new event is declared instead.
- **A migration uses commands**, so it obeys the same rules, checks and events as everything else, and leaves a history.

Why: data outlives code. Changing the model daily is safe because the engine knows what each kind of change means for the stored data, and refuses, at build time, the kinds that would lose it.

## Check it

**Ask the agent:** "check the model": a change the stored data cannot take is an error before it reaches production (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

`reasonrd migrate` prints what it will do before production; the platform engineers run it with the release ([data in production](../how-we-work/9-data-in-production.md)).

## Try it

You want to rename the event `phoneChanged` to `phoneUpdated`. What happens to a year of old events, and what do you do instead? Answer: [appendix E, 7.5](../appendix/e-answers.md#75-changing-a-model-in-production).

Next: [reuse](6-reuse.md).
