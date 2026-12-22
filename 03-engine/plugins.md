# Plugins and distributions

The engine is a core and plugins. Each kind of infrastructure is a **port** (a Go interface): a store, a bus, a key service, a transport, a codec, a UI bundle, an engine kind, a test driver. An **adapter** implements a port, and the configuration picks one by its `type`. A **binary** is the core with a set of plugins: the standard `reasonrd` has the official ones, and a platform builds its own with what it needs.

## The contracts

| Package | For |
|---|---|
| `github.com/reasonr-lang/reasonr-engine/port` (a module with no dependencies) | adapters: the byte-level ports, `registry` (`RegisterStore`, `RegisterBus`, `RegisterKMS`, `RegisterTransport`, `RegisterCodec`, `RegisterCommand`, `RegisterUIBundle`, …) and `porttest`, the conformance suites |
| `github.com/reasonr-lang/reasonr-engine/kind` | engine kinds and test drivers: `Kind`, `Host`, the kernel, `RegisterKind`, `RegisterDriver` |
| `github.com/reasonr-lang/reasonr-compiler` (the package `reasonr`) | native modules: `RegisterNative`, `RegisterNativeType` |

A plugin requires its contract alone and registers itself in `init()`:

```go
package oracle

import (
	"github.com/reasonr-lang/reasonr-engine/port"
	"github.com/reasonr-lang/reasonr-engine/port/registry"
)

func init() {
	registry.RegisterStore("oracle", func(n *port.Node, d registry.Deps) (any, error) { return open(n) }, registry.PersonalData)
}
```

Its tests run the byte-level suites of `port/porttest` against a live store, bus, hub link or key service: the engine lays a model out, encrypts and computes the keys; the adapter only writes, reads and searches what it is given.

- **Readiness.** A store that implements `port.Pinger` (`Ping(ctx) error`, one round trip) is asked by `/readyz`, at most once a second: a main store that does not answer takes the process out of the balancer ([operations](operations.md)). A store without it is taken as ready.
- **An engine kind's metrics.** The `kind` package exposes only what a kind needs: the `Host` gives a metric of the engine's catalog by its name (`h.Counter("reasonr_commands_total")`, `h.Gauge(…)`, `h.Histogram(…)`), and a kind declares its own once with `kind.RegisterMetrics(kind.Metric{Name, Kind, Help, Labels, ReadBy})`; they join `reasonrd telemetry metrics` and the dashboards. The engine's telemetry itself stays inside it.

## Building a binary

```yaml
# components.yaml
module: example.com/acme/engine
binary: acme-engine
engine: github.com/reasonr-lang/reasonr-engine v0.7.11
port: github.com/reasonr-lang/reasonr-engine/port v0.7.11
plugins:
  - github.com/reasonr-lang/reasonr-stateless/src v0.7.11
  - github.com/reasonr-lang/reasonr-postgres/src v0.7.11
  - example.com/acme/reasonr-oracle v1.2.0
replace:
  example.com/acme/reasonr-oracle: ./oracle      # a local checkout while developing
flags: [brnone]                                  # build-time framework flags: -tags reasonr_brnone
```

```sh
reasonr-build -f components.yaml -o acme-engine
docker run --rm -v "$PWD:/work" reasonr-builder -f components.yaml -o acme-engine   # without a local Go
reasonr-build -f components.yaml --main cmd/acme-engine/main.go                     # keep the module's own go.mod
reasonr-build -f components.yaml --compiled compiled -o acme-engine                 # with a model's program compiled to Go
```

The calls are compiled in, as fast as code added by hand. `flags` are the [framework's build-time flags](framework-flags.md#build-time-flags); `--compiled` links a model's [compiled program](compiled.md). Every module of a build must require one version of the contract; the builder names the ones that differ. A private plugin is fetched as Go fetches private modules (`GOPRIVATE` and git credentials). A model with [native modules](../02-language/native-modules.md) runs on a binary built this way, its `reasonr.yaml` naming that binary or its image.

## Binary plugins

A built `reasonrd` loads plugins without being rebuilt: the same packages built as a Go plugin (`.so`) for that binary.

```yaml
# plugin.yaml
module: example.com/acme/oracle-plugin
binary: oracle.so
plugins:
  - example.com/acme/reasonr-oracle v1.2.0
```

```sh
reasonr-build -f plugin.yaml --host "$(command -v reasonrd)" -o plugins/oracle.so
reasonrd --config engine.yaml --model src        # engine.yaml: plugins: [plugins/oracle.so]
reasonrd migrate --plugin plugins/oracle.so --model src
```

The builder takes the binary's Go, platform, flags and every module's version, and refuses a plugin that needs a newer version of one. At load the binary compares the plugin's build with its own and names each difference. Linux and macOS, with cgo, as the official builds are; elsewhere, link by a manifest. The replicated engine kind is delivered this way.

## The standard reasonrd

The distribution `reasonr-dist` links the engine with the stateless kind, the PostgreSQL, MongoDB and Kafka adapters, the Vault key service, and the web bundle and test driver. Its releases are built for linux (amd64, arm64) and macOS (arm64) with their checksums, and as the image `ghcr.io/reasonr-lang/reasonrd`.

## Why

- [A narrow contract for plugins](../07-why/engine.md#a-narrow-contract-for-plugins): adapters that do not depend on the engine's insides.
