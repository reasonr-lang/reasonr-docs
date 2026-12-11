# Why: tests

## Tests in the language, through public calls only

**Chosen:** acceptance tests are `given`, `when`, `then` scenarios in ReasonR that use only public commands, queries, notifications and requests. **Instead of** tests that reach inside. **Because** one test runs on every driver: in memory, through the API, through the apps, through MCP, by a person. The term "acceptance test" replaced "scenario test" everywhere. (RFC [§27](../06-specification/rfc/27-acceptance-tests.md#27-acceptance-tests); plan 0008, decision 1.)

## Errors checked exactly

**Chosen:** a `when` step's errors must equal the expected set; notifications and requests are "contains"; only the written arguments are compared; an error in `given` fails the test. **Instead of** "contains" everywhere, shorter tests that miss unexpected errors, almost always bugs since an error cancels everything. (Plan 0002, decision 4.)

## Drivers, not engines

**Chosen:** `--driver memory,api,web,…` as a list, the API one more run among a UI step's places; a test chosen by `file:line` or `--run`; every model by default (`--extension` narrows). (Plan 0008, decisions 7–8.)

## Affected tests by compiled functions

**Chosen:** the unit of change is a compiled function and a schema element, hashed without positions; a test's reachability graph through calls, events, reactions, timers and fakes; a full run for anything the analysis does not see; per model; a flag added with an old test changed fails the analysis. **Because** a test is skipped only when nothing it executes changed, so the analysis is exact. (Plan 0014, decisions 1–7; decision 8, a result cache, open.)

## Demos through public commands

**Chosen:** a demo fills a tenant through public commands only, with its own time offset per request. **Because** demo data as consistent as production's: events, projections, uniqueness, sensitive data, timers. (RFC [§27.5](../06-specification/rfc/27-acceptance-tests.md#275-demo-scenarios).)

## Load tests as tests

**Chosen:** a performance test is a `test` in a `*.perf.rr` file: `given` fills once, `when` is one user's path run by many virtual users, `then` is boolean expressions over `stats` and `baseline`; the profile is runner flags; the load is an open model; microbenchmarks and distributed load later. **Because** no new constructs, and latencies a slow server cannot hide. (Plan 0017, decisions 1–9.)

## Workers

**Chosen:** a coordinator that queues test-and-driver jobs; workers that pull them with leases; HTTP and a shared token; one process as a special case, so the report is one; workers as a CI matrix; only affected tests queued. (Plan 0018, decisions 1–7.)

## The manual driver

**Chosen:** the checklist is a page of the engine's test mode; values a person enters differently tick with a warning and the checks decide; a run is made from names, files or `--affected`; a step through another place is allowed and reported; "everything up to `when`" by default, "step by step" by choice, a run button on every step. **Because** people accept a release against the tests the machines run. (Plan 0036, M1–M5.)

## Example models with tests

**Chosen:** the RFC's example models carry their tests, kept in sync from the RFC. (Plan 0002, decision 9; plan 0007, decisions 3, 8.)
