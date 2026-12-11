# 5.4. When the block you need does not exist

## The task

The patients' app should show a doctor's free slots of a day as a grid of buttons. The catalog has tables, lists and forms, but no slot grid.

## The tool

You **declare** the primitive you need: what it shows, what it can be configured with, and what the user can do with it. The declaration is your order to the UI developers. Until they build it, the app shows the automatic interface in its place, so nobody waits.

```rr
actor Patient
  id uuid

value Slot
  at time
  free bool

value SlotPick
  at time

## The free slots of a doctor's day as a grid of buttons; a click picks one
primitive SlotGrid(columns int = 4)
  binds(list<Slot>)
  event picked(slot SlotPick)

aggregate Doctor
  id uuid

  query(Patient) Slots(doctorId Doctor.Id, onDay date) list<Slot>
    return [
      Slot(at: time"09:00", free: true),
      Slot(at: time"09:30", free: false),
    ]

@title("Choose a time")
screen ChooseTime(doctorId Doctor.Id, onDay date)
  SlotGrid(Doctor.Slots, columns: 6)
```

## Read it

- `primitive SlotGrid(columns int = 4)`: a new block with a setting, `columns`, 4 when not given.
- `binds(list<Slot>)`: it is put on a query that returns a list of slots.
- `event picked(slot SlotPick)`: the user can pick a slot.
- `SlotGrid(Doctor.Slots, columns: 6)`: the screen uses it like any other primitive.

## The limit and why

**You decide what the block does; the UI developer decides how it looks.** The declaration has no colors and no layout, and the implementation knows nothing of the clinic: it gets the slots and the number of columns.

Why: the order is precise enough to build from and to check: the compiler gives the UI developer the exact types of what the block receives, and the build refuses an implementation that does not match. And the screen keeps working before the block exists, so the feature can be tested and even released with the automatic interface.

How the order travels and is accepted is in [a new interface element](../how-we-work/4-new-ui-element.md).

## Check it

`reasonr check .` builds the screen; `reasonrd dev .` shows it with the automatic interface until the implementation exists. `reasonr build --ui-types` writes the types the UI developer implements.

## When it goes wrong

A primitive put on a query of the wrong kind:

```rr fails E0702
actor Patient
  id uuid

value Slot
  at time

primitive SlotGrid
  binds(list<Slot>)

value DayInfo
  open bool

aggregate Doctor
  id uuid

  query(Patient) Day(doctorId Doctor.Id) DayInfo
    return DayInfo(open: true)

screen Day(doctorId Doctor.Id)
  SlotGrid(Doctor.Day)
```

## Try it

Declare a `Stars` primitive for a rating from one to five, bound to an `int` field, and use it on a visit's card for a field `rating`. Answer: [appendix E, 5.4](../appendix/e-answers.md#54-when-the-block-you-need-does-not-exist).

Next: [testing through the screens](5-testing-screens.md).
