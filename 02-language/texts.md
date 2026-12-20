# Texts and languages

What people read in an app comes from three places: the layout's strings, the `@title`s of commands, errors, notifications and events, and **`texts`** blocks that name and translate the model's terms. Nothing needs a text to work: without one, a name reads in words. RFC [§22.11](../06-specification/rfc/22-interface-ui.md#2211-texts-and-languages).

```rr
role dispatcher

enum RideStatus
  booked
  cancelled

value RideRow
  rider string
  status RideStatus

aggregate Ride
  id uuid
  rider string
  status RideStatus

  @title("Cancel the ride")
  command(dispatcher) Cancel(reason string)
    if status == cancelled
      alreadyCancelled()
      return
    cancelled(why: reason)

  @title("Cancelled: {why}")
  event cancelled(why string)
    status = cancelled

  @title("The ride is cancelled already")
  error alreadyCancelled

# file: texts.en.rr
texts en
  RideStatus.booked "Booked"
  RideRow.rider "Rider"
  Ride.Cancel.reason "Why"

# file: texts.de.rr
texts de
  Ride.Cancel "Fahrt stornieren"
  Ride.alreadyCancelled "Die Fahrt ist bereits storniert"
  Ride.cancelled "Storniert: {why}"
  RideStatus.booked "Gebucht"
  RideStatus.cancelled "Storniert"
  RideRow.rider "Fahrgast"
  Ride.Cancel.reason "Grund"
```

## Where texts come from

1. **Layout strings** are the app's base language (`@language(en)`, English by default): an app's or a screen's `@title`, a node's `label: "…"`.
2. **`@title`** on a command, an error, a notification or an event is its text in the base language, with its parameters in braces ([errors and notifications](errors-and-notifications.md#texts-for-people)).
3. **A `texts <language>` block** gives a key a text: in the base language to name it better, in another to translate it. Texts live in `texts.<language>.rr` files of any part.

## Keys

| Key | Labels |
|---|---|
| `Type`, `Type.member`, `Type.Method.parameter`, `Enumeration.value` | a type, a field, a command, a query, an error, a notification, a parameter, a value, wherever shown |
| `App`, `Screen` | an app's, a screen's title |
| `Screen:binding` | a layout node: `RidePage:Ride.Cancel`; a node without a binding is `Screen:Primitive`, a part `Screen:Part`, a field line `Screen:field`; a second one on a screen `#2` |

## Plurals and choices

A text of an error, a notification or an event, and their `@title`, may hold an ICU argument: its case follows a parameter's value.

```rr
role dispatcher

aggregate Unit
  id uuid
  offeredUntil timestamp?

  command(dispatcher) Offer(until timestamp)
    offered(until: until)
    offerArrived(seconds: (until - now).seconds)

  event offered(until timestamp)
    offeredUntil = until

  @title("A ride is offered: {seconds, plural, one {# second} other {# seconds}} to take it")
  notification offerArrived(seconds bigint)

texts de
  Unit.offerArrived "Eine Fahrt wird angeboten: {seconds, plural, one {# Sekunde} other {# Sekunden}}, um sie anzunehmen"
```

| Form | Picks |
|---|---|
| `{n, plural, =0 {…} one {…} few {…} other {…}}` | by the language's plural rules (CLDR's categories `zero`, `one`, `two`, `few`, `many`, `other`) or an exact `=N`; `#` is the number; `offset: 1` subtracts before choosing |
| `{n, selectordinal, one {#st} two {#nd} few {#rd} other {#th}}` | by the ordinal rules: 1st, 2nd, 3rd |
| `{kind, select, car {…} van {…} other {…}}` | by the value: an enumeration value or a string |

`other` is required; a plural's parameter is a number; a case may name other parameters and hold another argument. The web and the phone fill a text by their language's rules (`Intl.PluralRules`), the engine the history's texts by English's. In code a string's braces are an expression, so a form there is an error (E0714).

## The runtime's own words

Signing in, the menu's search, the periods' presets, the engine's errors: the web's and the phone's runtimes say them in English, German and Russian (`std/runtime.rr` of the compiler, the one source: the manifest brings them in the app's language; before it arrives, on the sign-in page, the runtime says them in English). Their keys are `ui.<name>` — `ui.signIn`, `ui.error.forbidden`, `ui.rule.required` — and a project gives them in another language, or other words, as its own texts. Those no context owns live in the project's `src/i18n/` folder (texts only).

```rr
texts fr
  ui.signIn "Se connecter"
  ui.signOut "Se déconnecter"
  ui.noAccess "Pas d'accès à l'application {appName}"
```

A model language the runtime has no texts of is W1304: it names how many of the runtime's texts are missing there.

## The lookup

A label in the user's language is the first of: that language's `texts`; the layout string or the base language's `texts` (for errors, notifications and events, their `@title`); the name in words (`bookedAt` is "Booked at"). The runtime has its own texts for the built-in errors (`forbidden`, `invalidArgument`, `wrongState`, `wrongTransition`, `unavailable`).

The compiler checks that each key names something that exists and that each placeholder is a parameter (E0714), and warns about a base-language text missing from another language a context or an app is translated into — one with a texts block of that language (W1303).

## Translating

`reasonr texts export --lang es [--app Rider]` writes what a language misses — every text the apps' screens read, by the key a translation gives, with its base text or the name a user reads in its place, and the runtime's — as JSON or XLIFF 2.0 for a translator or an agent; `reasonr texts import es.json` writes the translations back: into the line a text has, else the key's context's `i18n/texts.es.rr`, its app's, or `src/i18n/`. `texts.lock` keeps the hash of the base text each translation was made from, so a changed base text marks its translation stale; `reasonr check --texts es [--texts-app Rider]` fails on a text missing or stale (CI's check).

## Right to left

Arabic, Hebrew, Persian and Urdu lay the app out right to left: the page's `dir`, the catalog's direction and its own words (Ant Design's) follow the language on the web; on the phone the layout turns at the app's next start.

## How the engine runs it

The interface program carries every text by key and language; the app's manifest names the model's languages, the base one first, and carries the runtime's texts in the user's language. The runtime picks the user's language among them — the one the user chose, else the browser's or the phone's, else the app's base one — and falls back as above. Errors and notifications reach the client with their key and arguments, and the client renders their text, so an API client may use its own.

## Why

- [Texts by key, names as a fallback](../07-why/interface.md#texts-by-key-names-as-a-fallback): an app works before anyone writes a text.

## In the guide

For product engineers, by task: [5.3. Words on the screen](../08-guide/5-interface/3-texts.md).
