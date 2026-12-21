# Agents

Most of a model is written with an AI agent, and the language is shaped for it: a mistake an agent makes is a diagnostic with a fix, not a bug in production ([why](../07-why/README.md)). This page is what an agent, and the person working with it, needs.

## The skills

The repositories [reasonr-skills](https://github.com/reasonr-lang/reasonr-skills) and `reasonr-ux-skills` hold skills: a directory each with `SKILL.md` and its references, which an agent loads when its description fits the task.

| Skill | Teaches |
|---|---|
| `reasonr-model` | writing a model: contexts, aggregates, commands, events, errors, queries; the work loop |
| `reasonr-syntax` | the style of the code |
| `reasonr-access` | roles, actors, configurable roles, scopes |
| `reasonr-acl` | linking bounded contexts |
| `reasonr-state-machine` | life cycles as machines, and their tests |
| `reasonr-tests` | acceptance, demo and load tests; fakes; drivers; coverage |
| `reasonr-ui` | apps and screens from primitives |
| `reasonr-primitive` | ordering and implementing a primitive |
| `reasonr-integration` | integration services |
| `reasonr-signin` | people's sign-in with the authentication module |
| `reasonr-native` | native modules |
| `reasonr-feature` | changing the framework itself |
| `reasonr-rewrite` | porting a legacy system to ReasonR |

Copy them into the agent's skill directory (for Claude Code, `.claude/skills/` of the project). A skill points to this documentation for the rules, so the agent and the person read the same text.

## The pack: reasonr docs

The compiler carries the documentation an agent needs, matched to its own version: `reasonr docs` lists the topics (the index, in the `llms.txt` form), `reasonr docs <topic>` prints one, `reasonr docs --all` all of them (the `llms-full.txt` form):

| Topic | What it holds |
|---|---|
| `loop` | the work loop below, in short |
| `rules` | the rules an agent must keep, each with its reason in a line |
| `recipes` | the usual tasks, each with its construct, a model that builds and its limits; the same tasks as the guide's [appendix A](../08-guide/appendix/a-i-want-to.md) |
| `process` | where an agent stops for people, and what it orders from them: a primitive, an integration, a platform change |
| `cheatsheet` | [the cheat sheet](../02-language/cheatsheet.md) |

The compiler's tests build every recipe. The skills read the pack instead of repeating it. Whether the pack teaches is measured by [the evaluations](../evals/README.md): tasks on the guide's clinic with tests the agent does not see.

## The work loop

1. Edit the `*.rr` files.
2. `reasonr fmt -w`.
3. `reasonr check --format json`. For each error: apply its `fixes` as they are, or read `reasonr diag explain <code>`.
4. Repeat until `reasonr check` exits with 0, then read every warning.
5. `reasonrd test --format json` (in a project, `reasonr test`); while editing, `--affected`. A failure is either the model's logic or the test's expectation: rerun it with `-v` (`reasonrd test -v file.test.rr:<line>`) to see each step's errors, notifications and requests.
6. With an API contract, `reasonr check` compares with the released versions: rename with `@was`, give a new parameter a default.

## Diagnostics as JSON

`reasonr check --format json` prints one object (version 1):

```json
{
  "version": 1,
  "diagnostics": [
    {
      "code": "W1240",
      "severity": "warning",
      "file": "contexts/Ordering/order.rr",
      "range": { "start": { "line": 412, "column": 7 }, "end": { "line": 415, "column": 60 } },
      "message": "no index to search Order by: add index byCustomer(customer, desc(placedAt))",
      "fixes": [
        { "message": "add the index",
          "edits": [ { "file": "contexts/Ordering/order.rr",
                       "range": { "start": { "line": 18, "column": 1 }, "end": { "line": 18, "column": 1 } },
                       "text": "  index byCustomer(customer, desc(placedAt))\n" } ] }
      ]
    }
  ]
}
```

Positions count from 1, columns in characters, the end is exclusive. A fix's edits apply together; after applying, check again, as the other positions may have moved. A fix without edits is a hint to apply by hand.

## What an agent cannot break

The compiler and the engine stop the mistakes an agent is most likely to make:

| A mistake | Stopped by |
|---|---|
| a change applied halfway | a unit of work is all or nothing |
| a charge sent before the change committed | requests leave after commit |
| state changed around the rules | fields change only in events |
| a `null` dereference, a missing record | optionals checked by the compiler; `[x]?.cmd()` |
| mixed-up arguments or identifiers | arguments by name, nominal identifiers |
| duplicates | uniqueness declared and enforced |
| sensitive data in the clear or in a log | `@sensitive`, the leak check, encryption |
| a full scan, a million rows | searches through indexes (W1240), pages and `limit ≤ 100` |
| internal state exposed | queries return values only |
| a public method with no access check | access in the model, visibility by name |
| one customer's change breaking another | extensions isolated, base tests run for each |

What remains is the business logic itself, which tests, `reasonr explain` and review check.

## MCP

An agent with no terminal, in a chat or an editor, reaches the tools themselves through [the tools over MCP](mcp-tools.md): `reasonrd mcp --dev .` gives it `check`, `format`, `test`, `dev_start` and the rest.

An agent can also **use** a running model through its [MCP server](../03-engine/mcp.md): `reasonrd mcp --stdio --as actor=Customer:<id> src` on a developer's machine, or `/mcp` of a deployment with the person's sign-in. It is how an agent tries what it built, as a user would.
