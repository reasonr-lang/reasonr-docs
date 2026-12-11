# Errors and notifications

A call tells its caller two kinds of things. An **error** says a business rule was broken and the call changed nothing. A **notification** says what happened, to the caller or to someone else, after the call committed. Neither is stored: they are messages, and the state is in events. RFC [§13](../06-specification/rfc/13-notifications.md#13-notifications), [§14](../06-specification/rfc/14-errors.md#14-errors).

```rr
role admin
role dispatcher

aggregate Driver
  id uuid
  callSign string

  @title("Approve the driver as {withCallSign}")
  command(admin) Approve(withCallSign string)
    if !withCallSign.matches("[0-9]{{1,5}}")
      badCallSign(callSign: withCallSign)
      return
    approved(withCallSign: withCallSign)
    driverApproved(driverId: id)
    driverApproved(driverId: id, to: role(dispatcher))

  @title("Approved as {withCallSign}")
  event approved(withCallSign string)
    callSign = withCallSign

  @title("{callSign} is not a call sign: one to five digits")
  error badCallSign(callSign string)

  @title("A new driver is approved")
  notification driverApproved(driverId Driver.Id)
```

## Errors

- **Declared on the entity**, with parameters or without: `error badCallSign(callSign string)`, `error notFound`. Commands and queries of that entity raise them.
- **Collected, not thrown.** A command goes on after an error, so a call reports all its broken rules at once ([commands](commands.md#errors-do-not-stop-a-command)).
- **Final.** A call that ends with an error applies none of its effects. A query that raises one returns nothing but the errors.

The engine has errors of its own:

| Error | When |
|---|---|
| `forbidden` | the caller failed the access check |
| `invalidArgument(path, rule)` | an argument failed its type or a value's `check` |
| `alreadyExists` | a [create command](aggregates.md#identifiers)'s new identifier is taken |
| `wrongState(machine, current)`, `wrongTransition(machine, from, next)` | a [state machine](state-machines.md) refused |
| `unavailable(system)` | an [external query](external-systems.md#external-queries) did not answer |
| `internalError` | a fault: a bug, an overflow |

An engine may add infrastructure errors of its own.

## Notifications

1. **Sent after commit**, never by a call that failed. Not stored.
2. **To the initiator** of the call by default: the client gets them in the command's answer.
3. **To an actor**, `to: customer`: an actor's identifier. If it is `none`, nothing is sent.
4. **To a role**, `to: role(dispatcher)`: every connected user with the role in the tenant.

A notification without `to` in a command only a timer calls is a warning: no person started that call.

### How they are delivered

Notifications to the initiator come back in the command's HTTP answer. The others go over the client's subscription: a WebSocket, or long polling, which keeps the actor's last hundred notifications for a minute so none is lost between two polls. A recipient who is not connected does not get it: a notification is a nudge to read again, not a store. The engine may also publish notifications to the bus (`bus.notifications`), without delivery guarantees.

## Texts for people

**`@title("…")`** is what people read, with the parameters in braces; a placeholder that is not a parameter is E0714.

- An error's or a notification's title is its message in the interface.
- An event's title is its line in the entity's history.
- A command's title reads its call in a test report: `admin: Approve the driver as 120`. Its button keeps the layout's label.
- Without a title, a name reads in words: `badCallSign` is "Bad call sign".

The titles are the apps' base language; `texts` blocks translate them ([texts](texts.md)).

## Why

- [Errors are collected, never caught](../07-why/model.md#errors-are-collected-never-caught).
- [Notifications are not storage](../07-why/model.md#notifications-are-not-storage): a client reads the truth with a query.

## In the guide

For product engineers, by task: [1.5. Refusing a request: errors](../08-guide/1-one-thing/5-errors.md), [6.1. Telling people: notifications](../08-guide/6-outside/1-notifications.md).
