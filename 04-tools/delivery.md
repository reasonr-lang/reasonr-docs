# Delivery

`reasonr-deploy` takes a product from its platform's repository to its environments. An environment is described once, in the platform's `deploy/environments/<name>/`, and deployed one of three ways: Kubernetes with GitOps, an Ansible collection with Docker Compose, or the same collection with Linux services. The engine and every dependency are joined only by connections, so the engine's `engine.yaml` names them the same in every way.

## The description

```text
deploy/
  defaults.yaml                 what every environment shares
  environments/staging/
    environment.yaml            the way, the artifact, the engine's roles and variables, the dependencies
    inventory.yaml              the hosts (Compose, Linux services)
    secrets.yaml                references to the secrets (env, file, vault), never values
    engine.yaml                 the engine's configuration in this environment
```

```yaml
deploy: compose                       # kubernetes, compose or systemd
artifact: {image: "acme-engine:1.4.0", model: .deps/acme-model/src}
engine:
  roles: {api: 2, "timers,dispatch": 1}
  env:
    REASONR_DSN: "postgres://acme:${secrets.pg-password}@${connections.postgres}/acme"
dependencies:
  postgres: {placement: compose, version: "19", hosts: [vm1]}
  vault: {placement: compose, version: "2.2", hosts: [vm1]}
  s3: {placement: compose, version: "1.0.7", server: rustfs, hosts: [vm1]}
domains: {app: https://app.acme.example, sso: https://sso.acme.example}
```

`reasonr-deploy check` refuses a description that deploys a dependency the engine does not use or misses one it does, places a dependency where the way cannot reach it, spreads a PostgreSQL cluster of Linux services over distributions (its replicas are physical copies), leaves a variable the engine reads unset, or names a secret `secrets.yaml` does not; it warns of a version outside the release's support matrix (PostgreSQL 17–19, Vault 1–2 and OpenBao, Keycloak 26, RustFS 1).

## The three ways

