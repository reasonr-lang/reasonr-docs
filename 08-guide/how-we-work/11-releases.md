# 11. Releases and environments

## The environments

| Environment | For | Data |
|---|---|---|
| **Your machine** | Writing and trying: `reasonrd dev .` | In memory, or a local database; fakes for every system |
| **A preview per change** | Acceptance of one change before it is merged | A demo tenant ([lesson 8.3](../8-quality/3-demo-data.md)); fakes or the systems' test accounts |
| **Staging** | The release before production | A copy of production's shape; the systems' test accounts |
| **Production** | The users | Real; real systems |

## A release

1. **The model's main branch is always releasable**: unfinished work is behind flags, every test passes.
2. **The platform engineers cut the release**: the version, the build of the engine with the model, the interface's build, the integrations' builds; the migrations, if any.
3. **Staging**, then **production**, each checked by its tests.
4. **The flags are switched** after the release, gradually: one clinic, then all ([lesson 7.4](../7-growing/4-feature-flags.md)). A problem is switched off, not rolled back.

## What the product engineer does at a release

- Checks that the release's features have their tests and their acceptance notes.
- Plans the flags' rollout with the customer.
- After the rollout, removes the flags that are on everywhere.

Back to [the guide's contents](../README.md).
