# Personal data

A rider may ask to be forgotten, and the law may require it. Erasing a person's data from every table, event, queue and backup by hand is rarely done right. ReasonR uses **crypto-shredding**: each subject's personal data is encrypted with the subject's own key, and forgetting the subject destroys the key, so the data becomes unreadable wherever it went. The model only says **whose** data is what; the engine handles keys and encryption. RFC [§20](../06-specification/rfc/20-personal-data-and-crypto-shredding.md#20-personal-data-and-crypto-shredding).

```rr
role support

actor Customer
  id uuid
  @personal phone string?
  @personal name string?
  activeOrder Order.Id?

  @unique(phoneTaken)
  index byPhone(phone)

  command(self) SignUp(@personal phoneNumber string, @personal fullName string)
    signedUp(phoneNumber: phoneNumber, fullName: fullName)

  ## Delete the customer's personal data
  command(self, support) Forget()
    if activeOrder != none
      hasActiveOrder()
      return
    forget(id)
    forgotten()

  event signedUp(@personal phoneNumber string?, @personal fullName string?)
    phone = phoneNumber
    name = fullName

  event forgotten()

  error phoneTaken
  error hasActiveOrder

aggregate Order
  id uuid
  customer Customer.Id?
  @personal(customer) pickup string?
```

## Marking

`@personal` goes on a field of an entity or a projection, or on a parameter of a command, an event, a notification or an external request:

| Declaration | Whose data |
|---|---|
| `@personal phone string?` | the entity itself |
| `@personal(customer) pickup string?` | the entity whose id is in the field `customer` |
| `(@personal phoneNumber string)` in a command | the entity the command is called on |
| `(@personal phoneNumber string?)` in an event | the event's entity |
| `@personal(driverId) driverName string?` in a projection | the entity whose id is in the row's field `driverId` |

A value is marked as a whole: `@personal(customer) route Route?`.

## The rules

1. **Personal fields and event parameters are optional.** After forgetting they read as `none`, and the model handles that.
2. **Data does not leak.** A personal value may be written only to a personal place of the same kind of subject: a personal field, event parameter, projection field or request parameter. Writing `phone` to an ordinary field or request is a compile error (E0901–E0905). Queries and notifications may return personal data: they go to authorized clients. Only explicit flows (assignments and arguments) are tracked; `if phone == "…"` is not.
3. **A command parameter** that reaches a personal place is marked too, or the compiler warns: the engine must not log such an argument.
4. **Indexes on a personal field are equality only**, unique ones included: the engine searches by a blind index, a keyed hash, which has no order.
5. A projection's write that sets a personal field also sets its subject's field (E0906).

`reasonr pii` prints the map: every personal field and parameter by subject, where its values go, where a subject is forgotten.

## Forgetting

`forget(id)` in a command destroys the subject's key, in the transaction of its unit of work, so only if the call has no error. In the same transaction the engine erases the subject's blind values, so a unique value, such as the phone, is free for someone else at once. Then:

- every personal field and event parameter of the subject, wherever it is (state, the event store, the outbox, projections, timers, stored answers), reads as `none`;
- a request, a timer or a retry carrying the subject's data gets `none`; a request with a required personal parameter is not sent, and a timer whose command needs one does not run;
- the bus gets events without personal arguments, because its consumers have no keys;
- the subject may get data again, under a key of a new version; the old data stays unreadable;
- the non-personal history (statuses, amounts, dates) stays for audit and analytics.

A test checks it the way a user would: after `Forget`, the fields read `none`, another customer may take the phone, and the same person may sign up again.

## What it does not protect against

- a compromised server or anyone with access to the key store: they have the keys;
- flows the language does not track (`if phone == …`);
- metadata: identifiers, times, lengths, and equality within one field (equal values have equal blind indexes);
- copies the recipients keep: the integration service and the clients get plain text.

## How the engine runs it

The engine encrypts each personal value with its subject's data key, kept wrapped by a key management service (`crypto.kms` in `engine.yaml`: Vault in production, memory in tests), and caches the keys it uses. Personal data in requests, notifications and errors is encrypted wherever the engine stores it. A backup of the database holds keys of subjects forgotten after it, so the engine keeps a **forget journal** in a separate store: after a restore, `reasonrd pii replay --since <backup time>` repeats the forgets. `reasonrd pii rotate` rotates the master key. A change of marking on a field with data is migrated by `reasonrd migrate`, which encrypts or decrypts the values. See [personal data in the engine](../03-engine/README.md).

## Why

- [Crypto-shredding](../07-why/personal-data.md#crypto-shredding): forgetting that reaches backups and queues.
- [Taint checking in the compiler](../07-why/personal-data.md#taint-checking-in-the-compiler): an agent cannot leak a phone number into a log.

## In the guide

For product engineers, by task: [4.4. Personal data and "forget me"](../08-guide/4-people/4-personal-data.md).
