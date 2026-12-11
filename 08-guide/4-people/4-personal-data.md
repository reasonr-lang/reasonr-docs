# 4.4. Personal data and "forget me"

## The task

A patient's phone is personal data. It is kept encrypted, it must not leak into logs or other systems by mistake, and when the patient asks to be forgotten, it must become unreadable everywhere, backups included.

## The tool

`@personal` marks a field, and every parameter the value travels through, as personal data of a **subject**. `forget(id)` forgets a subject.

```rr
role receptionist

value PatientCard
  name string
  phone string?

actor Patient
  id uuid
  name string
  @personal phone string?

  command(receptionist) Register(fullName string, @personal phoneNumber string)
    registered(fullName: fullName, phoneNumber: phoneNumber)

  ## Erases the patient's personal data everywhere
  command(self, receptionist) Forget()
    forget(id)

  event registered(fullName string, @personal phoneNumber string?)
    name = fullName
    phone = phoneNumber

  query(receptionist) Card(patientId Patient.Id) PatientCard
    let p = [patientId]
    return PatientCard(name: p?.name ?? "", phone: p?.phone)
```

## Read it

- `@personal phone string?`: the phone is personal data of this patient. A personal field is always optional (`?`): once forgotten, it reads as `none`.
- `@personal phoneNumber string`: the command's parameter carries it too, so the engine never writes it to a log.
- The event's parameter is marked as well: events are stored, and the phone in them is encrypted.
- `forget(id)`: forget this patient.

## The limit and why

- **A personal value goes only to personal places.** Writing `phone` into an ordinary field, an ordinary event parameter or a request to another system that is not marked personal is a compile error. Queries and notifications may return it: they go to people allowed to see it.
- **Forgetting destroys a key.** Each subject's data is encrypted with the subject's own key. `forget` destroys the key, so the data becomes unreadable wherever it went: the records, the events, the queues, the backups. The non-personal part, the visits and the amounts, stays for the accounts.
- **What it does not protect from:** someone who has the keys (the servers themselves), conditions such as `if phone == "..."` that the compiler does not follow, and copies other systems already received.

Why: the law (GDPR, and its equivalents in other countries) requires both: protect personal data, and erase it on request. Erasing from every backup by hand is impossible; destroying one key is easy, and the compiler's check means nobody copies the phone somewhere the key does not reach.

## Check it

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

In a real clinic the name is personal too; it is kept ordinary here to show the difference.

## When it goes wrong

The phone copied into an ordinary field:

```rr fails E0901
role receptionist

actor Patient
  id uuid
  @personal phone string?
  lastPhone string

  command(receptionist) ChangePhone(@personal newPhone string)
    phoneChanged(newPhone: newPhone)

  event phoneChanged(@personal newPhone string?)
    phone = newPhone
    lastPhone = newPhone ?? ""
```

`reasonr pii` prints the map of personal data: which fields, whose, and where they go.

## Try it

Make the date of birth personal too, and check that a forgotten patient's date of birth reads as empty. Answer: [appendix E, 4.4](../appendix/e-answers.md#44-personal-data-and-forget-me).

Next: [part 5, the interface](../5-interface/1-apps.md).
