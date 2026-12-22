# Testing in CI

How the acceptance tests of [tests](../02-language/tests.md) run in a pipeline: which drivers, what coverage, how to run only what a change affects, how to spread a large suite, and how to read the report.

## A pipeline

```sh
reasonr fmt --check && reasonr check                        # the model
reasonrd test --affected --base origin/main                 # a pull request: the affected tests, in memory
reasonrd test --driver api,web --coverage ui,transitions,model   # main: everything, through the API and the apps
reasonrd perf smoke                                         # the load tests, briefly
reasonrd test --bench --baseline bench.json                 # each test's when step: ns/op and allocs/op
```

In a project, `reasonr test` with the same flags runs on the platform's engine.

## Drivers

| Driver | Needs | Runs |
|---|---|---|
| `memory` | nothing | the interpreter in process; milliseconds a test |
| `api` | a test-mode server: started in process on `--config`'s stores, or `--url` | each step as an HTTP call, in an ephemeral tenant per test |
| `mcp` | the same | given through the API, each step of when and then as an MCP tool call (a method hidden from agents, `@mcp(hidden)`, through the API) |
| `web` | the same, and Chromium (`reasonrd web install`) | `given` through the test API, the `when` step through the apps' places in a browser; `--artifacts dir` keeps screenshots of failures |
| `mobile` | the same, an Android emulator or an iOS simulator, Appium (`reasonrd mobile install`), the app's build | the `when` step through the apps for phones; see [the apps for phones](../05-modules/mobile.md) |
| `manual` | a person | a checklist page where a person clicks any test through the apps |

`--driver api,web` is a pipeline: each test runs through the API, then through the apps, once per place of its steps. `--driver desktop` runs the web driver through the [desktop shell](../03-engine/interface.md#the-desktop-app) — its proxy in front of the engine, its bridge in the page — on the apps marked `@platforms(…, desktop)`; the system's webview takes no remote control, so the browser stands for it. `--parallel` sets how many tests run at once (the cores by default). `--config engine.yaml` runs the API and web drivers on the platform's real stores, each test in its own tenant of one database.

## Specifications

A project that keeps its specification in [OpenSpec](https://github.com/Fission-AI/OpenSpec)'s form — `openspec/specs/<capability>/spec.md`, the changes under `openspec/changes/<change>/` — has its scenarios as acceptance tests: a scenario's `#### Scenario: <name>` is a `test "<name>"`. `reasonr specs` reads the living specs and the open changes (not the archived ones, nor a removed requirement's scenarios) and fails on a scenario without its test and on a test that names no scenario, so the specification people read and the tests the model passes stay one.

```sh
reasonr specs src                  # the scenarios against the tests, both ways
```

## Coverage

`--coverage` takes any of:

- `ui`: the places of the apps no step went through (with `--driver web`, `--driver mobile` for the apps for phones, `--driver desktop` for the desktop apps);
- `transitions`: the transitions and timeouts of state machines no test made;
- `model`: the public commands and queries no step calls, the events no unit of work raises, the errors no test expects (except `@invariant`).

Make each list empty: an unlisted command is one nobody checked.

## Affected tests

`reasonrd test --affected --base origin/main` runs only the tests a change may affect. The analysis is exact: the compiler hashes every function the test can reach (commands, events, queries, rules, reactions, fakes, the test itself) without positions, so a test is skipped only when nothing it executes changed. A change outside the model (`reasonr.yaml`, `engine.yaml`, the primitives' implementations), a new extension, or a base that does not build runs everything; with `--driver web`, a change of any screen runs everything.

`reasonr impact --format json` prints the selection and why, and `reasonrd test --impact report.json` takes it, so the selection is computed once for every job. A change that adds a feature flag and changes an old test fails the analysis, unless it removes the flag or names the test with `--allow-test-changes` and gives the reason in its commit.

## Workers

```sh
reasonrd test --serve --listen :7070 --driver api,web --format json src > report.json   # the coordinator
reasonrd test-worker --coordinator http://ci-coord:7070 --drivers api --slots 16        # on each CI machine
reasonrd test-worker --coordinator http://ci-coord:7070 --drivers web --slots 4
```

The coordinator makes a job of each test and driver and keeps the queue; workers pull jobs, so faster ones take more and late ones join in. A job is leased while its worker runs it; a lost worker's job goes back to the queue, and after two retries it fails as a `fault`. A worker builds the program from its own copy of the module and checks its hash against the job's. `REASONR_TEST_TOKEN` is their shared secret. The report is a local run's.

## Tours

```sh
reasonrd test --driver web --tours src
```

It plays every tour of the model's apps instead of the tests ([tours and hints](../02-language/tours-and-hints.md)): signed in with the tour's first role in a test tenant, it starts the tour (by the first visit, or from the help menu), and each step's text must show, its node light and *Next* lead on; a step that acts ends the play, its command being a person's.

## The manual driver

```sh
reasonrd test --driver manual --ui pilot-ui/web/dist --notes run.md src
```

It serves a checklist: a tester picks any test, the runner prepares its `given` (or, with `--mode steps`, lets the tester click those too), and the tester clicks each step through the apps and marks it passed or not, with a comment. Each step reads in the words of `reasonr scenarios` — "When the dispatcher, in **Rides**, books a ride: rider name Emma" — with the call under them; a lesson's step leads with its `##` text, and `reasonr check` asks for that text on every `when` step a person takes (W1601) and, in a lesson translated into a language, for its line in that language (W1602). `--ui` serves the apps' own build, and `--notes` writes the run's report with the tester's comments. It is how people accept a release against the same tests the machines run.

## The report

`--format json` prints one object per run (version 1): the models (each with its module and extension), their tests (name, file, line, `passed`, `durationMs`) and each failure:

| `kind` | Means |
|---|---|
| `step` | a `given` step or a `then` query returned errors |
| `missingError`, `unexpectedError` | the `when` step's errors differ from the expected set |
| `missingNotification`, `missingRequest` | an expected notification or request was not sent |
| `mismatch`, `noResult` | a field differs, or the query returned nothing |
| `fake` | a command a fake called returned errors |
| `ui` | the action is not available in the apps: no place, a hidden place, no row |
| `fault` | an execution fault, or a worker that returned nothing |

A failure has its `file` and `line`, its `section`, the `step` as written, `says` (the step by its command's `@title`), `expected`, `actual` and `message`; with several runs, its `run` and `driver`. The coverage lists are `uncovered`, `uncoveredTransitions` and `uncoveredMembers`. `-v` adds each step's outcome. The engine's `AGENTS.md` has the whole format.
