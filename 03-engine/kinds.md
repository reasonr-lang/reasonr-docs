# Engine kinds

An **engine kind** is how an engine keeps state and orders calls. The model, the API, MCP, the apps and the tests are the same on every kind; what differs is where a unit of work commits and what that costs. `engine:` in `engine.yaml` chooses the kind.

| | stateless (default) | replicated |
|---|---|---|
| State | in the main store (PostgreSQL, MongoDB, memory) | in memory on a cluster's nodes, journaled by Raft |
| A unit of work commits | in one database transaction, with version checks | in the journal of a quorum, executed by one thread |
| Concurrent writes to one record | conflict, rerun on the new state | ordered: no conflicts, no reruns |
| Instances | any number, all equal | stateless gateways, a cluster of 3 or 5 nodes |
| Throughput bound by | the database's writes | one thread per shard, in memory |
| Where it comes from | the standard `reasonrd` | a binary plugin of the official `reasonrd` (a private module) |

## stateless

Every instance runs calls with the engine's kernel over the main store. A unit of work loads its entities, runs, and commits in one transaction that writes the entities with their versions, the synchronous projections, the timers, the outbox and the idempotent answer. A concurrent change of an entity fails the version check, and the kernel runs the call again; the model is deterministic, so a rerun is safe. Instances share timers and the effect stream through leases in the store.

**Roles.** An instance runs the roles `reasonrd --roles` names, all by default:

| Role | What it does |
|---|---|
| `api` | the ingress: the HTTP API, MCP, the apps, the notifications |
| `timers` | every second, leases the due timers and runs their commands; instances share them, and a fault postpones a timer |
| `dispatch` | the effect stream from the outbox: asynchronous projections, the event store, the bus, the forget journal, the reactions of other processes' contexts, the external requests |

So a deployment may run many `api` instances and a few `timers,dispatch` ones. The `timers` role runs the due timers of a second in parallel, `stateless: {timer_workers: 16}` at once by default. `reasonrd timers retry` brings back the timers that failed every attempt, and `reasonrd dispatch retry` delivers the dead letters again once the recipient is fixed ([operations](operations.md)).

### The entity cache

Each instance keeps the records it reads by identifier — a command's target, a query's `[id]`, an ACL's reaction — in memory, 256 MB by default, so the next read of an unchanged record does not go to the database:

```yaml
stateless:
  cache: 256MB              # 0: none
  reads: cached             # linearizable: every read from the store
```

It stays right across instances: an instance's own commit puts the records it wrote at their new versions; the other instances' commits come through the hub's change feed with their keys (the flag `port.changeKeys`), and a changed record is dropped; a command that writes a cached record is checked by the commit's versions and runs again from the store on a conflict; a record a command only read is confirmed with the store before it answers. A query with `after` reads the store until the feed has passed that position; a forgotten subject drops its tenant's records; a lost feed clears the cache. Records of blind writes and sharded counters are not cached. The cache needs the instances' hub (`notifications.hub`): without one an instance would not hear of the others' commits, so it caches nothing — but in test mode's one process. Its metrics are `reasonr_cache_hits_total`, `reasonr_cache_misses_total`, `reasonr_cache_bytes` and `reasonr_cache_dropped_total{reason}` (change, conflict, stale, forget, epoch, size). The other kind's gateways keep the same cache in front of their nodes (`replicated: {cache}`).

On the pilot's evening peak — two instances on PostgreSQL, 20 paths a second each — the store's loads by identifier fell by 39 % and the median call from 2.35 to 1.71 ms: that load books and calls, and most remaining misses are first reads of records just made. On a load of reads — the office opening drivers' cards, 50 paths a second on each instance — the store's loads fell from 20,005 to 5 and the median call from 1.35 to 0.26 ms.

**How to check it:** `curl -s localhost:9100/metrics | grep reasonr_cache_` while a load runs; with `stateless: {cache: 0}` the hits stay at zero and `reasonr_dependency_seconds_count{dependency="main",op="load"}` grows faster.

