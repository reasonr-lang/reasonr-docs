# 8.4. Will it hold the load

## The task

On Monday mornings two hundred patients book at once. The team wants to know that a booking stays under a tenth of a second then, and to notice if a change makes it slower.

## The tool

A **load test** is a test in a file ending `.perf.rr`: `given` fills the system once, `when` is one user's path, and `then` checks the statistics of many users running it at once.

```rr skip
## Monday morning: patients book visits
test "Monday morning"
  given
    for i in range(20)
      [new Doctor.Id].Hire(fullName: faker.name(), field: therapist, workZone: london).as(admin)
  when
    let p = new Patient.Id
    [p].Register(fullName: faker.name(), phoneNumber: faker.phone()).as(p)
    [new Appointment.Id].Book(withDoctor: doctor, visitAt: slot).as(p)
  then
    stats.p95 < 100ms
    stats.errors == 0
```

```sh
reasonrd perf smoke --config engine.yaml .                                # a quick check on every change
reasonrd perf load --rate 200/s --duration 15m --ramp 2m --config engine.yaml .
reasonrd perf capacity --config engine.yaml .                             # how far it goes
reasonrd perf stress --config engine.yaml .                               # what breaks first
```

## Read it

- `stats.p95 < 100ms`: 95 % of the calls take less than 100 milliseconds.
- `stats.errors == 0`: no failures of the engine. Refusals by the model, "the slot is taken", are counted apart, as `rejected`.
- The load is a rate, "200 a second", not a number of users: a slow server does not lower it, so slowness shows.
- `--baseline report.json` compares with an earlier run: `stats.p95 <= baseline.p95 * 1.1` fails a change that made it 10 % slower.

## The limit and why

**The shape of the load is the runner's flags, not the test.** One test runs as a quick smoke check, a long load and a search for the limit.

Why: a product engineer writes what a user does and what is fast enough; how hard to push is the platform engineers' question, and they ask it with the same test.

## Check it

**Ask the agent:** "run the tests"; a load run itself needs a terminal, so the agent runs it there, or you do (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The tests run a load test once, without its statistics, so it stays a working test between load runs.

## Try it

What would you put in `then` to say "no more than one booking in a hundred is refused"? Answer: [appendix E, 8.4](../appendix/e-answers.md#84-will-it-hold-the-load).

Next: [reading the compiler](5-compiler-messages.md).
