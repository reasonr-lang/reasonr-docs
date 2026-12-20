# The bus and events

A model's events are its history, and other services often want them: analytics, a data warehouse, another team's system. The engine can keep every event in an **event store** and publish them to a **bus**, in order, at least once. Nothing in the model changes for it.

```yaml
events: main                        # the event store: a store of stores
bus:
  type: kafka                       # or log (to the server's log), memory (in process)
  brokers: [kafka:9092]
  topic: "reasonr.{kind}.{type}"    # {tenant}, {kind}: event or notification, {type}: Order
  notifications: true               # notifications too, without guarantees
  create_topics: { partitions: 12, replication: 3 }
```

## The event store

`events:` names a store that keeps every event of every unit of work, written from the outbox after commit. It is what [history queries](../02-language/history-time-files.md#history) read, what the bus publishes and what analytics may query. Personal arguments in it are encrypted with their subjects' keys, so [forgetting](sensitive-data.md) reaches it. Without `events:`, events are not kept beyond the entities' state (history then reads the memory store's).

## The bus

The bus publishes every event from the event store (`events:` is required, C0013), in position order, at least once, ordered within an entity. While the broker is down the bus's cursor waits, and nothing is lost. With `notifications: true`, notifications are published right after commit to their own topics, without delivery guarantees. Personal arguments are `null` on the bus: its consumers have no keys. The extension `reasonrsealed` carries their ciphertexts with an envelope of their keys for the framework's own processes ([stores](stores.md#a-bounded-contexts-own-main-store)); other consumers ignore it.

A message is a CloudEvent 1.0 in binary mode: the value is the arguments in canonical JSON (or the bus's `codec`), the key is the entity's (or the recipient's) id, and the attributes are headers:

| Attribute | Value |
|---|---|
| `ce_id` | `{tenant}/{position}/{number}`, `…/n{number}` for a notification: the same on a repeat, so a consumer drops repeats by it |
| `ce_type` | `Order.paymentReceived` |
| `ce_source` | `reasonr/{tenant}/{Type}` |
| `ce_subject` | the entity's or the recipient's id |
| `ce_time` | the unit of work's time |
| `ce_tenant`, `ce_position`, `ce_kind` | the tenant, the position, `event` or `notification` |

## Topics

The topics follow from the model: the events of each type that has events, the notifications, and the request topics of systems on the `kafka` transport. `reasonrd topics --config engine.yaml --model src --format json` lists them without connecting, so they can be created by Terraform or GitOps. At start the engine checks that each exists and refuses to start without them (it only warns when the broker is down). It creates them itself only with `create_topics`, at `reasonrd migrate`; test mode creates them at start.

The Kafka adapter's settings: `brokers`, `client_id`, `timeout`, `tls` (`ca_file`, `cert_file`, `key_file`), `sasl` (`mechanism`, `user`, `password_env`), `create_topics` (`partitions`, `replication`, `config`).

## Codecs

A codec is a serialization of the model's values; the built-in one is canonical JSON. A codec plugin (such as MessagePack) is chosen where values leave the engine: the API (`ingress[].codecs`, by `Content-Type` and `Accept`), the bus (`bus.codec`), a transport (`integrations.<system>.codec`). The stores keep canonical JSON, and the app API, MCP and WebSocket are JSON.

## Why

- [The bus from the event store](../07-why/integrations.md#the-bus-from-the-event-store): ordered, at least once, nothing lost while the broker is down.
