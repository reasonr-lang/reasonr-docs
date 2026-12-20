# Training: lessons, exams, instructions, the assistant

A product's acceptance tests already say how it is used: each is a path through the system by a role. The tools turn them into what a new person needs: a lesson, an exam, an instruction with a video, and an assistant who knows the system and acts in it.

## Lessons and courses

A lesson is a test marked `@lesson`, with a `##` text above each step a person takes; a course lists a role's or an actor's lessons in a `*.course.rr` file. A step's text in the app's other languages follows it on lines that start with the language: `## [de] …`.

```rr skip
@lesson("Your first shift")
test "An approved driver goes on duty"
  when
    ## Open Shift and press Go on duty.
    ## [de] Öffnen Sie „Schicht“ und drücken Sie „Dienst beginnen“.
    [mariaUnit].GoAvailable().as(maria)
```

```rr skip
course "Driver" (Drivers.Driver)
  "Your first shift"
```

A trainee takes the lessons in the real apps, the manual driver showing each step's text beside them:

```sh
reasonrd test --driver manual --lessons --ui ../ui/web/dist model/src
reasonrd test --driver manual --lessons --phone fareline-driver model/src   # on the phone: the app's lesson mode
```

`--phone` names the deep link scheme of the app for phones: the checklist gives the link `<scheme>://test/lesson?board=…&engine=…`, which opens the app with the lesson's panel over it — the current step's text, the app signed in as the step's caller on its screen (the emulator reaches the machine by `adb reverse` of the checklist's and the engine's ports). `--training URL --trainee id --trainee-name name` records each lesson as an attempt in the product's Training module.

## The exam

An exam has two parts:

- **practical**: `--exam` takes the course's lessons without their texts, each in `--exam-time` (15 minutes by default); a lesson done after its time does not pass, and each is recorded as an exam attempt;
- **questions**: the questions the model makes, published with the course to the Training module (`--exam-mark`, the share of right answers that passes, 80% by default), answered in the module's `ExamScreen`.

```sh
reasonr training questions --context Dispatch model/src            # the questions with their right answers
reasonr training questions --format json model/src
```

The questions come from the model's rules: may an action run in a state (a state machine's `@when`), which state follows another (its moves), who may run a public command (its access). Each has its right answer and the place in the model it comes from; the same model gives the same questions.

## The Training module

`reasonr-training` keeps the courses, the trainees, the attempts, the exams and the trainees' sittings of their questions; its screens show a trainee's progress and a manager's team ([the module](../05-modules/training.md)).

## Instructions from the lessons

```sh
reasonrd test --driver web --ui ../ui/web/dist --record docs/instructions model/src
reasonrd test --driver web --ui ../ui/web/dist --record docs/instructions --record-lang de \
  --record-voice voices/de_DE-thorsten-medium.onnx model/src
```

`--record` runs the lessons only and writes, for each, a page in Markdown with its steps' texts and a screenshot of each step done, a video of the steps with subtitles (WebVTT) and, with `--record-voice`, a voice-over of the same texts by [Piper](https://github.com/OHF-Voice/piper1-gpl) (a local speech synthesis; `PIPER` names its command). `--record-lang` records in one language of the app's texts: the browser's language and the steps' `## [de]` texts. ffmpeg joins the steps' videos. A CI job that runs it again for each language keeps the instructions true to the system.

## The assistant

`ingress[].assistant` puts a chat in every app, on the web and on the phone, with an assistant that answers from the instructions and acts in the system:

```yaml
ingress:
  - type: http
    assistant:
      model: claude-sonnet-5-5           # none: it answers from the instructions only
      keyEnv: ANTHROPIC_API_KEY
      instructions: /instructions       # the pages --record wrote
      instructionsURL: https://example.com/docs/instructions
      monthlyTokens: 2000000
```

| `assistant` | |
|---|---|
| `model` | the language model, Claude through the Anthropic API; none: the assistant finds the instructions and acts on nothing |
| `url` | the API's address, `https://api.anthropic.com` by default |
| `keyEnv` | the environment variable of the API's key, `ANTHROPIC_API_KEY` by default; without the key the assistant answers without the model |
| `instructions`, `instructionsURL`, `lang` | the instructions' directory, the address its links take, their language (`en` by default) |
| `monthlyTokens` | the model's tokens a month; 0 — no limit |

What it sends the model passes the [egress guard](../03-engine/sensitive-data.md#external-models): the sensitive values and the personal data of free text are placeholders there, and the answer gives them back. It acts through the model's MCP tools under the user's own session, so it can do nothing the user cannot: a query runs at once, a command is proposed and runs once the user confirms it. Each command it runs is in the engine's log as made through the assistant (`assistant: command`, `via=assistant`). The runtime shows the chat when `GET /app/_login` says `assistant: true`; the chat calls `POST /assistant` with the conversation, then `{"confirm": id}` or `{"cancel": id}`.
