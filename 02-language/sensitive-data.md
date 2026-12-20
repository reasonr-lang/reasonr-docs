# Sensitive data

**Sensitive data** is data that must not leak and must be possible to erase: personal data (a phone, a name, an address), and also tokens and secrets that are not personal (a card's payment token, a partner's API key). A rider may ask to be forgotten, and the law may require it. Erasing a person's data from every table, event, queue and backup by hand is rarely done right. ReasonR uses **crypto-shredding**: each subject's sensitive data is encrypted with the subject's own key, and forgetting the subject destroys the key, so the data becomes unreadable wherever it went. The model only says **whose** data is what; the engine handles keys and encryption. RFC [§20](../06-specification/rfc/20-sensitive-data-and-crypto-shredding.md#20-sensitive-data-and-crypto-shredding).

```rr
role support

actor Customer
  id uuid
  @sensitive phone string?
  @sensitive name string?
  activeOrder Order.Id?

  @unique(phoneTaken)
  index byPhone(phone)

  command(self) SignUp(@sensitive phoneNumber string, @sensitive fullName string)
    signedUp(phoneNumber: phoneNumber, fullName: fullName)

  ## Delete the customer's sensitive data
  command(self, support) Forget()
    if activeOrder != none
      hasActiveOrder()
      return
    forget(id)
    forgotten()

  event signedUp(@sensitive phoneNumber string?, @sensitive fullName string?)
    phone = phoneNumber
    name = fullName

  event forgotten()

  error phoneTaken
  error hasActiveOrder

aggregate Order
  id uuid
  customer Customer.Id?
  @sensitive(customer) pickup string?
```

## Marking

`@sensitive` goes on a field of an entity or a projection, or on a parameter of a command, an event, a notification or an external request:

| Declaration | Whose data |
|---|---|
| `@sensitive phone string?` | the entity itself |
| `@sensitive(customer) pickup string?` | the entity whose id is in the field `customer` |
| `(@sensitive phoneNumber string)` in a command | the entity the command is called on |
| `(@sensitive phoneNumber string?)` in an event | the event's entity |
| `@sensitive(driverId) driverName string?` in a projection | the entity whose id is in the row's field `driverId` |

A value is marked as a whole: `@sensitive(customer) route Route?`.

## The rules

1. **Sensitive fields and event parameters are optional.** After forgetting they read as `none`, and the model handles that.
2. **Data does not leak.** A sensitive value may be written only to a sensitive place of the same kind of subject: a sensitive field, event parameter, projection field or request parameter. Writing `phone` to an ordinary field or request is a compile error (E0901–E0905). Queries and notifications may return sensitive data: they go to authorized clients. An error never takes a sensitive value, not even one made from it (E0908): it goes back to the caller as it is, so it says what is wrong without the value. Only explicit flows (assignments and arguments) are tracked; `if phone == "…"` is not.
3. **A command or an event parameter** that reaches a sensitive place is marked too, or the compiler warns (W1021): the engine must not log such an argument, and an event keeps its parameters in the journal.
4. **Indexes on a sensitive field are equality only**, unique ones included: the engine searches by a blind index, a keyed hash, which has no order.
5. A projection's write that sets a sensitive field also sets its subject's field (E0906).
6. **A value a query answers names its subject** when its sensitive field goes to an external request: it holds the subject's id, `@sensitive(member) email` with `member Member.Id`, or the compiler cannot tell whose key encrypts it (E0909).

`reasonr sensitive` prints the map: every sensitive field and parameter by subject, where its values go, where a subject is forgotten.

## Forgetting

`forget(id)` in a command destroys the subject's key, in the transaction of its unit of work, so only if the call has no error. In the same transaction the engine erases the subject's blind values, so a unique value, such as the phone, is free for someone else at once. Then:

- every sensitive field and event parameter of the subject, wherever it is (state, the event store, the outbox, projections, timers, stored answers), reads as `none`;
- a request, a timer or a retry carrying the subject's data gets `none`; a request with a required sensitive parameter is not sent, and a timer whose command needs one does not run;
- the bus gets events without sensitive arguments, because its consumers have no keys;
- the subject may get data again, under a key of a new version; the old data stays unreadable;
- the non-sensitive history (statuses, amounts, dates) stays for audit and analytics.

A test checks it the way a user would: after `Forget`, the fields read `none`, another customer may take the phone, and the same person may sign up again.

## Free text

`@freetext` marks a string a person types — a note, a message, a description — which may hold a phone, a name or a card number nobody marked. Before an external model sees it — the apps' assistant's, an agent's over MCP — the engine's [egress guard](../03-engine/sensitive-data.md#external-models) scans it for personal data and puts placeholders in its place.

```rr
role dispatcher

aggregate Note
  id uuid
  @freetext text string
  @freetext(sensitive) complaint string?
  @freetext(patterns: ["BK-[0-9]{{6}}"]) booking string?

  @create
  @mcp("Write a note")
  command(dispatcher) Write(@freetext noteText string)
    written(noteText: noteText)

  event written(noteText string)
    text = noteText
```

- It stands on a `string` field or parameter, maybe optional, or a list of strings (E1244).
- `@freetext(sensitive)` is `@sensitive` too: encrypted, forgotten with its subject, and scanned on the way out.
- `@freetext(patterns: […])` names the model's own formats — a booking reference, a member number — as regular expressions the guard masks too; a brace of a pattern is written twice, as in any string.
- The compiler follows free text into the values a query answers with (a note copied into a row), so the guard scans them there too; it warns when free text goes to an external system's request into a parameter that is not `@sensitive` (W1022).
- `reasonr check --suggest-sensitive --presidio http://localhost:5002` gives the strings the tests and demos pass to Presidio's analyzer and lists the parameters not marked whose values look personal.

## What it does not protect against

- a compromised server or anyone with access to the key store: they have the keys;
- flows the language does not track (`if phone == …`);
- metadata: identifiers, times, lengths, and equality within one field (equal values have equal blind indexes);
- copies the recipients keep: the integration service and the clients get plain text.

## How the engine runs it

The engine encrypts each sensitive value with its subject's data key, kept wrapped by a key management service (`crypto.kms` in `engine.yaml`: Vault in production, memory in tests), and caches the keys it uses. Sensitive data in requests and notifications is encrypted wherever the engine stores it. A backup of the database holds keys of subjects forgotten after it, so the engine keeps a **forget journal** in a separate store: after a restore, `reasonrd sensitive replay --since <backup time>` repeats the forgets. `reasonrd sensitive rotate` rotates the master key. A change of marking on a field with data is migrated by `reasonrd migrate`, which encrypts or decrypts the values. See [sensitive data in the engine](../03-engine/README.md).

## Why

- [Crypto-shredding](../07-why/sensitive-data.md#crypto-shredding): forgetting that reaches backups and queues.
- [Taint checking in the compiler](../07-why/sensitive-data.md#taint-checking-in-the-compiler): an agent cannot leak a phone number into a log.

## In the guide

For product engineers, by task: [4.4. Sensitive data and "forget me"](../08-guide/4-people/4-sensitive-data.md).
