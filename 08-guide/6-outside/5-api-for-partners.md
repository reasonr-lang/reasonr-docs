# 6.5. An API for partners

## The task

An insurance company's portal books visits for its clients through the clinic's API. The clinic's model changes every week; the portal's developers change their code twice a year.

## The tool

The engine makes an HTTP API from the model by itself: every public command and query is a call, with its description from the `##` comments. What partners may rely on is the **API contract**, kept next to the model in `api/`:

```sh
reasonr api publish 'Clinic.Appointment.BookFor'   # partners may call it
reasonr api publish 'Clinic.Appointment.Card'
reasonr api release                                # freeze today's version
reasonr api list                                   # what is published, the versions
```

A partner names the version it was written against in a header, `Reasonr-Version: 2027-01-15`. When the model renames something, `@was` keeps the old name for old versions:

```rr
role receptionist

aggregate Appointment
  id uuid
  reason string

  ## Cancels a visit
  command(receptionist) Cancel(@was(reason) cancelReason string)
    cancelled(why: cancelReason)

  event cancelled(why string)
    reason = why
```

## Read it

- `reasonr api publish`: puts a command or a query into `api/contract.json`. Only published calls are open to partners.
- `reasonr api release`: saves the version of today as a file in `api/versions/`.
- `@was(reason) cancelReason string`: the parameter was called `reason`; a partner on an old version still sends `reason`, and the engine translates.
- The contract is files in the repository, so a change of the API is a diff anyone can review.

## The limit and why

- **Nothing is open until it is published.** In production, a public command that is not in the contract answers 404 to the API. Screens and agents are not affected: they are the clinic's own interfaces.
- **A released version keeps its names.** `reasonr check` refuses a change that would break one: a removed parameter, a new required one, a changed type. The way out is `@was` for a rename, a default value for a new parameter, or deprecating the old call with a date: `reasonr api deprecate Clinic.Appointment.Card --sunset 2027-06-01`.

Why: the model must be free to change every day, and partners must not notice. The contract and its check let both be true: the inside changes, the promise to the outside holds, and every break of it is visible before it ships.

## Check it

**Ask the agent:** "check the model against the released API" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The check compares the model with every released version and names each incompatible change. `reasonrd openapi .` prints the API's description for the partner's developers.

## When it goes wrong

A parameter renamed without `@was`, after a release:

```text
error E1104: API version 2027-01-15: no longer present: parameter reason (command Clinic.Appointment.Cancel), so clients of this version will get an error; mark a renamed item with its old name (was), remove items via reasonr api deprecate
```

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

The query `Card` got a new parameter, `withPrice bool`. What must it have so that partners on the old version are not broken? Answer: [appendix E, 6.5](../appendix/e-answers.md#65-an-api-for-partners).

Next: [AI agents of the users](6-mcp.md).
