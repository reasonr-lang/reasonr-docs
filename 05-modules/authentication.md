# Authentication

`reasonr-auth` gives a project people's accounts and sign-in through **Keycloak**: Keycloak answers who a person is, the model answers what they may do. It is a model module (the bounded context `Auth` and two apps), a tool that generates each tenant's Keycloak realm from the model, an integration service for the account operations, and the sign-in portal's component.

```yaml
# reasonr.yaml
requires:
  github.com/tycheg/reasonr-auth: v0.7.10
```

```rr skip
# src/contexts/Riders/auth.acl.rr
acl Auth
  ## A signed-in user acts as a rider with the same identifier
  actor Rider = Auth.User
```

## What it gives

| Part | |
|---|---|
| the context `Auth` | the actor `User`, a Keycloak user whose id is the token's `sub`; its profile from the token after each sign-in; the administrator's commands; the external system `Identity` that carries them to Keycloak |
| the apps | `Account`, a person's own account (`app(User)`); `Accounts`, the people for an administrator (`app(authAdmin)`) |
| `reasonr-auth` | the tool: `realm`, `apply`, `seed`, `serve` |
| `identity` | the integration of `Identity` over Keycloak's Admin API, as a Go package or the service `reasonr-auth serve` |
| `@tycheg/reasonr-auth-web` | the sign-in portal's component |

A project keeps its own data about people in its own actors (a rider, an employee), connected by ACLs: `actor Rider = Auth.User`. The project reacts to the module's events, or drives it, in an ACL file in the module's context:

```rr skip
# src/contexts/Auth/organization.acl.rr
acl Organization
  on Organization.Employee.dismissed
    [User.Id(id)].Disable()
```

## Accounts

