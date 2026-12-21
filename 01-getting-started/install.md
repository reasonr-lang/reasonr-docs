# Install

ReasonR is two command-line tools:

- **`reasonr`**, the compiler. It checks and formats a model, explains it, draws it and manages its API contract. It needs no engine.
- **`reasonrd`**, the standard engine. It runs a model: the acceptance tests in memory, a local server with the API and the interface, a production server with real stores.

Both are Go programs. With Go 1.27.4 or later:

```sh
go install github.com/reasonr-lang/reasonr-compiler/cmd/reasonr@v0.7.11
go install github.com/reasonr-lang/reasonr-dist/cmd/reasonrd@v0.7.11
```

They go to `$(go env GOPATH)/bin`, which should be on `PATH`. Keep the two at the same version: the engine builds the model with the compiler it was released with.

`reasonrd` also comes built, for linux (amd64, arm64) and macOS (arm64), from the [releases of reasonr-dist](https://github.com/reasonr-lang/reasonr-dist/releases) with their `SHA256SUMS`, and as the image `ghcr.io/reasonr-lang/reasonrd`. A built `reasonrd` can load binary plugins; see [plugins](../03-engine/README.md).

`reasonrd test --driver web`, which runs the tests through the interface in a browser, needs Chromium once:

```sh
reasonrd web install --with-deps
```

## The editor

The VS Code extension highlights the language, shows the compiler's errors as you type, completes names, goes to a declaration and formats on save. It runs `reasonr lsp`, so `reasonr` must be on `PATH`. It is built from the compiler's repository:

```sh
git clone https://github.com/reasonr-lang/reasonr-compiler && cd reasonr-compiler/vscode
npm install && npm run package
code --install-extension reasonr-*.vsix
```

The setting `reasonr.server.path` names another `reasonr`.

Any editor with the Language Server Protocol can run `reasonr lsp` the same way. See [the editor](../04-tools/README.md).

## Skills for agents

Most models are written together with an AI agent. The repository [reasonr-skills](https://github.com/reasonr-lang/reasonr-skills) holds the skills an agent loads for a task: writing a model, its access, its state machines, its tests, its interface, an integration. Copy the skills into your agent's skill directory (for Claude Code, `.claude/skills/` of the project). The compiler's `AGENTS.md` describes the agent's work loop: format, check, fix by the diagnostics' own fixes, test.

## The modules a project uses

A project names the modules it needs in `reasonr.yaml`, and `reasonr mod download` fetches them (see [a project](project.md)). Nothing else is installed by hand: the standard `reasonrd` has the engine's adapters for PostgreSQL, MongoDB, Kafka and Vault, and the web interface.

Next: [a first model](first-model.md).
