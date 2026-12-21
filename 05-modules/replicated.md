# replicated

`reasonr-replicated` is the replicated engine kind (`engine: replicated`): the LMAX design for a ReasonR model. Stateless gateways take the calls, a cluster of 3 or 5 nodes orders them in a Raft journal (on dragonboat), and on each node a business logic processor runs them in one thread over in-memory state. Commands are linearizable, with no locks, version conflicts or reruns. The model and its clients are the stateless kind's; [engine kinds](../03-engine/kinds.md#replicated) compares the two.

The repository is **private**: its source is closed, nothing public requires it, and the standard `reasonrd` does not link it. Its releases carry the plugin below.

## Getting it

Each release carries a binary plugin built for each platform of the official `reasonrd` of its version, `replicated_<version>_reasonrd-<reasonrd version>_<os>_<arch>.so`:

```yaml
engine: replicated
plugins: [./replicated_0.7.11_reasonrd-0.7.11_linux_amd64.so]   # relative to this file
```

In an image: `FROM ghcr.io/reasonr-lang/reasonrd:<version>` and the plugin copied into `/opt/reasonr/plugins/`. The plugin loads only into the `reasonrd` it was built for. A platform may also link the kind by a manifest of its own (`github.com/reasonr-lang/reasonr-replicated/src/cli` and `…/src/dragonboat`), fetching the private module with `GOPRIVATE` and git credentials.

## Configuration

| `replicated:` | |
|---|---|
| `role` | `all` (gateway and node), `gateway`, `node` |
| `journal` | `dragonboat`; `local` for one process without replication (development) |
| `embedded` | nodes in this process, journals in memory (development, tests) |
| `node`, `members` | this node's number and addresses (`raft`, the journal's; `wire`, the gateways'; `dir`, its data; `join: true` for a node added to a running cluster), and every member's |
| `entities` | `memory` (the journal and snapshots are the durability) or `memory+db` (also written to `persist.store` in batches) |
| `evict` | `every`: evict clean entities nobody reads (with `memory+db`); a miss loads from the database |
| `snapshots`, `archive` | the replicas' snapshots; the journal and snapshots archived to a directory or S3 |
| `restore` | a previous cluster's archive to start from |
| `shards` | groups of bounded contexts, each with its own journal and processor: `1: { contexts: [Ordering, Auth] }`; reactions between shards run after commit, exactly once |
| `cache`, `reads` | the gateways' entity cache (`256MB`; `0` none); `reads: linearizable` reads at the leader |
| `checkpoint` | how often the leader compares the replicas' state hashes (`5m`) |
| `batch_max`, `timer_tick`, `secret_env` | the journal's batch, the timers' tick, the cluster secret's variable |

## For the model

Projections are written to the database after commit, so a projection with a unique index does not build on this kind, and a command that checks a projection's row (`if [martId]`) is a fault. Everything else behaves as on stateless. Run the model's tests on a cluster:

```sh
reasonrd --config engine.replicated.yaml --model src --test          # a three-node cluster in one process
reasonrd test --driver api --config engine.replicated.yaml src
```

## Running a cluster

```sh
REASONR_CLUSTER_SECRET=… reasonrd --config node1.yaml --model src    # role: node
reasonrd --config gateway.yaml --model src                           # role: gateway
reasonrd cluster status --config gateway.yaml                        # leaders, journal entries, the archive, the replicas' checks
reasonrd cluster checkpoint|snapshot|evict --config gateway.yaml
reasonrd cluster verify --config gateway.yaml                        # memory+db: memory against the database
```

- **A lost disk.** A node with an empty disk cannot come back under its number. Remove it (`reasonrd cluster remove --id 3`), add a new number (`cluster add --id 4 --raft …`), start it with `join: true`; it catches up through a snapshot. A number is never reused, and a shard's leader is stopped rather than removed.
- **A lost cluster.** New nodes start on empty directories with `restore` naming the old archive; the data, sequences and positions continue. The last seconds before the loss (`archive.age`) may be missing.
- **A new model version** needs a stop for now: stop the gateways, `reasonrd export` from the cluster to stateless, `reasonrd migrate` with the new model, bring up the cluster with the new model on empty directories, `reasonrd export` back.

## Moving between kinds

```sh
reasonrd export --from stateless.yaml --to gateway.yaml --model src
reasonrd export --from gateway.yaml --to stateless.yaml --model src
```

With the clients stopped, `export` moves the timers and sequence counters, and with `entities: memory` the entities; with `memory+db` the cluster works on the same database as stateless. Idempotent answers and requests in flight are not moved.
