# 4. Tools

Two command-line tools do everything, and an agent reaches the same through [the tools over MCP](mcp-tools.md): **`reasonr`**, the compiler, which needs no engine, and **`reasonrd`**, the engine, which runs a model. The pages here go by task; the generated references list every flag.

1. [The compiler](compiler.md): checking, formatting, explaining and drawing a model; its API contract; its flags; its modules.
2. [The engine's commands](engine-commands.md): running a model locally and in production; tests, demos, load; operations.
3. [The editor](editor.md): the VS Code extension and the language server.
4. [Testing in CI](testing.md): drivers, coverage, affected tests, workers, the manual driver, the report's format.
5. [Agents](agents.md): the skills, the work loop, the JSON of diagnostics, MCP.
6. [The tools over MCP](mcp-tools.md): connecting an agent in a chat or an editor to the tools, for work without a terminal.
7. [Training](training.md): lessons and courses, the exam and the questions the model makes, instructions with videos from the lessons, the apps' assistant.
8. [Delivery](delivery.md): the environments, the three ways to deploy, the pipelines, updating, the backups and the restores (`reasonr-deploy`).
9. [Debugging and operating](debugging.md): the call journal and replay, correcting a record, a search and a call as someone, the debugger, what production never used, tests as scenarios, the model for an agent.

**References,** generated from the release:

- [reasonr](reference/reasonr.md): every command and flag of the compiler;
- [reasonrd](reference/reasonrd.md): every command and flag of the engine;
- [diagnostics](../06-specification/diagnostics.md): every code, with its example and fix.

## Exit codes

| Code | `reasonr check` | `reasonrd test` |
|---|---|---|
| 0 | no errors (warnings allowed) | every test passed |
| 1 | the model has errors | failures, or the model has errors |
| 2 | a fault: wrong flags, no files, an input error | a fault |
