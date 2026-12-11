## 13. Notifications

1. Are sent to the client after commit.
2. Are not stored.
3. By default the recipient is the initiator of the root command.
4. An addressed notification: `to: <actor id>`. If the expression is `none`, the notification is not sent.
5. A notification to a role: `to: role(dispatcher)` reaches every connected user of the role in the tenant (plan 0027). A test checks it with `notification(newBooking(rideId: r1), to: role(dispatcher))`.
6. Purpose: tell the client the result of a command.

```rr skip
notification orderPlaced(orderId Order.Id, price Money)
notification driverOnTheWay(orderId Order.Id)

orderPlaced(orderId: id, price: orderPrice)        # to the initiator
driverOnTheWay(orderId: id, to: customer)            # to the order's customer (customer is Customer.Id?)
newBooking(orderId: id, to: role(dispatcher))        # to every connected dispatcher
```

A notification without `to` in a command that only a timer can call gives a **compiler warning**: such a command has no human initiator.

**Delivery** is the engine's job (§31.3). Notifications to the initiator come back with the command response. Notifications to other actors go over a subscription channel: in the default engine, WebSocket or long polling. If the recipient is not connected, the notification is not delivered. Long polling keeps a short buffer of the actor's latest notifications in server memory (up to 100, up to 60 s) so they are not lost between two polls. It is a delivery buffer, not storage: after a server restart it is empty.

The engine may also publish notifications to the bus (§31, setting `bus.notifications`): right after commit, to their own channels, without delivery guarantees — like the subscription, this is not storage.
