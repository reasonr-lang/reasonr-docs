# MCP

A system has three interfaces: its apps for people, its API for other systems, and **MCP** (the Model Context Protocol) for AI agents acting for a person. The engine builds the MCP server from the model: each public command and query the caller may call is a tool, with its description and its argument schema. An agent signs its person in, and works with exactly that person's rights. RFC [§31.3.2](../06-specification/rfc/31-the-default-engine-implementation.md#3132-mcp--the-interface-for-agents).

```yaml
ingress:
  - type: http
    listen: ":8080"
    mcp: true          # POST /mcp; always on in test mode
```

```sh
reasonrd mcp --stdio --as actor=Customer:<id> src    # an agent on a developer's machine
```

The model's authors have a server of their own, with the tools instead of the model: [the tools over MCP](../04-tools/mcp-tools.md).

## Tools

- **A tool per public command and query whose access the caller passes:** `Ordering.Customer.OrderTaxi`, `Ordering.Order.Card`. A tool the caller may not call is not listed.
- **The description** is the method's `@mcp("…")`, and a parameter's `@mcp("…")` describes the parameter; the title is the first line of its `##` comment ([descriptions for agents](../02-language/commands.md#descriptions-for-agents)). `@mcp(hidden)` keeps a method out of the tools. **The input** is a JSON Schema of the arguments, and for a command its target `id`; **the output** is a query's result (`result`) or a command's answer (`status`, `notifications`, `errors`).
- **Hints:** queries are `readOnlyHint`; commands that `forget` or `delete` are `destructiveHint`, so the agent asks the person first.
- **A call** goes through the same handlers as `/api`. Model errors are `isError: true` with the errors. An agent's repeated call in the same session (`Mcp-Session-Id`) does not run a command twice.
- There are no resources or templates: all reading is query tools. The API contract does not restrict MCP: like the apps, it is a user interface.

## Sign-in

The transport is MCP's Streamable HTTP with JSON answers, at `POST /mcp`, and it signs in as MCP's authorization specifies:

1. **Every request needs a token,** `initialize` too. Without one the answer is 401, and its `WWW-Authenticate` names the **protected resource metadata**: `Bearer resource_metadata="https://app.example.com/.well-known/oauth-protected-resource?tenant=acme"`.
2. **The metadata** names the resource (`…/mcp`) and its authorization servers: the issuers of `auth`, with `{tenant}` filled in.
3. **The agent** reads the server's metadata (RFC 8414), signs the person in through the browser with the authorization code and PKCE, as a public client, and gets a token for the resource.
4. **With the authentication module**, the realm's public client `mcp` accepts a loopback redirect on any port, as desktop agents need ([authentication](../05-modules/README.md)).

The agent then works with the person's roles, scopes and configurable permissions, in the person's tenant.

## Tests

`reasonrd test --driver mcp` runs the acceptance tests' when and then as `tools/call`s from each step's caller: a model's agents' view is tested like its API. Given prepares the data through the API, as the UI drivers do, and a step calling a method hidden from agents (`@mcp(hidden)`, which no tool runs) goes through the API too.

## Why

- [MCP from the model](../07-why/integrations.md#mcp-from-the-model): agents get the same rules as people, with no adapter to write.
