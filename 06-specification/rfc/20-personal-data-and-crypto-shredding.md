## 20. Personal data and crypto-shredding

### 20.1. The idea

The personal data of each **subject** is encrypted with the subject's own key. To "forget" a subject, it is enough to destroy the key: the data becomes unreadable everywhere it went — in state, events, projections, queues, backups. The model only describes **whose data is what**. The engine handles keys, encryption and key deletion.

### 20.2. Markup

The `@personal` annotation goes on a field of an entity or projection, or a parameter of an event, command, notification or external request:

| Declaration | Subject |
|---|---|
| `@personal phone string?` | The entity itself (`id`) |
| `@personal(customer) pickupAddress string?` | The entity whose id is in the field `customer` |
| `(@personal phoneNumber string)` in a command | The entity the command is called on |
| `(@personal phoneNumber string?)` in an event | The event's entity |
| `@personal(driverId) driverName string?` in a projection | The entity from the projection field `driverId` |

Rules:

1. **Personal fields and event parameters are always optional** (`T?`). After crypto-shredding they read as `none`, and the model must handle that.
2. **Leak control (taint).** A value from a personal source can be written only to a personal place: a personal field, event parameter, projection field, external request parameter. The subjects must be of the same type. Writing `phone` to an ordinary field, an ordinary event parameter or an ordinary external request is a **compile error**. Query results and notifications go to authorized clients, so personal data may be returned there. Only **explicit** flows (assignments and arguments) are tracked. Implicit flows through conditions, for example `if phone == "…"` and writing a constant, are not tracked — a known limitation.
3. A command parameter that reaches a personal place must also be marked `personal`, otherwise the compiler warns: the engine must not log such arguments.
4. Indexes on personal fields are **equality only**, unique ones included. Sorting and ranges are forbidden because the engine searches by a blind index.
5. A value object is marked as a whole: `@personal(customer) route Route?`.
6. A projection operation that sets a personal field `personal(path)` also sets the subject field (E0906): an asynchronous projection is encrypted before the row is read.
7. The engine encrypts personal data in the arguments of external requests, notifications and command errors with their subjects' keys wherever it stores them (the outbox, the response stored by retry key). The compiler finds the subject: in a command and a reaction, a personal value comes from a field or a `self` parameter, so the subject id is `self` or the `self` field from `personal(...)`. The interpreter passes the subjects in the unit of work (`Subjects`, §30.3).

What crypto-shredding does **not** protect against:

- a compromised application server or anyone with access to the KMS: they have the keys;
- implicit flows (`if phone == …`) the language does not track (rule 2);
- metadata: ids, time, value length, equality of values of one field (equal values have equal blind indexes);
- copies held by recipients: the integration service and clients get plaintext.

### 20.3. Forgetting a subject

```rr fragment
actor Customer
  id uuid
  @personal phone string?
  activeOrder Order.Id?

  @unique(phoneTaken)
  index byPhone(phone)

  ## Delete the customer's personal data
  command(self, support) Forget()
    if activeOrder != none
      hasActiveOrder()
      return
    forget(id)
    forgotten()

  event forgotten()          # an empty event — just a fact
```

- `forget <id>` destroys the subject's key in the transaction of its unit of work. No command applies partially: if the same unit of work has an error, the key is not deleted.
- In the same transaction the engine erases the subject's personal fields in rows and its blind values: unique values (a phone number) are free for others at once. All personal fields and event parameters of the subject, wherever they are (the outbox, the event store, asynchronous projections, timers, responses stored by retry key), read as `none`.
- After `forget` the subject may get data again — under a key of a new version; the old data stays unreadable.
- An external request, a timer or a command retry still carrying data of a forgotten subject gets `none`. A request with a non-optional personal parameter is not sent; a timer command with such an argument does not run.
- The event bus gets events without personal arguments: its consumers have no keys.
- A backup of the main database holds the keys of subjects forgotten after it. So the engine keeps a `forget` journal in a separate store. After restoring from a backup, `reasonrd pii replay --since <backup time>` repeats the `forget`s from it (§33).
- The non-personal part of history (statuses, amounts, dates) stays for audit and analytics.
