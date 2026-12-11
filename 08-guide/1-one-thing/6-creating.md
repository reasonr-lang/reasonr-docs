# 1.6. Creating a record

## The task

The reception registers a new patient. Registering the same patient twice is refused. Invoices, on the other hand, get consecutive numbers from the clinic: 1, 2, 3.

## The tool

There is no separate "create". **A record exists once something has happened to it**: its first event creates it. A command checks whether a record exists with `[id]`.

```rr
role receptionist

aggregate Patient
  id uuid
  name string

  command(receptionist) Register(fullName string)
    if [id]
      alreadyRegistered()
      return
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName

  error alreadyRegistered
```

When the engine should choose the identifier, the command is marked `@create`:

```rr continue
# file: invoice.rr
## An invoice; the engine numbers them 1, 2, 3
aggregate Invoice
  id sequence
  amount decimal

  @create
  command(receptionist) Issue(sum decimal)
    issued(sum: sum)

  event issued(sum decimal)
    amount = sum
```

## Read it

- `[id]`: the record with this identifier, if it exists. `if [id]` reads "if this patient already exists".
- A command called on an identifier nobody has used starts with empty fields. If it raises an event, the record now exists; if it raises none, nothing was created.
- `id sequence`: the identifiers are consecutive numbers, issued by the engine.
- `@create`: the caller does not give an identifier; the engine issues the next one and returns it in the answer.

## The limit and why

- **No "insert", and no "delete".** A record is its history: it begins with its first event and is never erased. A visit that did not happen is "cancelled", a doctor who left is "dismissed", a status the model keeps ([lesson 3.2](../3-time/2-state-machines.md)). The only real erasure is of sensitive data ([lesson 4.4](../4-people/4-sensitive-data.md)).
- **Who chooses the identifier.** Usually the caller does: a screen makes a new `uuid` before it sends the request, so if the network fails it can send the same request again, and the second one finds the patient already registered instead of making a twin. The engine issues identifiers only where they must be consecutive or short, as invoice numbers.

Why: "exists" meaning "has a history" leaves no records half-made, and the check `if [id]` is the whole of "already registered".

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: register.test.rr
test "A patient is registered once"
  let p1 = new Patient.Id
  given
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  when
    [p1].Register(fullName: "Anna Smith").as(receptionist)
  then
    error(alreadyRegistered())
```

In a test the identifier is the test's own, `new Patient.Id`, even for `@create` commands: `[i1].Issue(sum: 50)`.

## When it goes wrong

`@create` on an aggregate whose identifier is not issued by the engine:

```rr fails E1424
role receptionist

aggregate Patient
  id string
  name string

  @create
  command(receptionist) Register(fullName string)
    registered(fullName: fullName)

  event registered(fullName string)
    name = fullName
```

```text
error E1424: create Register: the engine issues the id: id uuid or id sequence
```

The engine can number records (`sequence`) or make random identifiers (`uuid`), but a `string` identifier means something, a code or a passport number, which only the caller knows.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1424`.

## Try it

Let a patient be **archived** when they leave the clinic: a field `archived bool`, a command `Archive()` and an error `notRegistered` when the patient does not exist. Make this test pass:

```rr from=docs:08-guide/appendix/e-answers.md
test "Only a registered patient is archived"
  let p1 = new Patient.Id
  when
    [p1].Archive().as(receptionist)
  then
    error(notRegistered())
```

Answer: [appendix E, 1.6](../appendix/e-answers.md#16-creating-a-record).

Next: [showing data: queries](7-queries.md).
