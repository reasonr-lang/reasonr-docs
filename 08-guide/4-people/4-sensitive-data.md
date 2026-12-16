# 4.4. Sensitive data and "forget me"

## The task

A patient's phone is personal data, and personal data is **sensitive**: so is a card's payment token or a partner's API key, which belong to no person. Sensitive data is kept encrypted, it must not leak into logs or other systems by mistake, and when the patient asks to be forgotten, it must become unreadable everywhere, backups included.

## The tool

`@sensitive` marks a field, and every parameter the value travels through, as sensitive data of a **subject**: the record whose key encrypts it, usually the person it is about. `forget(id)` forgets a subject.

```rr
role receptionist

value PatientCard
  name string
  phone string?

actor Patient
  id uuid
  name string
  @sensitive phone string?

  command(receptionist) Register(fullName string, @sensitive phoneNumber string)
    registered(fullName: fullName, phoneNumber: phoneNumber)

  ## Erases the patient's sensitive data everywhere
  command(self, receptionist) Forget()
    forget(id)

  event registered(fullName string, @sensitive phoneNumber string?)
    name = fullName
    phone = phoneNumber

  query(receptionist) Card(patientId Patient.Id) PatientCard
    let p = [patientId]
    return PatientCard(name: p?.name ?? "", phone: p?.phone)
```

## Read it

- `@sensitive phone string?`: the phone is sensitive data of this patient. A sensitive field is always optional (`?`): once forgotten, it reads as `none`.
- `@sensitive phoneNumber string`: the command's parameter carries it too, so the engine never writes it to a log.
- The event's parameter is marked as well: events are stored, and the phone in them is encrypted.
- `forget(id)`: forget this patient.

## The limit and why

- **A sensitive value goes only to sensitive places.** Writing `phone` into an ordinary field, an ordinary event parameter or a request to another system that is not marked `@sensitive` is a compile error. Queries and notifications may return it: they go to people allowed to see it. An error may not: it goes back as it is, so "the phone starts with +" names the mistake without the phone (E0908).
- **Forgetting destroys a key.** Each subject's data is encrypted with the subject's own key. `forget` destroys the key, so the data becomes unreadable wherever it went: the records, the events, the queues, the backups. The non-sensitive part, the visits and the amounts, stays for the accounts.
- **What it does not protect from:** someone who has the keys (the servers themselves), conditions such as `if phone == "..."` that the compiler does not follow, and copies other systems already received.

Why: the law (GDPR, and its equivalents in other countries) requires both: protect personal data, and erase it on request. Erasing from every backup by hand is impossible; destroying one key is easy, and the compiler's check means nobody copies the phone somewhere the key does not reach.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: forget.test.rr
test "A forgotten patient has no phone, and keeps the name"
  let p1 = new Patient.Id
  given
    [p1].Register(fullName: "Anna Smith", phoneNumber: "+447700900001").as(receptionist)
  when
    [p1].Forget().as(p1)
  then
    Patient.Card(patientId: p1).as(receptionist).matches(name: "Anna Smith", phone: none)
```

In a real clinic the name is sensitive too; it is kept ordinary here to show the difference.

## When it goes wrong

The phone copied into an ordinary field:

```rr fails E0901
role receptionist

actor Patient
  id uuid
  @sensitive phone string?
  lastPhone string

  command(receptionist) ChangePhone(@sensitive newPhone string)
    phoneChanged(newPhone: newPhone)

  event phoneChanged(@sensitive newPhone string?)
    phone = newPhone
    lastPhone = newPhone ?? ""
```

`reasonr sensitive` prints the map of sensitive data: which fields, whose, and where they go.

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E0901`.

## Try it

Make the date of birth sensitive too, and check that a forgotten patient's date of birth reads as empty. Answer: [appendix E, 4.4](../appendix/e-answers.md#44-sensitive-data-and-forget-me).

Next: [part 5, the interface](../5-interface/1-apps.md).
