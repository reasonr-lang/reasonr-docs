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

## The lookup

A label in the user's language is the first of: that language's `texts`; the layout string or the base language's `texts` (for errors, notifications and events, their `@title`); the name in words (`bookedAt` is "Booked at"). The runtime has its own texts for the built-in errors (`forbidden`, `invalidArgument`, `wrongState`, `wrongTransition`, `unavailable`).

The compiler checks that each key names something that exists and that each placeholder is a parameter (E0714), and warns about a base-language text missing from another language of the model (W1303).

## How the engine runs it

The interface program carries every text by key and language; the runtime picks the user's language (the browser's, or the one the user chooses) and falls back as above. Errors and notifications reach the client with their key and arguments, and the client renders their text, so an API client may use its own.

## Why

- [Texts by key, names as a fallback](../07-why/interface.md#texts-by-key-names-as-a-fallback): an app works before anyone writes a text.

## In the guide

For product engineers, by task: [5.3. Words on the screen](../08-guide/5-interface/3-texts.md).
