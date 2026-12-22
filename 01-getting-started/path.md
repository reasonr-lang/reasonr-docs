# Your own system, step by step

One path from nothing to a system of your own deployed: each step's commands as they are, the next step starting where the last one left. It takes about half an hour, most of it the tools' first build. You need Go 1.27, Docker and Node.js 26; the last step, Ansible and a virtual machine.

## 1. The tools

```sh
go install github.com/reasonr-lang/reasonr-compiler/cmd/reasonr@latest
```

`reasonr` is the compiler and the project's tool; it installs the engine `reasonrd` for the project in the next step. The editor's extension and the agents' skills are in [install](install.md).

## 2. A project from the template

```sh
reasonr new acme
cd acme
make tools
```

`reasonr new` makes the four parts of a system — the model, the integrations, the interface, the platform — in one repository, pinned to the tools' version; `make tools` installs that version's `reasonr`, `reasonrd` and `reasonr-build` ([a project](project.md)).

## 3. The model on memory

```sh
make dev
```

The engine runs the model in memory, in test mode: open `http://localhost:8080/ui/Desk/`, sign in as anyone, open a ticket and close it. Every change of a `*.rr` file under `model/src` is in the running app at once.

## 4. A command of your own, with its test

Give the ticket in `model/src/contexts/Support/model/ticket.rr` a field of your own — say, its priority — with a command that raises it, its event, and a test in `tests/ticket.test.rr`; then:

```sh
cd model
reasonr fmt -w src
reasonr check
reasonr test --driver memory,api --coverage transitions,model
```

The tests run in memory and through the API, and the report names what they leave uncovered: what `make check` asks of the model.

The [first model](first-model.md) shows a command, an event and a test written; the [language](../02-language/README.md) the rest.

## 5. On PostgreSQL in Docker

Name the platform's image in `model/reasonr.yaml` instead of `reasonrd` from PATH:

```yaml
src: src
platform:
  image: acme-engine:dev
  build: ../platform     # built from the platform's sources when the image is missing
```

```sh
reasonr dev
```

`reasonr dev` builds the image the first time (`make -C ../platform image`) and runs the model on it with a PostgreSQL of its own in Docker (`platform/compose.dev.yaml`): the data survives a change of the model, the app is where it was, and `reasonr test` now runs on the engine production uses.

## 6. Every part checked

```sh
cd ..
make check
```

It checks the model and its tests, the integrations' service, the interface's build and the platform: its image, its configuration against the model and the deployment's description. The project's CI runs the same.

## 7. Deployed

```sh
make -C platform staging
```

It deploys the image to the host of `platform/deploy/environments/staging/inventory.yaml` — a virtual machine with Debian 13 or Rocky Linux 10 that Ansible reaches over SSH; set its address and user there — with PostgreSQL, the monitoring and the integrations' service: [delivery](../04-tools/delivery.md) says how the same description goes to Kubernetes.

The site's CI walks steps 1–6 on a clean machine at every release, so the path stays as written.
