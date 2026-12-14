# The interface

From each app the compiler builds a description of its screens independent of any platform; the engine serves it through the **app API**, and a platform's **runtime** draws it with its primitives' implementations. The model is never sent to a client: only the operations of the app's screens. RFC [§31.4](../06-specification/rfc/31-the-default-engine-implementation.md#314-ui).

## The app API

| Request | What |
|---|---|
| `GET /app/{App}` | the manifest: the title, the language, the menu, the screens with their descriptions' hashes, the places |
| `GET /app/{App}/screens/{Screen}.{hash}.json` | a screen's description: nodes, bindings, labels, the types it uses; cached forever |
| `GET /app/{App}/{Screen}?parameters` | the screen's data in one answer: its nodes' query results, each row's visibility, the hidden nodes, the read position |
| `GET /app/{App}/{Screen}/{node}?args=…` | a place's query: filters, the next page, a picker's search |
| `POST /app/{App}/{Screen}/{node}` | a place's command: the target and the inputs; a rejected command is 200 with `"status": "rejected"`, so a form shows the errors and the browser logs no failure |
| `POST /app/{App}/_receipts` | what reached the user: an error or a notification shown, a screen opened |
| `GET /app/{App}/openapi.json` | the app's contract, for its own clients |
| `GET /ui/…` | the web runtime |

- **A screen's data is one read.** The server runs its nodes' queries in one snapshot and evaluates the `visible:` conditions; a hidden node's queries do not run.
- **Only the app's places.** The app API calls only queries and commands that have a place in its screens, as the caller, with the model's access. A picker's search runs for a caller who may call the place's method, even without the search's own permission; the search's access and scopes still apply.
- **The client never grows with the model:** it loads the manifest and the descriptions of the screens it opens.
- **Texts** come in the user's language (`Accept-Language`), else the app's base language.
- **Receipts** (`ingress[].ui.receipts`, on in test mode) say what the user actually saw: the web test driver fails a step whose error the interface dropped. They are counted in `reasonr_ui_receipts_total`.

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

[The web module](../05-modules/README.md) has the details of building a catalog.

## Mobile

The screen description is the same for every platform: a mobile runtime (React Native, or native) reads it as the web runtime does. An app declares its platforms with `@platforms`, and the build checks that each has every primitive the app uses.

## Why

- [The app API, not the model API, for apps](../07-why/interface.md#the-app-api-not-the-model-api-for-apps): a client gets only what its screens need.
