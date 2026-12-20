# The interface

From each app the compiler builds a description of its screens independent of any platform; the engine serves it through the **app API**, and a platform's **runtime** draws it with its primitives' implementations. The model is never sent to a client: only the operations of the app's screens. RFC [§31.4](../06-specification/rfc/31-the-default-engine-implementation.md#314-ui).

## The app API

| Request | What |
|---|---|
| `GET /app/{App}` | the manifest: the title, the language, the model's languages, the runtime's texts in it, the menu, the screens with their descriptions' hashes, the places, the tenant's brand, the push key |
| `GET /app/{App}/screens/{Screen}.{hash}.json` | a screen's description: nodes, bindings, labels, the types it uses; cached forever |
| `GET /app/{App}/{Screen}?parameters` | the screen's data in one answer: its nodes' query results, each row's visibility, the hidden nodes, the read position |
| `GET /app/{App}/{Screen}/{node}?args=…` | a place's query: filters, the next page, a picker's search |
| `POST /app/{App}/{Screen}/{node}` | a place's command: the target and the inputs; a rejected command is 200 with `"status": "rejected"`, so a form shows the errors and the browser logs no failure |
| `POST /app/{App}/_receipts` | what reached the user: an error or a notification shown, a screen opened |
| `GET /app/{App}/openapi.json` | the app's contract, for its own clients |
| `GET /ui/{App}/manifest.webmanifest` | the app's web manifest, before sign-in: its title in the browser's language, its start and scope `/ui/{App}/`, the brand's colours and logo (`?tenant=` for a tenant's) |
| `GET /ui/…` | the web runtime; its page under `/ui/{App}/` links the app's manifest, so each app installs as its own |

