# Traits

Many types share a shape: reference data that can be archived and renamed, records with an owner, roles with permissions. A **trait** is a named part of an aggregate or an actor (fields, indexes, commands, events, errors, queries, rules, machines) that a type includes by name, so the shape is written and tested once. RFC [§15.4](../06-specification/rfc/15-timers.md#154-traits).

```rr
role admin

value ColorRow
  name string
  archived bool

trait Archivable
  archived bool

  command(admin) Archive()
    archivedSet(flag: true)

  event archivedSet(flag bool)
    archived = flag

trait Named
  name string

  command(admin) Rename(to string)
    if !valid(text: to)
      badName()
      return
    renamed(to: to)

  event renamed(to string)
    name = to

  error badName

  rule valid(text string) bool
    return text != ""

trait Catalog<Row>(Archivable, Named)
  query(admin) Details(itemId Self.Id) Row
    let x = [itemId]
    return Row(name: x?.name ?? "", archived: x?.archived ?? false)

aggregate Color(Catalog<ColorRow>)
  id uuid

  rule valid(text string) bool
    return text.length >= 3
```

## The rules

- **A type includes traits** in order after its name: `aggregate Color(Catalog<ColorRow>)`. A trait may include other traits and may be generic.
- **`Self`** inside a trait is the including type: `Self.Id` is `Color.Id` in `Color`.
- **A name is declared once,** by the type or by one trait (E1261). A rule is the exception: the type's rule replaces the trait's, as an [extension's](tenants-and-extensions.md) does. Above, `Color` asks for names of three letters at least.
- **Where traits live.** A trait of a bounded context is included only there. A project's trait lives in `src/traits/`, and every context includes it by name; it expands in the including type's context, so one `Archivable` serves every context's reference data with that context's roles and errors.

The standard traits `std.Role` and `std.HasRoles` give [configurable roles](access.md#configurable-roles) their shape.

## How the engine runs it

Traits expand at compile time. The schema, the API contract and the bytecode see the expanded type; the engine never sees a trait.

## Why

- [Traits, not inheritance](../07-why/model.md#traits-not-inheritance): shared shape without a hierarchy of types.

## In the guide

For product engineers, by task: [7.6. Reuse: traits and modules](../08-guide/7-growing/6-reuse.md).
