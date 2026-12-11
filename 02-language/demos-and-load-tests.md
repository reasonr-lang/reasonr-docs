# Demos and load tests

The steps a test uses to make its state also fill a tenant with demo data and drive a load test. A **demo** loads plausible data into a tenant through public commands only, so it is as consistent as real data. A **performance test** runs a user's path with many virtual users and checks the latencies. RFC [§27.5](../06-specification/rfc/27-acceptance-tests.md#275-demo-scenarios), [§27.6](../06-specification/rfc/27-acceptance-tests.md#276-performance-tests).

## Demos

```rr test
role dispatcher

aggregate Ride
  id uuid
  rider string
  bookedAt timestamp

  @create
  command(dispatcher) Book(riderName string)
    booked(name: riderName, at: now)

  event booked(name string, at timestamp)
    rider = name
    bookedAt = at

# file: week.demo.rr
## A week of rides: ten a day
demo "A week of rides"
  clock(-7d)
  for day in range(7)
    for i in range(10)
      let r = new Ride.Id
      [r].Book(riderName: faker.name()).as(dispatcher)
      clock(+2h)
    clock(+4h)
```

- **`demo "Name"`** in a `*.demo.rr` file; its body is the steps, as a test's `given` without the word. A demo file holds only demos, and `when` and `then` belong to tests (E0805).
- Loops, `faker` and `clock(…)` work as in tests: `clock(-7d)` at the start makes the data a week old. A demo calls external systems' answers itself, as their roles.
- **`reasonrd test` runs every demo in memory** with the tests, so a demo that breaks is a failure, not a surprise at the showcase.

```sh
reasonrd demo list
reasonrd demo load "A week of rides" --tenant demo --config engine.yaml
reasonrd demo load "A week of rides" --tenant demo --url https://staging.example.com --repeat 4 --parallel 4
```

`--repeat` runs the demo again with another seed, `--parallel` runs several at once; `--config` starts the engine in process, `--url` uses a running one.

**Time is the demo's, not the tenant's.** The loader sends every request with its offset (`Reasonr-Time-Offset: -7d`): `now` is the current time plus the offset for that request alone, and a timer set "a week ago" for 60 seconds fires 60 real seconds later. Only a test-mode server or a tenant with `demo: true` in `engine.yaml` accepts the offset; production answers 400.

## Load tests

```rr continue test
# file: peak.perf.rr
## The peak hour: dispatchers book rides while others look at the board
test "Peak hour"
  given
    for i in range(100)
      let r = new Ride.Id
      [r].Book(riderName: faker.name()).as(dispatcher)
  when
    let r = new Ride.Id
    [r].Book(riderName: faker.name()).as(dispatcher)
  then
    stats.p95 < 100ms
    stats.errors == 0
```

- A **performance test** is a `test` in a `*.perf.rr` file. `given` fills the system once. `when` is one user's path of several steps (commands, queries, `let`), which the runner runs with many virtual users, each with its own `let`, `new` and `faker`.
- **`then` holds conditions over `stats`** and the baseline run `baseline`: `p50`, `p90`, `p95`, `p99`, `max` (latencies), `rate` (paths a second), `calls`, `errors` (faults), `rejected` (business errors), and `stats.of(Ride.Book).p99` for one method. A check with `baseline` is skipped without one; a 10 % regression is `stats.p95 * 10 <= baseline.p95 * 11`.
- `reasonrd test` runs a performance test once (`given` and one path) without its checks, so it stays a working test.

The load's shape is the runner's flags, not the language:

| Mode | Profile |
|---|---|
| `reasonrd perf smoke` | 20 paths a second for a minute: a check on every change |
| `reasonrd perf load --rate 300/s --duration 15m --ramp 2m` | the expected load: does the system hold it |
| `reasonrd perf capacity` | the rate in steps of ×1.5: the highest at which `then` holds |

The load is an open model: paths start on schedule at the rate, so a slow server neither lowers the load nor hides its latency. The server is a test-mode server on the `--config` stores, or `--url`, with an ephemeral tenant per test. The report (`--format json`) is also the next run's `--baseline`; exit code 1 means a `then` check failed.

## Why

- [Demos through public commands](../07-why/tests.md#demos-through-public-commands): demo data as consistent as production's.

## In the guide

For product engineers, by task: [8.3. Demo data](../08-guide/8-quality/3-demo-data.md), [8.4. Will it hold the load](../08-guide/8-quality/4-load.md).
