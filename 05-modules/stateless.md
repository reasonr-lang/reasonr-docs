# stateless

`reasonr-stateless` is the default engine kind (`engine: stateless`): every instance runs units of work with the engine's kernel over the main store, and the store's transactions are the units' commits. Instances are equal and keep nothing, so they scale by adding them. The standard `reasonrd` links it.

```yaml
engine: stateless        # the default; the key may be left out
stores:
  main: { type: postgres, dsn_env: REASONR_DSN }
```

## Roles

The kind adds two roles to the engine's `api`; `reasonrd --roles` chooses an instance's, all by default:

| Role | Does |
|---|---|
| `timers` | every second, leases the due timers of the main store and runs their commands; instances share them by leases, and a fault postpones a timer |
| `dispatch` | the effect stream of the main store's outbox: asynchronous projections, the event store, the forget journal, the reactions of other processes' contexts, the external requests; cursors and leases in the store |

## Commands

| Command | Does |
|---|---|
| `reasonrd timers retry --config engine.yaml --model src [--tenant t]` | the dead timers (every attempt failed) back to work |
| `reasonrd dispatch retry --config engine.yaml --model src [--consumer c]` | the dead letters of the effect stream delivered again, once the recipient is fixed |

How a unit of work commits on this kind, and when to choose another, is on [engine kinds](../03-engine/kinds.md#stateless).

## Linking it

```go
import _ "github.com/reasonr-lang/reasonr-stateless/src"
```

in a binary of one's own, or `github.com/reasonr-lang/reasonr-stateless/src` in its `reasonr-build` manifest.