- **After each sign-in** the engine calls `User.SignedIn(profile)` with the token's name, email, phone and locale. The first sign-in registers the user; a later one with another profile changes it.
- **An administrator** (the role `authAdmin`, given in the tenant's realm) works in the `Accounts` app:
  - **Invite** a person by email: the model chooses the id, Keycloak makes the account with it and emails the person to verify the address and set a password. An email that is someone else's comes back as `InviteFailed`.
  - **Disable** and **Enable**: no sign-in, and the sessions end.
  - **Sign out everywhere.**
  - **Delete**: the account goes and the person is forgotten (`forget`). A deletion at Keycloak arrives as `Deleted` and forgets them too.

The external system `Identity` carries these to Keycloak. Tests and demos run its fake; production runs `reasonr-auth serve`, or the `identity` package inside the project's integration service.

## A realm per tenant

Each tenant has its own Keycloak realm, **generated from the model** and never edited by hand. It holds:

- a client per app, with its redirect to the engine;
- the model's static roles as realm roles, and a flat `roles` claim in the tokens;
- a service account `system-<role>` per external system, with its role;
- the public client `mcp` for agents (`--agents`);
- for phone apps (`--phone Rider,Driver`), the identity provider `phone` and its flows;
- a user profile that requires only the username and keeps `phone_number`.

The tenant's administrator gives people the static roles in the realm's console. The same phone in two tenants is two people.

```sh
reasonr-auth realm --tenant acme --engine https://app.example.com src > realm.json   # for keycloak-config-cli
reasonr-auth realm --check realm.json src                                           # CI: did the model change the realm?
KEYCLOAK_ADMIN_PASSWORD=… reasonr-auth apply --keycloak https://sso.example.com --tenant acme \
  --engine https://app.example.com --phone Rider,Driver --agents src                 # or apply it directly
```

The realm is whole: imported by keycloak-config-cli or by Keycloak itself, it has everything `apply` gives. With Keycloak in production mode, `--internal` (the engine's address as Keycloak calls it) must be HTTPS or local: Keycloak refuses plain HTTP elsewhere.

## The engine's side

```yaml
auth:
  - type: oidc
    issuer: https://sso.example.com/realms/{tenant}   # the tenant from the issuer
    actor: { type: Auth.User }
    machine: client_id                                # service accounts are machines
integrations:
  auth: { key_env: REASONR_INTEGRATIONS_KEY }         # the engine's key: also its key to Keycloak
ingress:
  - type: http
    ui:
      auth:
        session:
          public: https://app.example.com
          key_env: REASONR_SESSION_KEY
```

The engine keeps people's sessions, signs in as each app's client with its own key (`private_key_jwt`), and stops a session Keycloak ends ([sign-in](../03-engine/sign-in.md)).

## By phone, on the app's screens

`--phone Rider,Driver` gives those apps' clients the identity provider `phone` (the engine's phone provider, which Keycloak authenticates to with the realm's key), a browser flow (an earlier session, else straight to `phone`) and a silent first sign-in (a new phone makes a user, a known one links to its user; the phone is the username). The engine texts the code through Twilio Verify (`ui.auth.session.phone`); in test mode it texts nothing and the code is `000000`. The app's own `SignIn` screen asks the phone, then the code, and the person never sees Keycloak's pages.

## Machines

`apply` makes a client `system-<role>` for each `external(role)` and gives its service account the role. Its secret is derived from one master secret and the realm: `base64url(HMAC-SHA256(master, realm + "/" + role))`. So an integration service keeps one secret, `REASONR_SYSTEMS_SECRET`, for every tenant, and signs in to each tenant's realm with client credentials (`keycloak.ClientCredentials` in Go; `reasonr-auth serve` and the pilot's integrations do). The engine takes such a token as a machine with its role.

## Agents

`--agents` makes the realm's public client `mcp`: PKCE, loopback redirects on any port, as MCP's authorization asks. An agent that calls the engine's `/mcp` without a token gets a 401 naming the protected resource metadata, which names the tenant's realm; it signs its person in on the realm's page and calls the tools with the person's roles ([MCP](../03-engine/mcp.md)).

## The sign-in portal

For development, tests, demos and support: at `/ui/`, or in an app without a session, a person chooses an app, an actor type, a role and a person from a list with search, and signs in as them, in this tab or a new one.

- The session is the one a Keycloak token would give: the identity actor `Auth.User` and static roles, so the ACL paths run as in production. A configurable role filters the people. An identity type may sign in as a new user, to try registration.
- It is open to anyone in test mode and in demo tenants; elsewhere to callers with an impersonation role, who act as the person chosen.
- A person's label is the actor's first string field; the second tells apart people with one name.

```tsx
import { Portal } from "@tycheg/reasonr-auth-web";

<App primitives={primitives} portal={Portal} />
```

The built-in runtime and `reasonr-ui` builds show it already.

## Demo users

`reasonr-auth seed` reads the people of the engine's portal (test mode or a demo tenant) and makes them the realm's users with the same ids and the password `demo`, so demo data signs in through Keycloak too. Each static role gets a user of its name.

## Locally

```sh
docker compose -f env/compose.yaml up -d             # Keycloak at :8180 (admin/admin), Mailpit at :8025
export KEYCLOAK_ADMIN_PASSWORD=admin
reasonr-auth apply --keycloak http://localhost:8180 --engine http://localhost:8080 \
  --internal http://host.docker.internal:8080 --smtp mailpit:1025 src
reasonr-auth serve --keycloak http://localhost:8180 --engine http://localhost:8080 --listen :8097 --test-auth &
reasonrd dev --config engine.dev.yaml --integrations Identity=http://localhost:8097 src
reasonr-auth seed --keycloak http://localhost:8180 --engine http://localhost:8080 src
```

In test mode the portal offers both: signing in as anyone, and "Sign in with an account" through Keycloak.

## In Kubernetes

`kubectl apply -k env/k8s` makes a development Keycloak and Mailpit (plain Deployments, non-root, no operator). Each test makes its tenant's realm through the Admin API and deletes it, so one Keycloak serves parallel test workers. In production, Keycloak runs `start` on PostgreSQL with its own hostname behind the ingress, two or more replicas clustered through the database, and keycloak-config-cli imports each tenant's realm; the pilot's platform has such a deployment ([pilot-docs](https://github.com/tycheg/pilot-docs)).

## Checking it

`make check` in the module runs the portal's tests and the model's acceptance tests on `reasonrd`; with `REASONR_KEYCLOAK` set, the realm's, the services' and the agents' tests run against a real Keycloak.
