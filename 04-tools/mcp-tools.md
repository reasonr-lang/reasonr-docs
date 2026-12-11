# The tools over MCP

An agent in a chat or an editor checks, tests and runs a model through the **tools server**: `reasonrd mcp --dev` speaks MCP, the Model Context Protocol, on its standard input and output, and gives the agent the same tools the terminal has. Whoever works without a terminal asks the agent in words: "check the model", "run the tests", "start it so I can look". RFC [§31.3.2](../06-specification/rfc/31-the-default-engine-implementation.md#3132-mcp--the-interface-for-agents).

This is not [the model's own MCP](../03-engine/mcp.md), which serves a deployed model to its users' agents; the tools server serves a model's authors.

## Connect it

`reasonrd` must be installed ([install](../01-getting-started/install.md)). The server takes the model's folder: a project's folder with `reasonr.yaml` (it works on the project's sources), or a folder of `*.rr` files.

**Claude Code**, in the project's folder:

```sh
claude mcp add --scope project reasonr -- reasonrd mcp --dev .
```

`--scope project` writes `.mcp.json` into the project, so everyone who opens it gets the tools.

**Claude Desktop**: Settings, Developer, Edit Config opens `claude_desktop_config.json`; add the server with the full path to the project, and restart the app:

```json
{
  "mcpServers": {
    "reasonr": {
      "command": "reasonrd",
      "args": ["mcp", "--dev", "/Users/anna/clinic"]
    }
  }
}
```

**Cursor**: `.cursor/mcp.json` in the project, the same `mcpServers` as above with `"."` for the folder.

**VS Code** (with an agent such as Copilot's): `.vscode/mcp.json` in the project:

```json
{
  "servers": {
    "reasonr": {
      "type": "stdio",
      "command": "reasonrd",
      "args": ["mcp", "--dev", "${workspaceFolder}"]
    }
  }
}
```

When an app cannot find `reasonrd`, write its full path, which `which reasonrd` prints.

**A platform's own engine.** A platform that builds its own engine, with its natives and adapters, gives you its binary instead of `reasonrd` (the platform team names it, or `platform.command` of `reasonr.yaml`): write that name in place of `reasonrd`. Its tools are the same, and its tests and dev server run with the platform's modules.

**Options.** `--config engine.yaml` runs the dev server and the tests with that configuration instead of everything in memory; `--ui dir` serves an own build of the web runtime (a platform's primitives). Both are set when the server is connected; an agent cannot change them.

## Check the connection

Ask the agent "which reasonr tools do you have?": it lists the tools below. Then "check the model": it calls `check` and says "no errors, no warnings", or what to fix. An agent that does not see the tools: restart the app, and check that the command runs in a terminal, `reasonrd mcp --dev .` (it waits for input; Ctrl-C ends it).

## The tools

| Tool | What it does | In the terminal |
|---|---|---|
| `check` | the model's errors and warnings: file, line, code, message, and the fix's edits | `reasonr check` |
| `format` | the canonical layout of every file; lists the files it changed | `reasonr fmt -w` |
| `explain_code` | a diagnostic code explained, with an example and its fix | `reasonr diag explain` |
| `explain` | who may call a method, what it checks and changes; a type's members | `reasonr explain` |
| `docs` | the guide for agents of this version: rules, recipes, the cheat sheet | `reasonr docs` |
| `test` | the tests, each one's result; drivers, a name filter, coverage | `reasonrd test` |
| `impact` | the tests a change from a git base may affect | `reasonr impact` |
| `states`, `graph` | the state machines, the links of a type, an app or the contexts, as diagrams | `reasonr states`, `reasonr graph` |
| `sensitive` | where the sensitive data is and where it goes | `reasonr sensitive` |
| `dev_start`, `dev_status`, `dev_stop` | the model on this computer, in memory, reloaded on change; the addresses of its apps | `reasonrd dev` |
| `demo_list`, `demo_load` | the demo scenarios, and one loaded into the running model | `reasonrd demo` |
| `manual_test` | a manual run of chosen tests: the checklist's address, then the report | `reasonrd test --driver manual` |

## What it may do

The server works on the one folder it was started with and writes only there, and only when `format` lays out its files; the agent edits files with its own tools, as it always does. The dev server and the checklist listen on this computer only. There is no tool to deploy, migrate a database or release: those stay with people, in the terminal and in CI.

## Why

- [The tools over MCP](../07-why/integrations.md#the-tools-over-mcp): a product engineer works in words, and the tools answer in data.