**A process per context.** `contexts: [Dispatch]` makes a process serve only some bounded contexts; it refuses the others' calls with 421, and a reaction across the border runs from the effect stream in the receiver's process, after commit ([contexts and ACLs](../02-language/contexts-and-acl.md#how-the-engine-runs-it)).

## replicated

The replicated kind follows the LMAX design:

- **gateways** are stateless: the HTTP API, MCP, the apps and sign-in; a gateway numbers a command and sends it to the cluster;
- a **cluster** of 3 or 5 nodes: the shard's leader orders the commands and sets their time, the journal (Raft, on dragonboat) writes them to a quorum's disks, and on each node the **business logic processor** runs them in one thread over in-memory state, with no locks, conflicts or reruns;
- **output handlers** on the leader write projections, events, entity states and requests to the databases and brokers in batches.

| Property | How |
|---|---|
| Consistency | linearizable: one order of a shard's commands; the answer comes after the quorum's write and the execution |
| Exactly once | the gateway's number: after a leader change, a retry gets the stored answer, not a second run |
| Time | the leader's; a shard's time never goes back |
| Entities | `entities: memory` (the journal and snapshots are the durability) or `memory+db` (also written to the database in batches; clean entities are evicted and loaded on access) |
| The journal | snapshots on the replicas; the journal and snapshots archived to a directory or S3; state restored from the archive without a cluster |
| Shards | groups of bounded contexts with their own journal and processor; a command is atomic within its shard, and a reaction in another shard runs after commit, as across processes |
| Queries | on the gateway: an entity by id from its cache (`reads: cached`, the caller's own command visible at once) or at the leader (`reads: linearizable`); searches and projections from the databases |

**For the model, one difference:** projections are written to the database after commit, so a projection with a unique index does not build on this kind, and a command that checks a projection's row (`if [martId]`) is a fault. Everything else (commands, queries, timers, the bus, requests, sensitive data, flags, tests) behaves as on stateless, and `reasonrd test --driver api --config engine.replicated.yaml` runs the model's tests on a cluster.

```yaml
engine: replicated
replicated:
  role: all                  # all, gateway or node
  journal: dragonboat
  node: { id: 1, raft: "10.0.0.1:7100", wire: "10.0.0.1:7200", dir: /var/lib/reasonr }
  members:
    1: { raft: "10.0.0.1:7100", wire: "10.0.0.1:7200" }
    2: { raft: "10.0.0.2:7100", wire: "10.0.0.2:7200" }
    3: { raft: "10.0.0.3:7100", wire: "10.0.0.3:7200" }
  entities: memory+db
  persist: { store: main }
  snapshots: { every: 100000 }
  archive: { s3: { endpoint: "https://s3.eu-central-1.amazonaws.com", region: eu-central-1, bucket: taxi-reasonr,
             access_key_env: AWS_ACCESS_KEY_ID, secret_key_env: AWS_SECRET_ACCESS_KEY } }
stores:
  main: { type: postgres, dsn_env: REASONR_DSN }
```

The kind is a private module. Its releases carry a binary plugin for each platform of the official `reasonrd`, which `plugins:` in `engine.yaml` loads; a platform may also link it by its own manifest ([plugins](plugins.md)). `reasonrd cluster` operates a cluster (membership, leaders, snapshots) and `reasonrd export` moves its data to another engine. Its repository's documentation covers running and operating it.

## Choosing

Start on stateless: it needs only a database, scales its `api` instances freely, and is what the tests run on. Move a shard of the model to replicated when its hot records' write rate is beyond what row versions on one database allow (a dispatch board, balances, an order book), or when commands must be linearizable. Moving is a configuration change and an export; the model does not change, except for the projection rule above.

## Why

- [A narrow engine interface, many kinds](../07-why/engine.md#engine-kinds).
