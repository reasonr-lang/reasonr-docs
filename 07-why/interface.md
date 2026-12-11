# Why: the interface

All from the engine's plan 0006 unless said otherwise.

## Screens from primitives, not pixels

**Chosen:** the product engineer assembles screens from primitives bound to queries and commands; UI developers implement the primitives; a layout has no styles, loops or expressions beyond conditions, and what it cannot say is a new primitive. The automatic interface, a layout and an own primitive are one mechanism. **Instead of** a UI language that grows into a general-purpose one. (RFC [§22.1](../06-specification/rfc/22-interface-ui.md#221-the-idea-and-the-levels), [§36](../06-specification/rfc/36-risks.md#36-risks), §37.1.)

## Binding by name and type

**Chosen:** an argument comes from the nearest scope by name, a command's target by type, else an input; values from data start a form, values from parameters are fixed. **Because** no glue code between a screen and its data; `reasonr explain` shows where each comes from. (RFC [§22.4](../06-specification/rfc/22-interface-ui.md#224-binding).)

## Typing primitives

**Chosen:** type variables with constraints and variants only in primitive declarations; the compiler infers them in a layout. **Because** business code has no generics, and the catalog still needs them. (RFC [§22.7](../06-specification/rfc/22-interface-ui.md#227-primitives), §37.1.)

## A UI program apart from the schema

**Chosen:** the interface compiles into its own program beside the model's schema. **Instead of** apps and screens as types of the schema, which storage and compatibility would see. (Decision 2.)

## The catalog in the compiler

**Chosen:** `std/ui.rr` embedded in the compiler and included in every module implicitly. **Instead of** a catalog module every model includes. (Decision 3.)

## Conditions and data on the server

**Chosen:** `visible:` conditions and binding expressions compile to bytecode and run on the server; a screen's data is one request, one snapshot. **Instead of** a second interpreter in the browser, and a request per node. (Decisions 4–5.)

## The app API, not the model API, for apps

**Chosen:** an app's API calls only its places' methods; the arguments come whole from the client, and the command checks access and rules as on any call. **Instead of** the server recomputing fixed arguments, double work with no gain, as screen parameters come from the client too. (Decision 6.)

## React and Ant Design, a built-in build

**Chosen:** TypeScript, React and Vite; the runtime independent of the component library, the standard catalog on Ant Design; a built-in build embedded in `reasonrd`, so a model without primitives of its own needs no Node; a platform's own primitives in its build, checked against the generated props. (Decisions 7–9.)

## Sign-in, WebSockets, texts, codes

**Chosen:** test sign-in in test mode, OIDC in production (later the engine's session, plan 0035); the WebSocket's token in a subprotocol, never in the URL that proxies log; a screen's description in the user's language only; the interface's codes in E07xx and W13xx; the old layout syntax removed at once. (Decisions 1, 10, 11, 13, 14.)

## The browser runner

**Chosen:** Playwright in a module of its own, Chromium by default. **Instead of** chromedp (Chrome only, no auto-waiting) or a runner on Node with its own report. (Decision 12.)

## Texts by key, names as a fallback

**Chosen:** layout strings are the base language; model texts and translations are `texts` blocks the compiler checks; a missing text reads as the name in words. **Because** an app works before anyone writes a text. (RFC [§22.11](../06-specification/rfc/22-interface-ui.md#2211-texts-and-languages), §37.1.)

## Places for tests

**Chosen:** a test does not know the interface; the runner goes through every place a step has, in as many runs as the busiest step has places; `given` goes through the API. **Instead of** a test naming its place (`via`). **Because** one test checks every way a user can do the step, without a combinatorial explosion. (RFC [§27.3](../06-specification/rfc/27-acceptance-tests.md#273-running-on-different-drivers), §37.1.)