- **A screen's data is one read.** The server runs its nodes' queries in one snapshot and evaluates the `visible:` conditions; a hidden node's queries do not run.
- **Only the app's places.** The app API calls only queries and commands that have a place in its screens, as the caller, with the model's access. A picker's search runs for a caller who may call the place's method, even without the search's own permission; the search's access and scopes still apply.
- **The client never grows with the model:** it loads the manifest and the descriptions of the screens it opens.
- **Texts** come in the user's language (`Accept-Language`) among the model's, else the app's base language; the manifest carries the runtime's own texts too ([texts](../02-language/texts.md#the-runtimes-own-words)).
- **Live screens.** A screen with a node bound `live: true` streams with `Accept: text/event-stream` on its data's request: `event: data` with the screen's data first, then, after each change that touches what its live nodes read, `event: patch` with only the nodes that changed — a node's rows as a row patch with their visibility (`{"rows":{"key":"jobId","upsert":[…],"remove":[…]},"visible":{…}}`), another node whole (`{"state":{…}}`, `null` when it is gone). Watchers of one screen with the same parameters and caller share one rerun: a thousand dispatchers watching a board cost one query a change. The web runtime watches its screens over its one WebSocket, not a stream each — a browser holds six connections to a host for all its tabs: it sends `{"watch":"<id>","path":"/app/{App}/{Screen}?…"}` on `/api/ws`, gets the same events as `{"watch":"<id>","event":"data"|"patch","data":…}`, stops with `{"unwatch":"<id>"}`, and watches again after a reconnect; a screen the engine does not stream (`{"watch":"<id>","status":…}`) rereads on change signals.
- **Receipts** (`ingress[].ui.receipts`, on in test mode) say what the user actually saw: the web test driver fails a step whose error the interface dropped. They are counted in `reasonr_ui_receipts_total`.

### How to check a live screen

**Ask the agent:** "Open the dispatch map as a stream, move a unit and show me what came."

**In the terminal:**

```sh
curl -N -H 'Accept: text/event-stream' -H 'Authorization: Test role=admin' \
  localhost:8080/app/Office/Dispatch.DispatchMap   # event: data, then event: patch per change
curl -X POST -H 'Authorization: Test actor=Unit:<unit>' -d '{"atLat":30.3,"atLon":-97.7}' \
  localhost:8080/api/Dispatch.Unit/<unit>/Locate    # the stream gets a patch of that unit's row
```

Measured on the pilot over PostgreSQL: 1,000 watchers, every change delivered to each of them in 169 ms at the median and 216 ms at the 99th percentile (100 ms of it the gathering of changes), one query a change, a patch of 238 bytes instead of the 15.8 KB of the screen.

## The web runtime

The built-in build is React and Ant Design (`@tycheg/reasonr-runtime` and `@tycheg/reasonr-std-ui`), and `reasonrd` serves it without Node.js. A platform's own build is served with `ingress[].ui.dir` (or `ui.proxy`, a dev server):

```yaml
ingress:
  - type: http
    ui:
      dir: /srv/ui                       # the platform's build
      map: { tiles: "https://tiles.example.com/{z}/{x}/{y}.png", attribution: "© OpenStreetMap contributors" }
```

- **Catalogs.** A platform's build has a catalog per design system: `catalogs/<system>/<Primitive>.tsx` for shared primitives and `<Context>/<Primitive>.tsx` for a context's own. An app may have its own catalog (a rider's app on another design system); an implementation is looked up in the app's catalog, then the standard catalog, then the automatic interface.
- **`reasonr-ui`** (the npm package `@tycheg/reasonr-vite`) builds (`build`), tests (`test`: each implementation has its `<Primitive>.test.tsx`), checks against the generated props (`types`, `typecheck`) and serves with hot reload (`dev`, with the page `/ui/_primitives` that shows every primitive on the model's values).
- **At start**, `reasonrd` checks the apps' primitives against the build's manifest (`reasonr-ui.json`) and warns about a web app's primitive no implementation covers (C0016).
- **Apps for phones** (`@platforms(…, mobile)`): with `ui.mobile` naming the mobile build's `reasonr-mobile.json` (written by `reasonr-mobile manifest`), `reasonrd` warns the same way about a primitive the mobile build does not implement (C0016); the automatic interface draws it.
- **Maps** (`Map`, `RouteMap`, `ZoneMap`, `CellMap`) draw on `ui.map`: raster `tiles` with their `attribution`, or a vector `style` (and `style_dark` for the dark theme); OpenStreetMap's tiles by default.

| `ingress[].ui` | |
|---|---|
| `dir` | the directory of a platform's build |
| `proxy` | a UI dev server's address instead, for `reasonr-ui dev` |
| `auth` | people's sign-in: `session` or `oidc` ([sign-in](sign-in.md)) |
| `map` | `tiles`, `attribution`, `style`, `style_dark` |
| `receipts` | the interface's receipts: on in test mode by default |
| `mobile` | the mobile build's `reasonr-mobile.json`, for the check of the apps for phones |
| `themes`, `theme` | the brands and the apps' brand ([brands](#brands)) |
| `push_key` | the VAPID public key the browsers subscribe to Web Push with ([push](#push-notifications)) |

## Brands

A brand is a theme of tokens both runtimes map to their catalogs: colours (`primary`, `background`, `surface`, `text`, `muted`, `danger`, `success`, `warning`, `line`, quoted: `"#b3261e"`), `font`, `radius` (pixels), `density` (`compact` or `comfortable`), `dark` (the colours of the dark theme), a `logo` and a `map_style` (`map_style_dark`) in place of `ui.map`'s. `ui.theme` is every app's (or `{App: name, default: name}`); a tenant's `theme` in `tenants` comes first, so a company runs the apps under its own name without a release.

```yaml
tenants:
  default: {}
  lonestar: { extension: lonestar, theme: lonestar }     # or { default: lonestar, Driver: night }
ingress:
  - type: http
    ui:
      theme: fareline
      themes:
        fareline: { primary: "#2f6fed", radius: 8, font: Inter }
        lonestar: { primary: "#b3261e", background: "#faf6f0", radius: 2, font: Georgia, logo: /brand/lonestar.png, dark: { primary: "#c62f27" } }
```

The engine checks each theme at the start: its tokens' names and values, and WCAG AA's contrast — text on the background and the surface 4.5:1, muted text and a button's white label on the primary colour 3:1 — in the light theme and the dark. The web maps the tokens to Ant Design's, the phone to its catalog's; the shells show the logo.

## Push notifications

An external system of the integrations' `push` type sends its request as a push notification: the request's `token`, `title`, `body` (or `text`) and `link` (or `url`) — `fields` renames them. A browser's subscription (a `DevicePushToken` on the web) gets Web Push — RFC 8030 with VAPID (RFC 8292) and the payload encrypted for it (RFC 8291) — and the service worker shows it and opens its `link` on a click; a phone's Expo token goes through Expo's push service. A subscription or a device that is gone fails for good; a push service down is retried.

```yaml
integrations:
  Push: { type: push, vapid: { private_env: VAPID_PRIVATE, subject: "mailto:ops@fareline.example" } }
ingress:
  - type: http
    ui: { push_key: "BNc…" }          # the public half: the manifest's pushKey
```

The `vapid` key's `private` (or `private_env`) is the private half, in test mode made at start when absent; `subject` is a `mailto:` or `https:` contact; `expo` is another address of Expo's service; `ttl` how long a push service keeps an undelivered notification (24 h); `timeout` a request's (10 s). `reasonrd push keys` makes a VAPID pair. `DevicePushToken` of the catalog asks the device for its token: the browser's subscription with the manifest's key; on the phone the app gives it (`setPushToken`, expo-notifications' Expo token); in test mode, without them, a token the device keeps.

## The desktop app

`reasonr-web/desktop` is the desktop shell on Wails v3, over the system's webview: an app marked `@platforms(…, desktop)` opens in a window of its own, with the engine's web runtime behind the shell's own origin (a reverse proxy), so the page and the shell talk on one origin.

- **Notifications.** A notification that comes while the window is away is the system's too, with its actions, and opens its place on a click; their count is the tray's and the dock's badge until the window is back.
- **Links.** `reasonr-office://Dispatch.Jobs?status=open` opens the app's screen; an `https` link to the engine's `/ui/` its path.
- **Files.** A file dropped from the file manager onto a `FileInput` uploads as a picked one.
- **Offline.** The screens a person read stay readable when the engine is out of reach — per person, marked stale, never the commands.
- **Updates.** The shell checks its release channel; a release installs only with the release key's Ed25519 signature over the artifact's SHA-256 (`reasonr-desktop sign` writes the channel's manifest).

`bundle-mac.sh <out> <engine> <App> <Title>` builds a macOS bundle (its link scheme `reasonr-<app>`); `reasonrd test --driver desktop` runs the web driver through the shell's proxy and bridge on the desktop apps ([testing](../04-tools/testing.md)).

[The web module](../05-modules/README.md) has the details of building a catalog.

## Mobile

The screen description is the same for every platform: a mobile runtime (React Native, or native) reads it as the web runtime does. An app declares its platforms with `@platforms`, and the build checks that each has every primitive the app uses.

## Why

- [The app API, not the model API, for apps](../07-why/interface.md#the-app-api-not-the-model-api-for-apps): a client gets only what its screens need.
