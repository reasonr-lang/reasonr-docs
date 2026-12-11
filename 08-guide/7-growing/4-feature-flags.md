# 7.4. Shipping before it is finished: feature flags

## The task

Reminders by text message are new. The team wants them in production now, switched off, then on for one clinic, then for everyone, and off again at once if something goes wrong, with no new release.

## The tool

A **feature flag** is a yes/no switch of the model, declared with the date it was added. Code under `if smsReminders` runs only where the flag is on.

```rr
role receptionist

## Reminders by text message, tried in one clinic first
feature smsReminders(since: date"2026-12-10")

external Sms
  request send(@sensitive phone string, text string)

actor Patient
  id uuid
  @sensitive phone string?

  command(receptionist) Register(@sensitive phoneNumber string)
    registered(phoneNumber: phoneNumber)

  command(receptionist) Remind()
    if smsReminders && phone != none
      Sms.send(phone: phone, text: "See you tomorrow")

  event registered(@sensitive phoneNumber string?)
    phone = phoneNumber
```

## Read it

- `feature smsReminders(since: date"2026-12-10")`: the flag, with the day it was added.
- `if smsReminders && ...`: the text goes only where the flag is on.
- Where it is on is not in the model: it is switched in production, by the platform engineers or the product team.

```sh
reasonrd feature on Clinic.smsReminders --tenant northside    # one clinic
reasonrd feature on Clinic.smsReminders --all                 # everyone
reasonrd feature off Clinic.smsReminders                       # off, everywhere
reasonrd feature list                                          # every flag, its age and where it is on
```

It can also be switched on for one person (`--actor`) or a role in a clinic (`--role receptionist --tenant northside`): the team tries it on itself first.

## The limit and why

- **The old tests do not change.** They keep checking the behavior with the flag off; the new behavior gets new tests with `@feature(smsReminders)`. `reasonr impact` refuses a change that adds a flag and edits an old test.
- **One flag per condition, and no flags inside a flag's branch.** Two flags tangled together are four behaviors nobody tests.
- **Events do not read flags.** An event must give the same result whenever it is applied, and a flag changes.
- **A flag is temporary.** Once it is on everywhere, `reasonr feature remove smsReminders` removes it from the code, keeping the "on" branch; `reasonr feature list` shows the old ones.

Why: unfinished work merged every day, released off, switched on gradually and switched off in a second is how large teams ship safely. The rules above keep the flags from turning into a maze.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: reminders.test.rr
test "Without SMS reminders, no text is sent"
  let p1 = new Patient.Id
  given
    [p1].Register(phoneNumber: "+447700900001").as(receptionist)
  when
    [p1].Remind().as(receptionist)

@feature(smsReminders)
test "With SMS reminders, the reminder is a text"
  let p1 = new Patient.Id
  given
    [p1].Register(phoneNumber: "+447700900001").as(receptionist)
  when
    [p1].Remind().as(receptionist)
  then
    request(Sms.send(phone: "+447700900001"))
```

## When it goes wrong

A flag nobody tests:

```text
warning W1501: no test enables flag Clinic.smsReminders: cover the code under the flag with a test that starts with feature smsReminders
```

**Ask the agent:** "check the model and fix it" (the [`check`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonr check .`.

## Try it

Online prepayment is the next experiment: declare a flag `onlinePrepayment` and refuse bookings by card with an error `cardsNotYet` while it is off. Answer: [appendix E, 7.4](../appendix/e-answers.md#74-shipping-before-it-is-finished-feature-flags).

Next: [changing a model in production](5-changing-production.md).
