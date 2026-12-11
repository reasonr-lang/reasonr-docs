# ReasonR documentation

ReasonR is a language for business logic and an engine that runs it. A **model** says what a system does: its entities, commands, events, queries, timers, integrations and screens. The **engine** does the rest: storage, transactions, the API, the user interface, calls to other systems, encryption and tenants. Product engineers write the model, often together with an AI agent. Developers write what the model orders from them: the engine's adapters, the integrations and the interface's primitives.

This documentation describes the release the [Makefile](Makefile) names (`COMPILER`, `REASONR`); `main` is that release with what is coming. A version's documentation is its tag, `vX.Y.Z`. The Russian translation is the repository `reasonr-docs-ru`, page for page.

## The parts

| Part | For whom | What is in it |
|---|---|---|
| [1. Getting started](01-getting-started/README.md) | Everyone | Install the tools, write a first model and its tests, run it with its interface; the four parts of a project |
| [2. The language](02-language/README.md) | Product engineers, agents | A page per feature of the language: what it is for, an example, how it behaves, how the engine runs it |
| [3. The engine](03-engine/README.md) | Architects, engine developers, operators | The engine kinds and stores, `engine.yaml`, the HTTP API and its contract, MCP, integrations, sign-in, operations, scale |
| [4. Tools](04-tools/README.md) | Everyone | `reasonr` and `reasonrd` by task, the editor, the test drivers and coverage, load tests, the skills for agents |
| [5. Modules](05-modules/README.md) | Architects, product engineers | Every standard module: what it gives and how it is configured |
| [6. The specification](06-specification/README.md) | Anyone who needs the exact rule | The language's RFC as released, the grammar and every diagnostic |
| [7. Why](07-why/README.md) | Anyone who asks why | The decisions behind the language and the engine, with the alternatives they beat |
| [8. The guide for product engineers](08-guide/README.md) | Analysts and product managers who become product engineers | The language by tasks, from the simple to the complex, on one example; every limit with its reason; how the roles work together |

A first reading is part 1, then the language's pages in order; for an analyst or a product manager, [the guide](08-guide/README.md) instead. The [cheat sheet](02-language/cheatsheet.md) has the whole language on one page.

## How this documentation is kept

Every sample of the language is a model the compiler builds, and the ones marked as tests pass on the engine. The references (the commands, the diagnostics, the specification) are generated from the released tools. [CONTRIBUTING.md](CONTRIBUTING.md) has the rules; `make check` checks them.
