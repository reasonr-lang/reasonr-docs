# Why: integrations, the bus and MCP

## Requests after commit, answers as commands

**Chosen:** a request returns nothing and leaves after commit; the system answers by calling a public command with its role, declared on the system (`external(matching) Matching`). **Instead of** a call that waits, and a role on the fake only. **Because** no system hears of a change that did not happen, a command never waits, and the compiler can check that the role has something to answer with. (RFC [§18](../06-specification/rfc/18-external-systems.md#18-external-systems); plan 0005, decision 3.)

## A request's deadline is a model timer

**Chosen:** an optional `timeout Timer.Id` parameter takes a timer the model set; its command is the reaction to no answer, and cancelling it stops the retries. A request without one is fire and forget, retried until `max_elapsed`. **Instead of** a `timeout 30s` beside the model's own timer, two deadlines for one thing. (Plan 0005, decision 2 and its revision.)

## Delivery

**Chosen:** requests are written in the command's transaction and sent in parallel by a pool of workers, each with its own attempts and one retry strategy; the order is not kept; the engine's job is to get a request out, and the service then works on its own. **Instead of** a stream by position, where one unsent request holds back every following one. (Plan 0005, decisions 1, 17, 18 and the revision.)

## The integration contract

**Chosen:** HTTP and JSON described by an OpenAPI the engine builds from the model; no SDK. **Because** integration services are written in any language. (Plan 0005, decision 4.)

## Tokens both ways

**Chosen:** the engine signs its requests with its own key (ES256, keys at its JWKS); a system answers with an identity provider's token, and a service for every tenant names the tenant in a header, allowed only for system roles. **Instead of** a shared secret, or the engine fetching tokens from the provider. (Plan 0005, decisions 5–6.)

## Fakes in the language

**Chosen:** `fake <System>` in `*.fake.rr`, built like an entity (fields change by events), one per tenant, existing only once a test sets it up; it sees only the request and its own fields and calls the model's public commands as the system's role; compiled only into the test program; its cascade finishes inside a test's step, and a command it calls that fails fails the test. **Instead of** fakes that read the model (they hide bugs), or a second language of YAML stubs. **Because** tests run without the systems, and the fake is the order the integrators read. (Plan 0005, decisions 7–11 and 16.)

## The bus from the event store

**Chosen:** CloudEvents 1.0 in binary mode, for any broker; every event published, from the event store in position order, at least once, ordered within an entity; notifications only by setting, without guarantees; a logical channel per kind and type, the topic the adapter's template; franz-go for Kafka. **Instead of** an envelope of our own, a list of events in the configuration, or exactly-once bus transactions. (Plan 0005, decisions 12–15, 19–20 and the revision of 13.)

## MCP from the model

**Chosen:** MCP on the HTTP ingress (`/mcp`, Streamable HTTP) and `reasonrd mcp --stdio` locally; authentication as the API's, with the protected resource metadata of MCP's authorization; tools are the public commands and queries the caller may call; queries are read-only, commands that delete or forget destructive; an idempotency key per call; calls marked in logs and metrics; tests through MCP; tools only, no resources or prompts, as every read is already a query tool. **Because** agents get the same rules as people with no adapter to write. (Plan 0013, decisions 1–9.)

## Descriptions for agents as annotations

**Chosen:** `@mcp("…")` on a public command, query or parameter is its description for an agent, and `@mcp(hidden)` keeps a method from agents; `##` stays the documentation for people and the tool's title; a public method without `@mcp` is a warning (W1011), whose fix copies the `##` text. **Instead of** the `##` comment as the description. **Because** a comment is written for those who read the code, its text is not checked, it cannot describe a parameter, and an agent needs other words than a colleague: when to call, what to ask first. (Plan 0040, decisions M3–M4.)

## The tools over MCP

**Chosen:** the authors' tools, `check`, `format`, `test`, `dev_start` and the rest, are an MCP server in the engine's binary, `reasonrd mcp --dev`, on one model's folder, writing only its files, with no deploy or migration. **Instead of** a second server in the compiler's binary, or the terminal only. **Because** product engineers who come from analysis work with an agent in words and have no terminal; one server is one connection, and a platform's own engine, built from the standard one, has it for free. (Plan 0040, decisions M1–M2.)
