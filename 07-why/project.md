# Why: the project and its tools

## A project of four parts

**Chosen:** a system is a model, integrations, an interface and a platform, each with its own people and repository; the product engineer orders what the model cannot say from the part that owns it; the other parts read the model and never edit it. **Because** the model is the largest layer, and its people need no other language. (RFC [§1](../06-specification/rfc/01-summary.md#1-summary); plan 0007, decisions 5, 6, 10, 11; plan 0020, decision 2.1.5.)

## The layout of a model

**Chosen:** `src/` in every part; bounded contexts in `contexts/`, apps in `apps/` above them, shared primitives in `primitives/`, traits in `traits/`, extensions in `extensions/`; screens in the context whose methods they bind; a test in the context of its `when` step; folders inside a context only group files, a file's suffix says what it is. (Plan 0008, decision 3; plan 0009, decisions 8, 9, 21, refined by plan 0011; RFC [§23](../06-specification/rfc/23-project-parts-and-directories.md#23-project-parts-and-directories).)

## reasonr.yaml and the project's engine

**Chosen:** `reasonr.yaml` names the sources and the engine the model runs on (a platform image, its sources, or a command); `reasonr test` and `reasonr dev` start that engine, so the tests run on what production runs; the platform puts its debug environment into its image. **Because** a product engineer never needs to know which engine the project runs on. (Plan 0008, decisions 4–6.)

## The engine's commands are the engine's

**Chosen:** commands that need the engine (`test`, `check`, `openapi --integrations`) are `reasonrd`'s; building a program from a model is the compiler's. **Because** a platform's own `reasonrd` runs the tests on its own adapters. (Plan 0007, decision 2.)

## Modules without a root, adapters as modules

**Chosen:** a Go module per part and per adapter with third-party libraries, linked locally by `go.work`, never by `replace`, so every one installs with `go install …@version`. (Plan 0007, decisions 4, 7, 9, 12.)

## UI tools in the base engine

**Chosen:** `reasonr-ui` (test, dev with a proxy and the primitives page, build, types) with its own Vite and Vitest configuration. (Plan 0008, decision 9.)

## Developing an integration against the model

**Chosen:** `reasonrd dev --integrations System=url` runs the named systems on the real service and the rest on fakes, with a signing key generated per run. (Plan 0008, decision 10.)

## A compiler that explains

**Chosen:** `explain`, `graph`, `states`, `pii`, `extract`, `impact` and diagnostics with fixes, in the compiler, with no engine. **Because** a model is read by people and agents more than it is written, and the compiler knows it best. (RFC [§33](../06-specification/rfc/33-tools.md#33-tools).)

## Documentation and plans where they belong

**Chosen:** each repository keeps the plans of what it holds; finished plans stay as the record of their decisions; this documentation collects them by topic. (Plan 0020, decisions 2.1.7 and 2.2.3; plan 0037.)
