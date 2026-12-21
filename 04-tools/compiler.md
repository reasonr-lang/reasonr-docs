# The compiler

`reasonr` checks a model and tells about it. It needs no engine and no database, so it runs anywhere: an editor, an agent's loop, CI. In a project directory (with `reasonr.yaml`) a command without a path takes the project's sources. Every flag is in the [reference](reference/reasonr.md).

## Check and format

```sh
reasonr check                         # every model: the base one and each extension
reasonr check --extension acme        # one model (base: the base model only)
reasonr check --format json           # the diagnostics for agents and tools
reasonr check --against old.json      # can this model read the data of the version whose schema is old.json
reasonr check --against-ui v1.4.json  # can the apps of that release (reasonr build --dump-ui) draw its screens
reasonr fmt -w                        # the canonical format; --check fails on a file that is not
reasonr fmt --migrate -w              # rewrite the v0.2 syntax (E0022)
reasonr diag explain E0503            # a code: what it means, an example, the fix
```

A diagnostic is a code, a place and a message; many carry **fixes**, text edits an editor or an agent applies as they are. The [diagnostics](../06-specification/diagnostics.md) list every code. Warnings do not fail a check but almost always point at a mistake.

## Understand a model

| Command | Gives |
|---|---|
| `reasonr explain Order.Cancel` | a method in words: who may call it, what it checks and with which errors, what it does in order, who calls it |
| `reasonr explain Order` | the whole type |
| `reasonr explain Dispatch.RidePage` | where each argument and target of a screen's nodes comes from |
| `reasonr graph [--entity Order] [--format mermaid\|dot]` | commands, events, calls, timers, requests and projections: an event-storming board from code |
| `reasonr graph --contexts` | the context map: the ACLs between bounded contexts |
| `reasonr map [--surface C,…] [--files C] [--find "…"]` | the model for an agent in three levels: the map, the contexts' surfaces, their files; a search ([debugging](debugging.md#the-model-for-an-agent)) |
| `reasonr mcp --dev` | the same, a command's callers, an entity's tests, the scenarios and the unused as an MCP server's tools |
| `reasonr scenarios [--lang de] [--format md\|gherkin\|json]` | the tests in words, to read and approve ([debugging](debugging.md#tests-as-scenarios)) |
| `reasonr tour draft --from "<lesson>"` | a tour from a lesson's steps, to edit ([tours](../02-language/tours-and-hints.md#from-a-lesson)) |
| `reasonr usage import report.json` | the usage report kept in the module: the editor greys what production never used |
| `reasonr texts export --lang es [--app App,…] [--format json\|xliff]` | what a language misses, for a translator or an agent ([texts](../02-language/texts.md#translating)) |
| `reasonr texts import es.json` | the translations into the texts files and `texts.lock` |
| `reasonr texts check --lang es` or `reasonr check --texts es [--texts-app App]` | fails on a text missing or stale |
| `reasonr graph --app Taxi` | an app's screens and navigation |
| `reasonr states [Type]` | the state machines as diagrams |
| `reasonr specs` | the OpenSpec specification traced to the tests: a scenario without its test, a test that names no scenario ([testing](testing.md#specifications)) |
| `reasonr check --suggest-sensitive --presidio URL` | the parameters not marked whose test and demo values look personal to Presidio's analyzer |
| `reasonr sensitive` | the sensitive data map: fields and parameters by subject, where values go, where a subject is forgotten |
| `reasonr extract Dispatch` | what changes if a bounded context runs as its own process |
| `reasonr feature list` | the feature flags: their date, age, readers and tests |

## Change a model safely

| Command | Gives |
|---|---|
| `reasonr impact [--base origin/main]` | the tests a change may affect, and through which functions ([affected tests](testing.md#affected-tests)) |
| `reasonr feature remove tips [--off]` | removes a rolled-out flag, keeping one branch |
| `reasonr api publish\|unpublish\|release\|deprecate\|retire\|openapi\|list` | the API contract ([the API contract](../03-engine/api-contract.md)) |
| `reasonr ui eject App` | the layout an `@auto` app builds, as source to edit |

## Build

| Command | Gives |
|---|---|
| `reasonr build -o model.bin` | the built program, which the engine loads without compiling |
| `reasonr build --dump-schema` | the schema the engine sees, for `--against` |
| `reasonr build --dump-ui` | the interface program: apps, screens, places, types |
| `reasonr build --ui-types [--ui-dir types]` | the TypeScript props of the primitives' implementations |
| `reasonr build --dump-ir`, `--dump-bytecode`, `--dump-impact` | the compiler's insides, for debugging it |

## Projects and modules

```sh
reasonr new acme         # a project from the template: the model, the integrations, the interface, the platform; --split for four repositories
reasonr mod download     # the required modules into the module cache, reasonr.lock
reasonr mod verify       # the cache against reasonr.lock
reasonr test             # the tests on the project's engine (reasonr.yaml's platform)
reasonr dev              # the platform's debug environment
reasonr lsp              # the language server, for editors
reasonr fix --move-owner # a project made before 0.8.0 moved to github.com/reasonr-lang and @reasonr
```

Release 0.8.0 moved the framework from `github.com/tycheg` to the organization `github.com/reasonr-lang` and its npm packages from `@tycheg/reasonr-core` to `@reasonr/core`: `reasonr fix --move-owner` rewrites a project's `reasonr.yaml`, its integrations' `go.mod`, imports and sums and its `package.json` and sources (`-n` lists the files first); then `go mod tidy`, `npm install` and `reasonr mod download`. The versions released before stay where they were.

`reasonr new` is described in [a project](../01-getting-started/project.md#start-a-project). `reasonr test` and `reasonr dev` run `reasonrd` (or the platform's image) with the project's sources, passing their flags on: a product engineer never needs to know which engine the project runs on.

## Why

- [A compiler that explains](../07-why/project.md#a-compiler-that-explains): the model is read by people and agents more than it is written.
