# Framework flags

The framework's repositories release together under one version. A change that breaks a contract between them — a port's method, a store's table, a bytecode instruction — ships to `main` switched off behind a framework flag, and a later release, when every repository is ready, turns it on. These flags are the framework's own; a model's feature flags are [another thing](operations.md#feature-flags).

## Run-time flags

```yaml
# engine.yaml
framework:
  flags:
    port.loadRows: true      # read a tenant's entities in batches when it moves
```

```sh
REASONR_FLAGS=port.loadRows,-other.flag reasonrd serve …   # on, off: the environment applies after the configuration
reasonrd flags --config engine.yaml                         # the flags this binary has, their state and releases
reasonrd flags --format json
```

```text
port.changeKeys          on  (default on; reasonr-engine; since 0.8.0, on 0.8.0, gone 0.8.2) The change feed carries the keys and versions of the records a unit wrote, not only their types
port.loadRows            on  (default on; reasonr-engine; since 0.7.11, on 0.8.0, gone 0.8.2) Load a batch of rows in one round trip (port.RowBatchReader) where the engine reads many rows by identifier
```

Each flag is declared once, in Go, by the repository that owns it, with the release it shipped in switched off (`Since`), the release that turned it on by default (`On`) and the release its old path goes in (`Remove`). A name the binary does not have — a flag removed since, or a typo — is reported and ignored, so a configuration that still sets a removed flag keeps working.

| Flag | Since | What it switches |
|---|---|---|
| `port.loadRows` | 0.7.11, off; on from 0.8.0; the old path gone in 0.8.2 | A store's `LoadRows` (PostgreSQL and MongoDB have it) loads a thousand rows in one round trip where the engine reads many by identifier: `reasonrd tenant move` and `context move` |
| `port.changeKeys` | 0.8.0, on; the old path gone in 0.8.2 | The change feed carries the keys and versions of the records a unit wrote, so the instances' entity caches drop just those ([engine kinds](kinds.md#the-entity-cache)); off, a change drops every cached record of its types — for a rolling update from 0.7.x |

## Build-time flags

Code that must not even compile in — a writer of something older engines cannot read — takes a build tag instead, `reasonr_<name>`, which [`reasonr-build`](plugins.md#building-a-binary) sets from its manifest:

```yaml
# components.yaml
flags: [brnone]            # go build -tags reasonr_brnone
```

`reasonrd flags` names the build flags a binary was built with; a binary plugin takes its binary's. With `brnone` the compiler writes the instructions `br.none` and `br.some` (a test for none and the branch after it in one), which every engine since 0.7.11 reads; a program built with it does not load in an older engine.

## The rule

- A flag lives at most two releases after it turns on by default; then its old path goes, and the flag with it.
- The conformance suites of the ports run with the flags at their defaults and once more with each flag set the other way; `make test-flags` runs the distribution's end-to-end tests the same way, and the compiler's tests with each build flag.
- The release plan lists every flag the repositories declare and what the release does about each: ships it off, turns it on, its old path due — or overdue, which stops the release.

## API checks

Every Go repository's CI runs `make api-diff`: `apidiff` of each module against its last tag. An incompatible change — a method added to an interface others implement, a removed function, a struct that stops being comparable — fails, unless it ships behind a flag or a commit since the tag says why with a line `Breaks-API: <why>`. The npm packages keep API Extractor's report of their API in `etc/<package>.api.md`; `npm run api` fails when it differs, so an API change is committed with its report and a review sees it (`npm run api -- --local` writes it).

`reasonr-release plan` lists the release's API changes, repository by repository: each Go module's against its last tag (the new one built at the release's revision of every repository) and the npm reports that changed. An incompatible Go change nobody accepted is a problem of the release.
