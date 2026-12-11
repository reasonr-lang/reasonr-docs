# The API contract

The model changes every day; integrators and other teams need an API that does not. The **contract** says which public methods are published and keeps a snapshot of each released version, so a renamed field or a removed parameter is caught by `reasonr check` before a client is. It lives next to the sources, not in the model: a review of an API change is a diff of its files. RFC [§31.3.1](../06-specification/rfc/31-the-default-engine-implementation.md#3131-the-external-api-contract).

| File | What |
|---|---|
| `api/contract.json` | the published methods (`Ordering.Order.Cancel`, or `Ordering.Order.*`) and the deprecated ones with their `sunset` date |
| `api/versions/<YYYY-MM-DD>.json` | a released version: its methods, parameters and results, with the values and enumerations they reach |

```sh
reasonr api publish 'Ordering.Order.*'       # publish the order's public methods
reasonr api release                          # release today's version
reasonr api list                             # what is published, the versions, the deprecated
reasonr api openapi --version 2026-11-12     # OpenAPI as that version's clients see it
reasonr api deprecate Ordering.Order.Card --sunset 2027-03-01
reasonr api retire 2026-11-12                # end a version's support
```

## The rules

- **Nothing is published by default.** Outside test mode, `/api` exposes only the contract's methods and the commands external systems answer with; anything else is 404. Test mode exposes every public method. The app API and MCP are user interfaces, not the contract.
- **Versions are dates.** A client names its version with the header `Reasonr-Version: 2026-11-12`; without it, the current one. There is one implementation, the current model: a client of an older version sees that version's names, translated by the snapshot, with no code.
- **`@was(old)` is a former name** of a method, parameter, field or enumeration value: `command(customer) Cancel(@was(reason) cancelReason string)`. A client of an older version calls and receives the old names. A new parameter with a default does not disturb an older version.
- **`reasonr check` compares the model with each released version:** a removed method, parameter, field or value (E1104, with a `@was` fix), a new required parameter (E1105), a changed type (E1106), publishing a method that does not exist (E1107), a removed permission (E1108). A deprecated method may go after its `sunset`.
- **Deprecation** shows in OpenAPI (`deprecated`) and in the answers' `Deprecation` and `Sunset` headers.
- **Usage.** The metric `reasonr_api_calls_total{method, version}`, and `reasonrd api usage --url …`, say who is on which version.

## Why

- [The contract beside the model, versions as snapshots](../07-why/structure.md#the-api-contract-beside-the-model): the model moves fast, its clients do not have to.
