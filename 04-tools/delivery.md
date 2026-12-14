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

A product's CI calls `reasonr-deploy`'s pipelines; `reasonr new --ci github|gitlab` writes the calls. On GitHub they are reusable workflows (`uses: tycheg/reasonr-deploy/.github/workflows/model.yml@vX.Y.Z`), on GitLab CI/CD components (or `include: remote` of `templates/<name>.yml`):

| | What it does |
|---|---|
| `model` | the model's checks; in a pull request only the tests the change may affect; the release's two compatibility checks |
| `platform` | the tools, the pinned parts, the checks; on main the image by digest, signed, with its SBOM |
| `promote` | on a part's tag, a merge request moving its pin in the platform, merging itself once green |
| `deploy` | the environment from main; a preview per merge request, removed when it closes |

A model's release thus reaches staging with no step by hand: its tag opens the platform's merge request, which merges once green; main's pipeline renders the environment and Argo CD or the playbook applies it. Production takes the same merge request, merged by a person.

**The compatibility of two releases.** During a rollout the old and the new engines run together on the migrated schema, so every release checks that the previous release's tests pass on a database the new one migrated, and that both engines serve it at once, each running its own tests.

**A migration's plan.** `reasonrd migrate --plan` prints what bringing the stores to the model would do: every statement with its time, in a transaction rolled back, and the rows rewritten after it. Run it on a copy of production, such as a drill's restore.

## Updating

| What | How |
|---|---|
| The model, the integrations, the interface | their releases, promoted by merge requests |
| The framework | Renovate with `reasonr-deploy`'s preset (`extends: ["github>tycheg/reasonr-deploy//renovate/default"]`): every pin of a ReasonR release in one merge request per repository, merged when green |
| A dependency | its version in `environment.yaml`; PostgreSQL's major update runs as it is applied (`pg_upgrade` into a new cluster, the old one kept for a rollback; autobase's on Linux services) |

## Backups and restores

Where an environment has its S3, its backups go to the bucket `backups` there, versioned and locked for 30 days: PostgreSQL's WAL as it fills and a daily base backup by Barman Cloud (any point of the last 30 days), Vault's daily snapshot, and every tenant's daily `reasonrd export`, kept a year.

```sh
reasonr-deploy restore [--to 2026-12-14T10:00:00Z] [--into restore] staging   # beside it
reasonr-deploy drill [--to …] staging                                          # restored, checked, timed, deleted
```

A restore keeps three rules: every store goes to one point in time, and a store elsewhere is refused; the forget journal is replayed from the environment's own, at its latest point, before the engine takes traffic, so a person forgotten after the backup stays forgotten; no point older than the backups' retention. The drill also runs `CHECK` against the restored environment and prints its time to recover; a scheduled pipeline runs it monthly.

The engine's side is in [the engine's commands](engine-commands.md#operations): `reasonrd export`, `import` and `verify`, `reasonrd sensitive replay`.
