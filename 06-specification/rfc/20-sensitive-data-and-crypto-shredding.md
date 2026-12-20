## 20. Sensitive data and crypto-shredding

### 20.1. The idea

Sensitive data is personal data, and also tokens and secrets that are not personal: a card's payment token, a partner's API key. Each **subject**'s sensitive data is encrypted with the subject's own key. To "forget" a subject, it is enough to destroy the key: the data becomes unreadable everywhere it went — in state, events, projections, queues, backups. The model only describes **whose data is what**. The engine handles keys, encryption and key deletion.

### 20.2. Markup

The `@sensitive` annotation (before v0.7.4, `@personal`: E0907 renames it) goes on a field of an entity or projection, or a parameter of an event, command, notification or external request:

| Declaration | Subject |
|---|---|
| `@sensitive phone string?` | The entity itself (`id`) |
| `@sensitive(customer) pickupAddress string?` | The entity whose id is in the field `customer` |
| `(@sensitive phoneNumber string)` in a command | The entity the command is called on |
| `(@sensitive phoneNumber string?)` in an event | The event's entity |
| `@sensitive(driverId) driverName string?` in a projection | The entity from the projection field `driverId` |

Rules:

1. **Sensitive fields and event parameters are always optional** (`T?`). After crypto-shredding they read as `none`, and the model must handle that.
2. **Leak control (taint).** A value from a sensitive source can be written only to a sensitive place: a sensitive field, event parameter, projection field, external request parameter. The subjects must be of the same type. Writing `phone` to an ordinary field, an ordinary event parameter or an ordinary external request is a **compile error**. Query results and notifications go to authorized clients, so sensitive data may be returned there. An error goes back to the caller as it is — in the answer, on the screen, in the caller's log — so its arguments never take sensitive data, not even a value made from it (E0908): the error says what is wrong without the value. Only **explicit** flows (assignments and arguments) are tracked. Implicit flows through conditions, for example `if phone == "…"` and writing a constant, are not tracked — a known limitation.
3. A command parameter that reaches a sensitive place must also be marked `@sensitive`, otherwise the compiler warns: the engine must not log such arguments.
4. Indexes on sensitive fields are **equality only**, unique ones included. Sorting and ranges are forbidden because the engine searches by a blind index.
5. A value object is marked as a whole: `@sensitive(customer) route Route?`.
6. A projection operation that sets a sensitive field `@sensitive(path)` also sets the subject field (E0906): an asynchronous projection is encrypted before the row is read.
7. The engine encrypts sensitive data in the arguments of external requests and notifications with their subjects' keys wherever it stores them (the outbox). The compiler finds the subject: in a command and a reaction, a sensitive value comes from a field or a `self` parameter, so the subject id is `self` or the `self` field from `@sensitive(...)`. `after.phone` is a field of `self` too. A value a query answers in `prepare` has no path from `self`: it names its subject by an id it holds, `@sensitive(member) email` with `member Member.Id`, and the call reads the id from the value; a sensitive value whose subject the call cannot reach is a compile error (E0909). The interpreter passes the subjects in the unit of work (`Subjects`, §30.3) and rejects a request or a timer whose sensitive argument holds a value without a subject, so every store fails alike.

What crypto-shredding does **not** protect against:

- a compromised application server or anyone with access to the KMS: they have the keys;
- implicit flows (`if phone == …`) the language does not track (rule 2);
- metadata: ids, time, value length, equality of values of one field (equal values have equal blind indexes);
- copies held by recipients: the integration service and clients get plaintext.

### 20.3. Forgetting a subject

```rr fragment
actor Customer
  id uuid
  @sensitive phone string?
  activeOrder Order.Id?

  @unique(phoneTaken)
  index byPhone(phone)

  ## Delete the customer's sensitive data
  command(self, support) Forget()
    if activeOrder != none
      hasActiveOrder()
      return
    forget(id)
    forgotten()

  event forgotten()          # an empty event — just a fact
```

- `forget <id>` destroys the subject's key in the transaction of its unit of work. No command applies partially: if the same unit of work has an error, the key is not deleted.
- In the same transaction the engine erases the subject's sensitive fields in rows and its blind values: unique values (a phone number) are free for others at once. All sensitive fields and event parameters of the subject, wherever they are (the outbox, the event store, asynchronous projections, timers, responses stored by retry key), read as `none`.
- After `forget` the subject may get data again — under a key of a new version; the old data stays unreadable.
- An external request, a timer or a command retry still carrying data of a forgotten subject gets `none`. A request with a non-optional sensitive parameter is not sent; a timer command with such an argument does not run.
- The event bus gets events with their sensitive arguments `null`: its consumers have no keys. Beside them the message carries their ciphertexts and an envelope of the subject keys that sealed them, wrapped by the tenant's transport key, which the KMS master key wraps: a process of the same deployment (a bounded context in another process) opens them with the KMS, a consumer without it reads nothing more. A forgotten subject's key goes into no later envelope; messages the bus still retains stay readable to a holder of the KMS until their retention ends.
- A backup of the main database holds the keys of subjects forgotten after it. So the engine keeps a `forget` journal in a separate store. After restoring from a backup, `reasonrd sensitive replay --since <backup time>` repeats the `forget`s from it (§33).
- The non-sensitive part of history (statuses, amounts, dates) stays for audit and analytics.

### 20.4. External models

What the engine sends an external language model — the apps' assistant's prompts, an agent's tool results over MCP — passes an egress guard in the engine, by the policy `egress` of the configuration (`mask` by default, `block`, `allow`):

- a sensitive value — a marked field, or a field the compiler knows a query's answer fills from sensitive data — becomes a stable placeholder of the conversation, `⟨Rider.phone#1⟩`;
- free text — a field or a parameter marked `@freetext` (a string a person types), the answers' fields filled from it, what the person typed in the chat — is scanned by a recognizer inside the deployment's perimeter (Presidio's analyzer) and by the model's own patterns (`@freetext(patterns: […])`), its findings replaced the same way; text no recognizer scanned is never sent as it is;
- the model's answer and the arguments of the calls it asks for get the values back before they reach the person or a command;
- `block` refuses a call that would send a sensitive value or a finding of the policy's kinds;
- each conversation's masking is recorded by kind and count, never a value.

`@freetext(sensitive)` is `@sensitive` too. Free text that goes to an external system's request into a parameter that is not sensitive is a warning: the guard protects what reaches a model, an integration's request carries what it is given.
