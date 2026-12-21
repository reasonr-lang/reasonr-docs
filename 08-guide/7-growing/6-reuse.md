# 7.6. Reuse: traits and modules

## The task

Doctors, rooms and services can all be archived when they are no longer used, with the same command, the same event and the same rule: archived things are not offered for booking. And patients sign in with the same login system every product of the company uses.

## The tool

- A **trait** is a named part of a record: fields, commands, events, errors, queries. A record takes it in, in parentheses after its name.
- A **module** is a ready piece of a model from another repository, added to the project in `reasonr.yaml`.

```rr
role admin

## Something that can be archived when no longer used
trait Archivable
  archived bool

  command(admin) Archive()
    if archived
      alreadyArchived()
      return
    archivedSet()

  event archivedSet()
    archived = true

  error alreadyArchived

aggregate Room(Archivable)
  id uuid

aggregate Service(Archivable)
  id uuid
  name string
```

```yaml
# reasonr.yaml
src: src
requires:
  github.com/reasonr-lang/reasonr-auth: v0.3.0   # sign-in through Keycloak
```

## Read it

- `trait Archivable`: the part, written once.
- `aggregate Room(Archivable)`: a room takes it in: it has `archived`, `Archive()` and the error, as if written in the room.
- `requires:`: the project uses the sign-in module; `reasonr mod download` fetches it. Its users are linked to the clinic's patients by an ACL: `actor Patient = Auth.User` ([lesson 7.1](1-bounded-contexts.md)).

## The limit and why

- **A trait is copied into the record when the model is built.** It is not a parent class: a record with a trait is just a record with more members, and nothing at run time knows the trait was there.
- **A name is declared once**, by the record or by one of its traits; only a rule may be overridden, as with extensions.
- **A module is used, not edited.** A project translates a module's model into its own through an ACL, and changes its behavior through rules and extensions.

Why: "the same thing in several places" is the commonest source of drift. A trait and a module keep it in one place, without the tangles of inheritance.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: archive.test.rr
test "A room is archived once"
  let r1 = new Room.Id
  given
    [r1].Archive().as(admin)
  when
    [r1].Archive().as(admin)
  then
    error(alreadyArchived())
```

## Try it

Add `Restore()` to the trait, and see both rooms and services get it. Answer: [appendix E, 7.6](../appendix/e-answers.md#76-reuse-traits-and-modules).

Next: [part 8, quality](../8-quality/1-test-levels.md).
