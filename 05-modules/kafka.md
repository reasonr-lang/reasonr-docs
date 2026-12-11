# Kafka

`reasonr-kafka` is the Kafka bus and the `kafka` transport of external requests, on franz-go: an idempotent producer with `acks=all`, partitioned by key the way the Java client does (murmur2). The standard `reasonrd` links it.

```yaml
events: main                        # the bus publishes the event store
bus:
  type: kafka
  brokers: [kafka:9092]
  topic: "reasonr.{kind}.{type}"    # {tenant}, {kind}: event or notification, {type}
  notifications: true
  create_topics: { partitions: 12, replication: 3, config: { retention.ms: "604800000" } }

integrations:
  Payments: { type: kafka, brokers: [kafka:9092], topic: "reasonr.request.{system}" }   # {tenant}, {system}
```

| Key | |
|---|---|
| `brokers` | the brokers (required) |
| `topic` | the topic's name template |
| `notifications` | the bus also publishes notifications, right after commit, without guarantees |
| `client_id`, `timeout` | the client's id (`reasonr`) and a record's delivery deadline (`30s`) |
| `tls` | `{ ca_file, cert_file, key_file }`; `tls: {}` uses the system's authorities |
| `sasl` | `{ mechanism: plain, scram-sha-256 or scram-sha-512, user, password_env }` |
| `create_topics` | `{ partitions, replication, config }`: `reasonrd migrate` creates the missing topics with these |

## Messages

**An event or a notification** is a CloudEvent 1.0 in binary mode: the value is the arguments in canonical JSON (or the bus's codec), the key the entity's or recipient's id, the attributes `ce_*` headers ([the bus](../03-engine/bus.md)). **A request** on the `kafka` transport is a CloudEvent in its system's topic: the idempotency key is its key and its `ce_id`, `ce_type` is `{System}.{request}`, its extensions are `tenant`, `attempt` and `deadline`, and the body is the arguments without `timeout`. The integration service consumes it, retries the call to its system itself, and answers with an API command as usual.

`reasonrd topics --format json` lists every topic the model needs, for Terraform or GitOps; the engine refuses to start without them unless `create_topics` lets `migrate` make them.
