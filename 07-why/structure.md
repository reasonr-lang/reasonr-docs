# Why: structure

The decisions behind bounded contexts, ACLs, modules, extensions, flags and the API contract.

## Bounded contexts in the language

**Chosen:** a bounded context is a directory `contexts/<Context>/`, a one-level namespace that owns its model; another context's model is visible only in this context's ACL (E1407); roles, apps, shared primitives and traits belong to the project. **Instead of** the earlier "systems" with entities shared across contexts (plan 0009, decisions 1–5, 7, 12, 13, 16–18, superseded). **Because** the compiler keeps the borders that DDD draws on whiteboards, so one context's change does not ripple through another. (Plan 0011, §3; RFC [§23.1](../06-specification/rfc/23-project-parts-and-directories.md#231-bounded-contexts).)

## The ACL in the receiving context

**Chosen:** an ACL lives in the context that receives (`acl Ordering` in `contexts/Dispatch/`), sees the source's identifiers, events, public commands and types, and goes with its context into a service. **Because** an ACL protects its own model, as Evans has it. (Plan 0011, §3.1.)

## Translating identifiers

**Chosen:** the same value as another type (`Trip.Id(id)`), written only in an ACL or a test, when the mapping is 1:1; a reference kept in a field when it is not. **Instead of** a mapping table the engine keeps, a new store for what the two already solve. (Plan 0011, §3.2.)

## Reactions in one unit of work

**Chosen:** while contexts share a process, an ACL reaction runs in the source's unit of work; a context moved to its own process gets its reactions from the effect stream, and `reasonr extract` lists what then changes. **Instead of** always a separate unit of work, which would make the model live from the start with the races and partial results of a split. **Because** consistency by default, and a split when it is needed, with its consequences listed first. (Plan 0011, §3.3; plan 0009, decisions 6 and 14, superseded in part.)

## Modules translated, not edited

**Chosen:** a module's contexts compile into the project's program; the project adapts it in its own ACL (`actor Rider = Auth.User`) and with extensions; module sources live read-only in a module cache by version, with a lock file, as Go's. **Instead of** editing a module or keeping its data in it. **Because** a module upgrades without breaking the projects that use it. (Plan 0009, decisions 10, 15, 19 and 20, refined by plan 0011.)

## Extensions, not forks

**Chosen:** a customer's changes are an extension (`extend` adds, `on` reacts and may refuse, `rule` replaces a pure function); the base tests run for every extension, and an extension excludes one only with a reason. **Instead of** dynamic fields (EAV) or a fork. **Because** a customer's changes are compiled and tested with the base, with the same guarantees. (RFC [§21.2](../06-specification/rfc/21-multitenancy-and-extensions.md#212-customization-extensions), [§35](../06-specification/rfc/35-alternatives-considered.md#35-alternatives-considered); plan 0009, decision 11.)

## Isolation in the engine

**Chosen:** the model knows no tenants; the engine isolates their data; a data tenant (the isolation key) and a model (the base or an extension) are different things, mapped in the configuration. **Instead of** tenant equals model. **Because** a customer's staging and production run one model, and tests get ephemeral tenants. (Plan 0003, decision 8.)

## Feature flags in the language

**Chosen:** a flag is a boolean of a bounded context with its date; read anywhere but events; no nesting; computed once per unit of work for the root caller; rolled out by actor, role in a tenant, tenant or everyone; its state in the engine's store with a journal, not in the configuration; the code under it always in the program; old tests unchanged, new ones `@feature(…)`; removed by a tool. **Because** rollout without a restart, and flags that do not rot. (Plan 0010, decisions 1–11; the test annotation replaced the first-line form in plan 0025.)

## The API contract beside the model

**Chosen:** nothing is published by default; publishing is a file of the project, not code; versions are dates, as Stripe's; one implementation serves every version through translations derived from `@was`; `reasonr check` compares the model with each released version; removal goes through deprecation and a sunset; usage is measured; OpenAPI is built from the contract, and portals and SDKs are standard tools. **Because** the model moves fast, its clients do not have to, and an API change is reviewed as a diff. (Plan 0012, decisions 1–8.)

## Moving the model into contexts and an engine kind

Plan 0011 also decided the stages that led here: contexts and ACLs in the language, the extraction analysis, a process per context. Its decisions are above; its option B6 (a context in a separate process) is the `contexts:` key of the engine.
