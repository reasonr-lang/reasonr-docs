# The distribution

`reasonr-dist` is the standard `reasonrd`: the engine with the official plugins.

| Plugin | Gives |
|---|---|
| [stateless](stateless.md) | the default engine kind |
| [PostgreSQL](postgres.md), [MongoDB](mongodb.md) | the stores |
| [Kafka](kafka.md) | the bus, the requests' transport |
| [Vault](vault.md) | the master key |
| [the web](web.md) | the built-in interface, the web test driver |

The engine's core adds the memory stores, the HTTP ingress, the `oidc`, `jwt` and `keys` authenticators, the local key service, the `memory`, `log` buses and the test drivers `memory`, `api` and `mcp`.

## Getting it

```sh
go install github.com/reasonr-lang/reasonr-dist/cmd/reasonrd@v0.7.11
v=0.7.11; a=reasonrd_${v}_$(go env GOOS)_$(go env GOARCH).tar.gz
curl -fsSLO https://github.com/reasonr-lang/reasonr-dist/releases/download/v$v/$a
curl -fsSL https://github.com/reasonr-lang/reasonr-dist/releases/download/v$v/SHA256SUMS | grep " $a$" | shasum -a 256 -c -
docker pull ghcr.io/reasonr-lang/reasonrd:$v
```

The official builds (linux amd64 and arm64 with glibc 2.36 or later, macOS arm64) are built with cgo and `-trimpath`, so they load binary plugins; one built from source with `go install` loads a plugin built for it with `reasonr-build --host`. `engine.example.yaml` (in memory) and `engine.postgres.yaml` in the repository are starting points for a configuration.

## Checking it

Its tests run every plugin on the example models through the whole engine: the stores (`REASONR_TEST_POSTGRES`, `REASONR_TEST_MONGODB`), the bus (`REASONR_TEST_KAFKA`), the key service (`REASONR_TEST_VAULT`), the web driver in a browser, and a binary plugin loaded into the release build.

A platform that needs another set (its own adapter, a native module, the replicated kind) builds its own binary from a manifest ([plugins](../03-engine/plugins.md)).
