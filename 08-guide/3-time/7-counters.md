# 3.7. Visits today: counters

## The task

The clinic's screen shows how many visits happened today. On a busy day ten doctors finish visits at the same moment.

## The tool

A **counter** is an ordinary aggregate whose events only add to numbers. The compiler recognizes it by itself.

```rr
role doctor
role admin

value DayVisits
  visits int

## The visits of one day; its identifier is the day, as 2027-03-01
aggregate ClinicDay
  id string
  visits int

  command(doctor) Count()
    counted()

  event counted()
    visits = visits + 1

  query(admin) Visits(day date) DayVisits
    return DayVisits(visits: [ClinicDay.Id(string(day))]?.visits ?? 0)
```

## Read it

- `id string`: the record's identifier is the day written as text; `ClinicDay.Id(string(day))` makes it.
- `visits = visits + 1`: the event only adds.
- `Count()` reads nothing and checks nothing: it only raises the adding event.

## The limit and why

**A counter that only adds never makes anyone wait.** Since `Count` reads nothing, the engine does not need to load the record first: it adds 1 to the stored number. Ten doctors at once never conflict.

The moment a command also reads or checks something, it becomes an ordinary command again: correct, but one at a time per day. So keep counters plain, and put the checks elsewhere. And keep them for numbers the model itself reads: a count only a report shows — visits by day and doctor — is a [report over the events](8-reports.md), for any period, with nothing counted per visit.

Why: the busiest records of a system are usually counters (visits today, seats left, balance). An ordinary record is the unit of consistency ([lesson 2.5](../2-many-things/5-where-a-rule-lives.md)) and takes one change at a time; a counter does not need that, and the compiler notices it does not.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: count.test.rr
test "Two visits counted"
  let day = today
  given
    [ClinicDay.Id(string(day))].Count().as(doctor)
  when
    [ClinicDay.Id(string(day))].Count().as(doctor)
  then
    ClinicDay.Visits(day: day).as(admin).matches(visits: 2)
```

## When it goes wrong

Nothing fails: a counter that checks, `if visits < 100`, is simply an ordinary command. `reasonr build --dump-schema` shows which commands the engine runs as counters (`blind`).

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

Count the money too: `Count(price decimal)` adds the price to a field `earned`. Answer: [appendix E, 3.7](../appendix/e-answers.md#37-visits-today-counters).

Next: [3.8. Visits by day: reports](8-reports.md).
