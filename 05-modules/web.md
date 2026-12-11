# The web

`reasonr-web` is the web interface of every model: the React runtime that draws the screens the engine describes, the standard catalog's implementations on Ant Design, the `reasonr-ui` tool for a platform's own primitives, and the `web` test driver that runs acceptance tests in a browser.

| Part | What |
|---|---|
| `@tycheg/reasonr-runtime` | the app shell, sign-in (test mode, the session, OIDC), screen descriptions, data, forms, navigation, notifications, the labels for tests, the automatic interface |
| `@tycheg/reasonr-std-ui` | the [standard catalog](../02-language/catalog.md) on Ant Design, with its theme |
| `@tycheg/reasonr-vite` | `reasonr-ui` (`dev`, `test`, `build`, `types`, `typecheck`) and the Vite plugin for a platform's catalogs |
| the bundle (a Go plugin) | the built-in build, which `reasonrd` serves without Node.js |
| the driver (a Go plugin) | `reasonrd test --driver web` on Playwright, and `reasonrd web install` |

The standard `reasonrd` links the bundle and the driver.

## A platform's build

A platform with primitives of its own builds the interface itself:

```sh
npm install -D @tycheg/reasonr-vite
reasonr-ui types --model ../model/src     # types/: the props of every primitive the model uses
reasonr-ui dev --model ../model/src       # hot reload; the API proxied to reasonrd dev on :8080
reasonr-ui test && reasonr-ui typecheck && reasonr-ui build   # dist/ with its manifest reasonr-ui.json
```

`ingress[].ui.dir` serves `dist/`, and `ui.proxy` the dev server ([the interface](../03-engine/interface.md)). The settings are in the build's `package.json`:

```json
"reasonr": {
  "default": "catalogs/antd",
  "apps": { "Rider": "catalogs/theya" },
  "types": "types"
}
```

- **Catalogs.** A catalog is a design system's implementations: `<Primitive>.tsx` for a shared primitive or a catalog one it replaces, `<Context>/<Primitive>.tsx` for a bounded context's own (`Booking/RideMap.tsx` is `Booking.RideMap`). `default` is the catalog of the apps without their own; `apps` gives an app its own catalog, another design system without the standard catalog's styles. An implementation is looked up in the app's catalog, then the standard catalog, then the automatic interface.
- **Types.** `reasonr-ui types` writes `types/index.ts` (the shared primitives, and `PrimitiveProps` by full name) and a file per bounded context with its types and its own primitives' props. A primitive bound to a model type gets that type (`data?: Trip`). `reasonr-ui typecheck` fails an implementation that requires props the runtime does not pass, or types them as `any`.
- **Tests.** Every implementation has its `<Primitive>.test.tsx`, or `reasonr-ui test` fails naming it. `@tycheg/reasonr-vite/testing` gives what the runtime would pass: `testRR()` (the test labels), `testCommand()` (a command's props with a mock `submit`), `testItems()` (children and parts), and `renderOnScreen` for an implementation that reads its screen.
- **The primitives page.** `reasonr-ui dev` serves `/ui/_primitives`: every primitive of the model drawn on values of the model's types, for the UI developer to look at.
- **At start** `reasonrd` checks the apps' primitives against the build's manifest and warns about a web app's primitive no implementation covers (C0016).

## The theme

The standard catalog's theme is Ant Design's tokens over a light or a dark scheme, chosen by the user or the system and remembered in the browser; a compact density on wide screens and a comfortable one on phones. A catalog of another design system brings its own. Maps follow the scheme with `ui.map.style_dark`.

## The labels

The runtime labels every element a test needs (`data-rr`): a screen, a place, an input, a submit, a result, a row, a notification, an error. An implementation puts the `rr` it gets on its elements, and in development mode the engine checks that each implementation sets every label. So the web driver finds elements by the model's names, never by CSS.

## The test driver

```sh
reasonrd web install --with-deps              # Chromium
reasonrd test --driver api,web --coverage ui src
reasonrd test --driver web --place Dispatch.RidePage:Ride.Cancel --artifacts shots/ --headed src
```

`given` goes through the test API; the `when` step and the `then` queries go through the apps' places; a step with several places runs the test once per place. `--navigate` reaches a screen from the menu, `--artifacts` keeps screenshots of failures, `--headed` shows the browser. See [testing in CI](../04-tools/testing.md).