| | Kubernetes | Compose | Linux services |
|---|---|---|---|
| Applied by | Argo CD, from a GitOps repository | the collection's playbook | the collection's playbook |
| PostgreSQL | CloudNativePG | the official image | Patroni by autobase |
| Vault | its chart on raft, kept unsealed by a keeper | the image on raft | the binary, a raft cluster |
| Keycloak | its operator | the image | the distribution on Java 21 |
| S3 | RustFS | RustFS | RustFS, distributed |
| Presidio (the egress guard's recognizer) | a Deployment and its Service | the analyzer's image, several behind a proxy | the pip package in a virtual environment, spaCy's models of the languages |
| The engine | a Deployment per role | a container per role | a unit per role, in the release's archive |

```sh
reasonr-deploy render staging                    # Compose, Linux services: inventory.yml, group_vars, site.yml
ansible-playbook -i .deploy/staging/inventory.yml .deploy/staging/site.yml

reasonr-deploy image staging-k8s                 # Kubernetes: the engine's image with the model
reasonr-deploy secrets --kubernetes staging-k8s | kubectl apply -f -
reasonr-deploy render -o <gitops>/staging-k8s --repo <gitops URL> --path staging-k8s staging-k8s
kubectl apply -f <gitops>/staging-k8s/argocd/root.yaml
```

The secrets never enter a repository: Ansible looks them up as it runs, and in Kubernetes the manifests name a Secret that `secrets --kubernetes` makes from the references.

## The pipelines

A product's CI calls `reasonr-deploy`'s pipelines; `reasonr new --ci github|gitlab` writes the calls. On GitHub they are reusable workflows (`uses: reasonr-lang/reasonr-deploy/.github/workflows/model.yml@vX.Y.Z`), on GitLab CI/CD components (or `include: remote` of `templates/<name>.yml`):

| | What it does |
|---|---|
| `model` | the model's checks; in a pull request only the tests the change may affect; the release's two compatibility checks |
| `platform` | the tools, the pinned parts, the checks; on main the image by digest, signed, with its SBOM |
| `promote` | on a part's tag, a merge request moving its pin in the platform, merging itself once green |
| `deploy` | the environment from main; a preview per merge request, removed when it closes |

A model's release thus reaches staging with no step by hand: its tag opens the platform's merge request, which merges once green; main's pipeline renders the environment and Argo CD or the playbook applies it. Production takes the same merge request, merged by a person.

**The compatibility of releases.** During a rollout the old and the new engines run together on the migrated schema, so every release checks that the previous release's tests pass on a database the new one migrated, and that both engines serve it at once, each running its own tests. It also checks the apps of the two releases before: a phone keeps its app until its store updates it, and the app draws the new screens with the primitives it was built with, so `reasonr check --against-ui` compares the model's primitives with those releases' (E1110).

**A migration's plan.** `reasonrd migrate --plan` prints what bringing the stores to the model would do: every statement with its time, in a transaction rolled back; the tables whose writes wait from a statement until the migration commits, with their size; and what runs after the transaction without such a lock (indexes built concurrently, new key columns filled). Run it on a copy of production, such as a drill's restore. With `engine.migration.refuseRows` in the description, every migration runs its plan first and stops the release when a lock falls on a bigger table.

**A migration with the engine stopped.** A change the previous release cannot read while it still runs — a field that becomes `@sensitive` (E1109) — takes two releases on a rolling update. `engine.migration: {stopped: true}` makes it one, with downtime: every engine process stops on every host, `reasonrd migrate --stopped` runs once, the release starts. Compose and Linux services; in Kubernetes scale the engine to 0 and run the migration as a Job.

## Updating

| What | How |
|---|---|
| The model, the integrations, the interface | their releases, promoted by merge requests |
| The framework | Renovate with `reasonr-deploy`'s preset (`extends: ["github>reasonr-lang/reasonr-deploy//renovate/default"]`): every pin of a ReasonR release in one merge request per repository, merged when green |
| A dependency | its version in `environment.yaml`, updated an instance at a time; PostgreSQL's major update below |

## Updates without a stop

An environment whose every part runs in two or more instances (three where a part needs a quorum) has no single point of failure, and no update stops it: no user action fails, and the latency's p99 stays within 2 s. A part in one instance stops what depends on it while it updates, for seconds. The description chooses:

```yaml
engine:
  roles: {api: 2, "timers,dispatch": 1}
  migration: {refuseRows: 100000}         # a migration that would block a bigger table stops the release
dependencies:
  postgres: {placement: compose, version: "19", hosts: [vm1], instances: 2}   # Patroni, an etcd of three
  vault: {placement: compose, version: "2.2", hosts: [vm1], instances: 3}     # raft
  keycloak: {placement: compose, version: "26.5", hosts: [vm1], instances: 2}
  s3: {placement: compose, version: "1.0.7", server: rustfs, hosts: [vm1], instances: 3}
balancer: {placement: compose, version: "3.0", hosts: [vm1]}                  # hosts: HAProxy before the api role
```

| | Kubernetes | Compose | Linux services |
|---|---|---|---|
| The engine | a rolling update, a disruption budget | its processes recreated one at a time behind the balancer | its hosts one at a time behind the balancer (HAProxy, keepalived's floating address over two hosts or more) |
| A dependency in several instances (`instances`) | CloudNativePG's cluster (its primary switched over), Keycloak's operator, StatefulSets for RustFS and Vault's raft | the instances in its project behind a proxy at its usual port, recreated one at a time | a host each |
| PostgreSQL's major update | a cluster beside: `cluster` and `from` | a cluster beside, by itself | a cluster beside on other hosts: `cluster`, `from` and `etcd`; on its own hosts `pg_upgrade`, with a stop |

**The engine's side.** A stopping process drains: `/readyz` answers 503 for `drain` (5 s) while it still serves, so the balancer takes it out first. The apps repeat a request over a lost connection or a 502–504, a command with its idempotency key. A store answering unavailable for now — PostgreSQL switching its primary over — is waited out by the engine for up to 3 s before it answers 503. The effect stream waits at a unit of a tenant only the other release knows. An app sees the new model in a header and takes it at its next screen.

**Migrations.** An index on a table with rows is built concurrently after the migration's transaction, new key columns are filled a page at a time, and the migration holds no lock writes wait on for long. A new key column on a type with rows is a change in two steps: rows the previous release writes during the rollout miss it, so the pipeline runs `reasonrd migrate --finish` once the rollout is over, and the index's queries stay behind a flag until then (W1104). A stored field renamed, or its `@sensitive` changed, is refused in one release (E1109): split it over two.

**PostgreSQL's major update.** A cluster's replicas are copies of its files, which differ between majors, so `pg_upgrade` stops a cluster however many replicas it has. With several instances the next major's cluster is made beside the serving one, its schema copied and its tables filled by logical replication while the old one serves; then writes wait seconds while the new one takes the old one's last change and the connection turns to it. The old cluster is kept for a rollback. In Compose a newer `version` does it all; in Kubernetes the description names both clusters, and an upgrade Deployment turns the Service `postgres` once the new one is in step:

```yaml
postgres: {placement: kubernetes, version: "19", instances: 2, cluster: postgres-19, from: {cluster: postgres, version: "18"}}
```

On Linux services a host runs one Patroni, so the new cluster goes on other hosts, on the old one's etcd. The engine's and Keycloak's connections name both clusters' members and take the writable one; the new cluster is read-only to them until the cutover, which the playbook makes after the engine took those connections:

```yaml
postgres: {placement: systemd, version: "19", hosts: [vm2, vm4], cluster: postgres-19, from: {version: "18", hosts: [vm1, vm3]}, etcd: [vm1, vm3, vm2]}
```

Remove `from` once the new cluster serves: in Kubernetes the old one is deleted; on Linux services its Patroni is left to its hosts, to stop. In Compose, `reasonr_postgres_drop_previous: true` drops the old one. While the new one fills, the old one's primary holds the subscriptions' slots: in Kubernetes from PostgreSQL 17 its replicas keep them, so it may switch over; otherwise (Compose, or an older major) a switchover of the old cluster loses them, and the update begins again with the new cluster removed, and its WAL archive (`pg<major>` in the backups' bucket), which a new cluster refuses to archive into — the upgrade says so.

**Roles with state.** An engine kind may run a role whose processes keep state — the replicated engine's nodes, each with its journal and snapshots. `engine.state` names it with the ports its instances reach each other at; each instance keeps a directory that outlives it and is updated one at a time, the next only once the one before is ready — caught up with the others; at the first start they start together. `engine.after` runs `reasonrd` commands once after the rollout: the replicated engine's `cluster upgrade`, which changes the model's program under the running cluster at one journal point (the state re-encoded by name, the gateways following):

```yaml
engine:
  roles: {api: 2, node: 3, "timers,dispatch": 0}   # 0 takes away the defaults' role
  state: {node: {ports: [7100, 7200]}}           # on Linux services: hosts, an instance on each
  after: [[cluster, upgrade]]
```

| | Kubernetes | Compose | Linux services |
|---|---|---|---|
| The instances | a StatefulSet: a claim each (`volume`), a headless Service naming them | a service each with its volume | a unit each on its `hosts`, its `StateDirectory` |
| `engine.after` | a hook after Argo CD's sync | a play after the engine's | |

Every engine process is given `REASONR_ROLE` and `REASONR_MEMBERS` (`1=host,2=host,…`), an instance `REASONR_MEMBER` and `REASONR_STATE`; the replicated engine takes them with `replicated.deployed: { raft: 7100, wire: 7200 }`.

**The measure.** `reasonr-deploy probe` sends the environment's real API the load of the platform's `deploy/probe.yaml` — what a user does, signed in as a test user — while an update is applied, repeated as the apps repeat, and reports the failed actions, p50 and p99, and the longest gap; it exits 1 above the budget. An answer without its expected text (`expect`) is a failed action too. `--url` and `--sso` reach the API another way (from inside a cluster, where a port forwarded from outside reaches one process only).

## Backups and restores

Where an environment has its S3, its backups go to the bucket `backups` there, versioned and locked for 30 days: PostgreSQL's WAL as it fills and a daily base backup by Barman Cloud (any point of the last 30 days), Vault's daily snapshot, and every tenant's daily `reasonrd export`, kept a year.

```sh
reasonr-deploy restore [--to 2026-12-14T10:00:00Z] [--into restore] staging   # beside it
reasonr-deploy drill [--to …] staging                                          # restored, checked, timed, deleted
```

A restore keeps three rules: every store goes to one point in time, and a store elsewhere is refused; the forget journal is replayed from the environment's own, at its latest point, before the engine takes traffic, so a person forgotten after the backup stays forgotten; no point older than the backups' retention. The drill also runs `CHECK` against the restored environment and prints its time to recover; in Kubernetes, given the probe's password (`PROBE_PASSWORD`), it then updates the restored environment under `deploy/probe.yaml` — its PostgreSQL's primary switched over, its engine rolled — and fails on a failed action or a p99 over the budget. A scheduled pipeline runs it monthly.

The engine's side is in [the engine's commands](engine-commands.md#operations): `reasonrd export`, `import` and `verify`, `reasonrd sensitive replay`.
