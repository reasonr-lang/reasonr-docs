# 5.3. Words on the screen

## The task

The reception works in English, and some patients want the app in German. The status `noShow` should read "Did not come", not "No show".

## The tool

Texts come from three places, in this order:

1. a **`texts` block** of the user's language;
2. the **base language**: `@title` and `label:` in the model, or a `texts` block of the app's language;
3. the **name in words**: `patientName` reads "Patient name".

```rr
role receptionist

enum VisitStatus
  booked
  noShow

value VisitRow
  appointmentId Appointment.Id
  status VisitStatus

aggregate Appointment
  id uuid
  status VisitStatus

  index byStatus(status)

  @title("Cancel the visit")
  command(receptionist) Cancel()
    cancelled()

  event cancelled()

  query(receptionist) All(pageReq PageRequest) page<VisitRow>
    return [Appointment]
      .sort(status)
      .page(pageReq)
      .select(VisitRow(appointmentId: id, status: status))

@title("Visits")
screen Visits
  Table(Appointment.All)

@title("Reception") @language(en)
app(receptionist) Reception
  Menu
    Visits

texts en
  VisitStatus.noShow "Did not come"

texts de
  Reception "Empfang"
  Visits "Termine"
  Appointment.Cancel "Termin absagen"
  VisitStatus.booked "Gebucht"
  VisitStatus.noShow "Nicht erschienen"
  VisitRow.appointmentId "Termin"
  VisitRow.status "Status"
```

## Read it

- `@language(en)`: the app's base language is English.
- `@title("Cancel the visit")`: the command's text in the base language.
- `texts en` / `VisitStatus.noShow "Did not come"`: a better English text than the name in words.
- `texts de`: the German texts. A key is the name in the model (`Appointment.Cancel`, `VisitStatus.booked`) or a screen (`Visits`).
- A German-speaking user sees German where a text exists, and the base language elsewhere.

## The limit and why

**A missing text is never an empty space**: it falls back to the base language, then to the name in words. And the compiler warns about every base text that has no translation.

Why: an app works from the first day, before anyone writes a text, and a forgotten translation is a warning in the build, not a blank button in production. The texts live in the model, so a renamed command that loses its text is a compile error.

## Check it

**Ask the agent:** "check the model, then start it so I can look" (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`dev_start`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonrd dev .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

The check warns about each missing German text (W1303). In the running model, the browser's language chooses the texts.

**A new language for an app:** `reasonr texts export --lang es --app Clinic -o es.json` lists what Spanish misses (the app's screens and the runtime's own words); give the file to a translator or ask the agent to translate it, then `reasonr texts import es.json` writes the texts files, and `reasonr check --texts es --texts-app Clinic` fails while anything is missing or a base text changed since. A count reads right in each language with a plural: `"{visits, plural, one {# visit} other {# visits}} today"` ([texts](../../02-language/texts.md#plurals-and-choices)).

## When it goes wrong

A text for something the model does not have:

```rr fails E0713
enum VisitStatus
  booked

texts en
  VisitStatus.noshow "Did not come"
```

Keys are checked: a typo is an error, not a text that never shows.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0713`.

## Try it

Translate the error `slotTaken` of [lesson 2.5](../2-many-things/5-where-a-rule-lives.md) into German, "Diese Zeit ist belegt". Answer: [appendix E, 5.3](../appendix/e-answers.md#53-words-on-the-screen).

Next: [when the block you need does not exist](4-ordering-a-primitive.md).
