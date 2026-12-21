# A project

A real system is four parts, each with its own people and usually its own repository. The pilot, a taxi company's dispatch service, is the example: [pilot-docs](https://github.com/reasonr-lang/pilot-docs) walks through it.

| Part | Who writes it | What it is | The pilot's |
|---|---|---|---|
| **The model** | Product engineers, with agents | The business logic, the screens, the tests, the demo data | `pilot-model` |
| **The integrations** | Integration developers | A service that answers the model's external systems: payments, maps, phones | `pilot-integrations` |
| **The interface** | UI developers | The implementations of the model's own primitives, its design systems | `pilot-ui` |
| **The platform** | Engine developers | The engine's build with its adapters, its configuration, the image the model runs in, the deployment | `pilot-platform` |

The model is the largest part, and its people need no other language. When a feature lacks something the model cannot say (a primitive, a system, an engine capability), the product engineer **orders** it from the part that owns it, and the model declares what it needs: a `primitive`, an `external` system, a native function. The other parts read the model and never edit it.

## Start a project

`reasonr new` makes the four parts from the template, each with its Makefile, its CI and a README for its people:

```sh
reasonr new acme            # one repository: acme/model, acme/integrations, acme/ui, acme/platform
reasonr new --split acme    # four repositories: acme/acme-model, acme/acme-integrations, acme/acme-ui, acme/acme-platform
```

One repository suits a small team that changes the parts together; four suit parts with their own people and their own releases, as the pilot has. With four, each part finds the model next to it (`../acme-model`), or `make deps` checks it out by `MODEL_REPO` and `MODEL` (the address comes from `--remote`). `--title` is the name people read, `--module` the prefix of the Go modules, `--no-git` skips `git init`.

What the template holds, ready to run:

| Part | What is in it |
|---|---|
| the model | one bounded context, `Support`: staff open and close tickets; an external system, `Notifier`, with its fake; tests that cover the model; a demo; an app; `.mcp.json` for the agent's tools and `AGENTS.md` |
| the integrations | a Go service that answers `Notifier` by the engine's contract: it checks the engine's JWT and answers with a command; its tests, one of them on `reasonrd dev` with the model |
| the interface | the catalog `web/catalogs/default` over the standard one, with an own `Tag` and its test; the app for phones in `mobile/` with its catalog (`Tag` again); the primitives' interfaces generated from the model |
| the platform | the engine's manifest for `reasonr-build`, `engine.yaml` for production, the debugging environment, the image's Dockerfile |

```sh
cd acme/model
make tools    # reasonr and reasonrd of the compiler's version
make dev      # the model with its apps: http://localhost:8080/ui/Desk/
make check    # the layout, the checks, the tests
```

The versions are the compiler's: a project made by `reasonr` 0.7.11 pins 0.7.11 everywhere. Replace the `Support` context with your own; the other parts follow the model.

## The model's directory

```text
reasonr.yaml          the project: its sources, the modules, the engine it runs on
reasonr.lock          the modules' versions and sums (reasonr mod download)
src/
  contexts/<Context>/ a bounded context: its model, ACLs, screens, primitives, tests, fakes, texts
  apps/<App>/app.rr   an app: who signs in, its menu
  primitives/         the primitives every context shares
  traits/             the traits every context includes
  extensions/<name>/  a tenant's extension of the model
  api/                the published API's contract and versions
```

Inside a context, folders only group files, and a file's suffix says what it is: `order.rr` is model, `ordering.acl.rr` an ACL, `order.test.rr` tests, `payments.fake.rr` a fake, `week.demo.rr` demo data, `peak.perf.rr` a load test, `texts.de.rr` a translation. The convention is `context.rr`, `model/`, `screens/`, `primitives/`, `acl/`, `tests/`, `demo/`, `perf/` and `i18n/`. A model without `contexts/`, `apps/` and `primitives/` is flat, like [the first model](first-model.md): one unnamed context.

## reasonr.yaml

```yaml
src: src
platform:
  image: fareline-engine:0.7.11
requires:
  github.com/reasonr-lang/reasonr-auth: v0.7.11
  github.com/reasonr-lang/pilot-geo: v0.7.11
```

- `src` is the sources' directory. Without a path, `reasonr check`, `fmt` and `build` take it.
- `platform` is the engine the model runs on: an `image` the platform publishes, the platform's sources to `build` it, or a `command` (`reasonrd` from `PATH` by default). `reasonr test` and `reasonr dev` run the model on it, so the tests run on the engine production uses, with its native modules and adapters.
- `requires` are the modules: their contexts, apps and primitives join the project. `replace` maps a module to a local directory while it is being changed.

```sh
reasonr mod download       # the modules into the module cache and reasonr.lock
reasonr check              # every model: the base one and each extension
reasonr test               # the tests on the project's engine
reasonr dev                # the platform's debug environment: its databases, the engine in test mode
```

`reasonr dev` on a platform image starts what the image's debug environment names, such as PostgreSQL and the engine, so data survives a change of the model.

## How the parts meet

- **The model and the integrations** meet at the integration contract: `reasonrd openapi --integrations src` prints the HTTP API the integration service implements. In tests a fake (`*.fake.rr`) stands for each system; `reasonrd dev --integrations System=url` runs a system on the real service. See [external systems](../02-language/external-systems.md).
- **The model and the interface** meet at the primitives' props: `reasonr build --ui-types` generates the TypeScript types of the model's own primitives, and the UI part implements them. See [primitives](../02-language/primitives.md).
- **The model and the platform** meet at the schema: the engine's build must link what the model declares (its native modules), and `reasonrd check --config engine.yaml src` checks the configuration against the model. See [the engine](../03-engine/README.md).

Each part pins the versions of the others it is built against, and a release moves them together.

Next: [the language](../02-language/README.md).
