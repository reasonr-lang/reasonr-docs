# The apps for phones

`reasonr-mobile` is the interface of a model's apps on a phone: a React Native runtime (Expo) that draws the same screens the engine describes for the web, the standard catalog on the phone's own components, the `reasonr-mobile` tool, and the `mobile` test driver that runs the acceptance tests on an Android emulator or an iOS simulator.

An app is for phones when the model says so:

```rr skip
@title("Support desk") @language(en) @platforms(web, mobile) @auto
app(staff) Desk
```

| Part | What |
|---|---|
| `@tycheg/reasonr-core` | what the web and the phone share: the app API, the screen descriptions and their state, the forms, the texts, the receipts |
| `@tycheg/reasonr-mobile` | the app shell (`Root`: the menu, a stack of screens, the messages, the test sign-in), the phone's host (a label is the element's `testID` and accessibility label), the automatic interface, the `reasonr-mobile` tool |
| `@tycheg/reasonr-std-mobile` | the [standard catalog](../02-language/catalog.md) on React Native: the same properties as the web's |
| the driver (a Go plugin) | `reasonrd test --driver mobile` through Appium, and `reasonrd mobile install` |

The standard `reasonrd` links the driver.

## A platform's build

`reasonr new` gives the interface part a `mobile/` beside `web/`: an Expo app over the runtime, a catalog with the platform's own primitives and their tests, the same generated interfaces as the web's.

```sh
reasonr-mobile types --model ../../model/src   # types/: the props of every primitive, the web's
reasonr-mobile test                             # the primitives' tests (jest-expo)
reasonr-mobile manifest                         # reasonr-mobile.json: the primitives the build implements
reasonr-mobile dev --app Desk                   # the app on the Android emulator, against reasonrd dev on :8080
reasonr-mobile build --platform android         # build/app.apk, its JavaScript inside (--platform ios: build/app.app)
```

A primitive is a React Native component of the generated props; it puts its labels on its elements with `labelProps(rr.root)`. The platform's own primitives replace the standard ones of their names in the app's registry; a bounded context's own are in its folder (`catalog/Booking/RideMap.tsx` is `Booking.RideMap`). A primitive the build lacks is drawn by the automatic interface, and the engine's check warns of it when `ingress[].ui.mobile` names the build's `reasonr-mobile.json` ([the interface](../03-engine/interface.md)).

The screens come from the engine when the app starts, so a change of the model needs no new build of the app; a change of the catalog does. The build lets the app reach the machine without TLS only at `localhost` and `10.0.2.2` (the emulator's name of the machine).

The phone's services are the primitives': a position reported as the phone moves (in the background with `expo-location`'s task), a photo from the camera or the gallery for a file input (`setPickFile` of `@tycheg/reasonr-std-mobile`, given by the app). Push notifications wait for the stores' accounts; until then the live queries notify while the app is open.

## Tests on a phone

```sh
reasonrd mobile install                          # Appium and its Android driver (--platform ios or all)
reasonrd test --driver mobile --app mobile/build/app.apk --scheme demo model/src
reasonrd test --driver mobile --platform ios --app mobile/build/app.app --scheme demo model/src
```

The emulator or the simulator runs before the tests (`--device` names an Android AVD or an iOS simulator to start). A step's place is the web driver's: the same screen, row, inputs and submit; Appium finds the labels and taps them. The app's test bridge — a deep link `<scheme>://test?bridge=…` in the engine's test mode — signs each step in as its caller, reaches the core's hooks and gives the driver the app API's answers. A caller whose apps are not for phones acts through the API, and so does a step the phone's apps do not show (a work ride the Business app on the web manages): the web driver goes through those.

| Flag | What |
|---|---|
| `--platform` | `android` (an emulator) or `ios` (a simulator) |
| `--app` | the app's build: an `.apk` or an `.app` |
| `--scheme` | the app's deep link scheme (`scheme` of `app.json`) |
| `--device` | the AVD or the simulator; by default the running one |
| `--appium` | the Appium server; started when none answers |
| `--place`, `--navigate`, `--artifacts`, `--timeout` | as the web driver's; a failed step keeps the screen and its element tree |

While a test drives the app its own actions wait (the position it would report, a sheet's slide), as the web's dialogs open without animation.

## In CI

Android on every pull request: an emulator on a Linux runner with KVM (`reactivecircus/android-emulator-runner`), the app built by `reasonr-mobile build`, then `reasonrd test --driver mobile`. iOS every night and on a release: a macOS runner with Xcode's simulator. `reasonr new` writes the targets (`make mobile-build`, `make test-mobile`), and the pilot's `mobile.yml` runs both platforms.
