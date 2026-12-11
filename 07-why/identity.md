# Why: identity and sign-in

From the authentication module's plan 0035 unless said otherwise.

## Keycloak answers who, the model answers what

**Chosen:** the identity provider holds people and their static roles; the model declares the roles and decides what each may do. Static roles are given in Keycloak by the tenant's administrator. (D3.)

## A realm per tenant

**Chosen:** each tenant has its own realm generated from the model; the same phone in two tenants is two people. **Because** a tenant is a separate company with its own people and administrators. (D9.)

## A client per app

**Chosen:** one client per app in each realm, with its own registration and sign-in: a phone for customers, the provider's page for staff. **Instead of** one client for every app. (D4.)

## The engine keeps the session

**Chosen:** the engine is the backend for the frontend: an httpOnly cookie, refresh and sign-out on the server, its own key toward the provider (`private_key_jwt`). **Instead of** tokens in the browser. **Because** no token can be stolen from a page, and no secret is shared with the provider. (D2.)

## Phones by brokering

**Chosen:** customers sign in by phone on the app's own screens: the provider brokers to the engine's small phone provider, which texts the code through an SMS verification service. **Because** the person never sees the provider's pages, and nothing of ours runs inside Keycloak. (D5.)

## No Keycloak in the engine

**Chosen:** the engine speaks plain OpenID Connect; Keycloak lives in the module's realm generator and integration, with no engine plugin. **Because** another provider is a configuration, not code. An earlier decision made `reasonr-auth` a model without Go code, presetting `jwt` (plan 0021, decision 10); plan 0035 brought the realm generator and the integration back into the module. (D8.)

## The portal

**Chosen:** the sign-in portal is the module's web package with no dependency on the runtime, over the engine's neutral portal API; a person's label is the first string field, the second the detail. (D1, D7.)

## Events from Keycloak

**Proposed:** poll the provider's events API, instead of an event-listener plugin inside Keycloak. (D6, open.)

## Acting as someone without their roles

**Chosen:** a caller with an impersonation role acts as an actor in its tenant without its own roles, and every command made so is logged with who made it. **Because** support sees what the person sees, no more. (RFC [§31.3](../06-specification/rfc/31-the-default-engine-implementation.md#313-http-api-generated).)
