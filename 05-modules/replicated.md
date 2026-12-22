# replicated

`reasonr-replicated` is the replicated engine kind (`engine: replicated`): a ReasonR model run as a **replicated state machine**. A cluster of 3 or 5 nodes agrees on one order of the commands and every node applies them to its state in memory: commands are linearizable, with no locks, version conflicts or reruns, and a node's failure loses no accepted command. The model and its clients are the stateless kind's; [engine kinds](../03-engine/kinds.md#replicated) compares the two.

The module is **not open source**: nothing public requires it, and the standard `reasonrd` does not link it. Its documentation — the cluster's configuration and operations — comes with it.

## Getting it

Each release carries a binary plugin built for each platform of the official `reasonrd` of its version, which `plugins:` in `engine.yaml` loads:

```yaml
engine: replicated
plugins: [./replicated_<version>_reasonrd-<reasonrd version>_<os>_<arch>.so]   # relative to this file
```

In an image: `FROM ghcr.io/reasonr-lang/reasonrd:<version>` and the plugin copied into `/opt/reasonr/plugins/`. The plugin loads only into the `reasonrd` it was built for.

## For the model

Projections are written to the database after commit, so a projection with a unique index does not build on this kind, and a command that checks a projection's row (`if [martId]`) is a fault. Everything else behaves as on stateless. The model's tests run on a cluster in one process:

```sh
reasonrd test --driver api --config engine.replicated.yaml src
```

## Moving between kinds

`reasonrd export` moves a model's state from the stateless kind to a cluster and back, with the clients stopped; the model does not change.
