# Sign-in

The engine authenticates every call and learns three things from it: the **tenant**, the **caller** (an actor of the model, a role, a machine) and its **roles**. What the caller may then do is the model's [access](../02-language/access.md). `auth:` lists the authenticators, tried in order: the first that accepts the credentials wins. RFC [§31.1](../06-specification/rfc/31-the-default-engine-implementation.md#311-engine-configuration-not-part-of-the-model), [§31.4](../06-specification/rfc/31-the-default-engine-implementation.md#314-ui).

```yaml
auth:
  - type: oidc                                      # people, machines and agents of a realm per tenant
    issuer: https://sso.example.com/realms/{tenant}
    actor: { type: Auth.User }                      # the caller: Auth.User with the id of sub
    machine: client_id                              # a token with this claim is a machine: its roles only
  - type: jwt                                       # an identity provider's tokens with a fixed key
    jwks: https://idp.example.com/.well-known/jwks.json
    tenant: { claim: tid, any: "*" }
  - type: keys                                      # API keys, for systems without an identity provider
    keys:
      - { key_env: PARTNER_KEY, tenant: acme, roles: [partner] }
```

## The authenticators

| `type` | Takes | Settings |
|---|---|---|
| `oidc` | an OpenID Connect provider's tokens; the issuer may name the tenant (`{tenant}`), and the keys come from its discovery | `issuer`, `internal`, `audience`, `leeway`, `actor` (`type`, or the claim of the id), `roles` (the claim, `roles` by default), `machine` |
| `jwt` | tokens signed with a known key | `secret`/`secret_env` (HS256), `public_key` or `jwks`, `issuer`, `audience`, `leeway`, `tenant` (`claim`, `default`, `any`), `actor`, `roles` |
| `keys` | API keys | `keys`: each a `key`/`key_env`, its `tenant`, `roles` and optional `actor` (`type`, `id`) |

With **`oidc`**, the caller is the actor type `actor.type` with the token's `sub` as its id, and the roles are the flat `roles` claim. A token with the `machine` claim (`client_id` for Keycloak's service accounts) is a machine: no actor, its roles only. `internal` is the issuer's origin as the engine reaches it (`http://keycloak:8180`) when the public one the tokens name does not resolve inside, as in a Kubernetes cluster: the engine reads the discovery, the keys and the token endpoint there, and sends browsers to the public one.

## People

People sign in through an identity provider, Keycloak with the [authentication module](../05-modules/README.md): a realm per tenant, generated from the model. The engine keeps their **session** (the backend-for-frontend pattern):

```yaml
ingress:
  - type: http
    ui:
      auth:
        session:
          public: https://app.example.com        # the engine as browsers see it
          key_env: REASONR_SESSION_KEY           # 32 bytes, base64: the cookies' encryption
```

- The runtime sends a person to `/auth/login?app=…&back=…`. The engine signs them in with the authorization code and PKCE, as the app's client, authenticating with its own key (`private_key_jwt`: the provider reads the engine's `/.well-known/jwks.json`), with no shared secret.
- The refresh and ID tokens live in an encrypted httpOnly cookie, so any instance serves the session; the access token is cached per instance and added to each request as `Authorization`.
- A request that changes something carries `X-Reasonr-Session` (against CSRF), and a WebSocket must come from the engine's own pages.
- `/auth/me` says who is signed in; `/auth/logout` ends the session at the provider too; the provider's back-channel logout (`/auth/backchannel-logout`) stops a session at once.
- After each sign-in the engine calls the model's command `signed_in` names (`Auth.User.SignedIn` by default, with the token's profile; `""` for none), so the model learns a person's name, email and phone.
- Without a session, the runtime may sign in itself (`ui.auth.oidc`: `issuer`, `client_id`, `scopes`; PKCE in the browser), keeping only the access token.

| `ui.auth.session` | |
|---|---|
| `public` | the engine's address as browsers see it; the provider redirects there |
| `key`, `key_env` | 32 bytes in base64: the cookies' encryption |
| `signed_in` | the command called after each sign-in |
| `phone` | the sign-in by phone, below |

### By phone, on the app's own screens

`session.phone` makes the engine a small OpenID Connect provider of verified phones (`/auth/phone/…`), which the identity provider brokers a customer app's sign-in to:

1. The app's sign-in screen asks the phone and goes to `/auth/login` with it as the hint.
2. The provider sends the person to the engine's `/auth/phone/authorize`, and the engine texts a code through Twilio Verify (`verify: { type: twilio, … }`) and returns the person to the app, which asks for the code.
3. The provider exchanges the engine's code for an ID token of the verified phone, signed by the engine's key.

The person never sees the provider's pages. In test mode nothing is texted and the code is `000000`.

```yaml
session:
  phone:
    client: keycloak                       # the provider's client id for the engine
    verify: { type: twilio, account_env: TWILIO_ACCOUNT, token_env: TWILIO_TOKEN, service: VA… }
```

`verify` takes `account` or `account_env`, `token` or `token_env`, `service` (the Verify service's id) and `url` (another address of the service, for tests).

## Machines

External systems answer the engine with their own credentials. With the authentication module, each `external(role)` has a service account `system-<role>` in every tenant's realm, its secret derived from one master secret, and the integration service signs in with client credentials; the engine takes the token as a machine with that role (`machine: client_id`). Without it, a token for every tenant (`jwt` with `tenant.any`) or an API key does.

## Agents

An AI agent signs its person in through [MCP's authorization](mcp.md#sign-in): a 401 names the protected resource metadata, the agent signs the person in with PKCE through the realm's public client `mcp`, and works with the person's roles.

## Acting as someone

```yaml
impersonation:
  roles: [admin, support]
```

A caller with one of these roles adds `X-Reasonr-Act-As: Type:id` (a WebSocket: the subprotocol `actas.<base64url of Type:id>`; in an app's API, a bare id of the app's actor). The request runs as that actor, in the caller's tenant and without the caller's roles, so acting never gives more than that person has. Every command made so is logged with who made it. Without the role the answer is 403; an actor that is not one of the model's, 401.

**The sign-in portal** builds on it: at `/ui/`, a person chooses an app, an actor type, a role and a person from a list, and signs in as them, in this tab or another, so two people can sit side by side. It is open to anyone in test mode and in demo tenants, and elsewhere to callers with an impersonation role, who then act as the person chosen. The engine gives its data at `/app/_portal`; the authentication module's portal component draws it.

## Test mode

`reasonrd --test`, `reasonrd dev` and the test drivers accept `Authorization: Test actor=Customer:<id>` or `Test role=admin` (and `tenant=…`): anyone, without a provider. Never in production: the engine logs a warning at start.

## Why

- [The engine keeps the session](../07-why/identity.md#the-engine-keeps-the-session): no tokens in the browser, no secret shared with the provider.
- [Acting as someone without their roles](../07-why/identity.md#acting-as-someone-without-their-roles): support sees what the person sees, no more.
