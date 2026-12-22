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

Both also come built, for linux (amd64, arm64) and macOS (arm64), from the releases of [reasonr-compiler](https://github.com/reasonr-lang/reasonr-compiler/releases) and [reasonr-dist](https://github.com/reasonr-lang/reasonr-dist/releases) with their `SHA256SUMS`, and `reasonrd` as the image `ghcr.io/reasonr-lang/reasonrd`. A built `reasonrd` can load binary plugins; see [plugins](../03-engine/README.md).

`reasonrd test --driver web`, which runs the tests through the interface in a browser, needs Chromium once:

```sh
reasonrd web install --with-deps
```

## The editor

The VS Code extension highlights the language, shows the compiler's errors as you type, completes names, goes to a declaration, formats on save, runs the tests from the test explorer and debugs a model.

**From the Marketplace.** In VS Code, open Extensions (`Ctrl+Shift+X`, `Cmd+Shift+X` on a Mac), search for **ReasonR** (publisher `reasonr`) and press Install; or from a terminal:

```sh
code --install-extension reasonr.reasonr
```

In VSCodium, Cursor and the other editors on VS Code, it is the same extension from Open VSX. Its version is the framework's.

**The tools come with it.** When `reasonr` and `reasonrd` are not on `PATH`, the extension offers to download them, the versions of its own, from the releases of [reasonr-compiler](https://github.com/reasonr-lang/reasonr-compiler/releases) and [reasonr-dist](https://github.com/reasonr-lang/reasonr-dist/releases) — for linux (amd64, arm64) and macOS (arm64) — checks each archive against its release's `SHA256SUMS`, and puts them first on the `PATH` of the editor's terminals. On another platform, or to keep your own, install them with Go as above; the settings `reasonr.server.path` and `reasonr.test.command` name others.

Any editor with the Language Server Protocol can run `reasonr lsp` the same way. See [the editor](../04-tools/README.md).

## Skills for agents

Most models are written together with an AI agent. The repository [reasonr-skills](https://github.com/reasonr-lang/reasonr-skills) holds the skills an agent loads for a task: writing a model, its access, its state machines, its tests, its interface, an integration. Copy the skills into your agent's skill directory (for Claude Code, `.claude/skills/` of the project). The compiler's `AGENTS.md` describes the agent's work loop: format, check, fix by the diagnostics' own fixes, test.

## The modules a project uses

A project names the modules it needs in `reasonr.yaml`, and `reasonr mod download` fetches them (see [a project](project.md)). Nothing else is installed by hand: the standard `reasonrd` has the engine's adapters for PostgreSQL, MongoDB, Kafka and Vault, and the web interface.

Next: [a first model](first-model.md).
