## 14. Errors

1. Are sent to the client.
2. Are not stored.
3. May have arguments.
4. Purpose: tell the client that a business rule was broken while running a command or query.

```rr fragment
error offerNoLongerValid
error cannotCancel(currentStatus OrderStatus)
```

**Texts for people.** `@title("…")` above an error, a notification, an event or a command is what people read, its parameters in braces; a placeholder that is not a parameter is E0714:

```rr fragment
aggregate Driver
  id uuid
  callSign string

  @title("Approve the driver as {withCallSign}")
  command(admin) Approve(withCallSign string)
    if !withCallSign.matches("[0-9]{{1,5}}")
      badCallSign(callSign: withCallSign)
      return
    approved(withCallSign: withCallSign)

  @title("Approved as {withCallSign}")
  event approved(withCallSign string)
    callSign = withCallSign

  @title("{callSign} is not a call sign: one to five digits")
  error badCallSign(callSign string)
```

- An error's or a notification's title is its text in the interface, in the apps' base language; `texts` blocks translate it (§22.11).
- An event's title is the `text` of its row in the aggregate's history (§11).
- A command's title reads its call in a test report: `admin: Approve the driver as 120` above the step as written (§27). The command's label in the interface stays its layout string or text.
- Without a title, the name reads in words: `noRates` — "No rates".

**Built-in errors:**

| Error | When |
|---|---|
| `forbidden` | The caller failed the access check |
| `invalidArgument(path string, rule string)` | An API argument failed typing or a `check` |
| `alreadyExists` | A create command (`create`, §10.3): an aggregate with this identifier already exists |
| `internalError` | An execution fault (a bug) |

The engine may add its own infrastructure-level errors.
