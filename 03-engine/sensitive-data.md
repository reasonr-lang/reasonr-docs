# Sensitive data in the engine

The model marks whose data is what ([sensitive data](../02-language/sensitive-data.md)); the engine encrypts it, finds it without decrypting, and forgets a subject by destroying a key. This page is for the operators who keep the keys. RFC [§20](../06-specification/rfc/20-sensitive-data-and-crypto-shredding.md#20-sensitive-data-and-crypto-shredding), [§31](../06-specification/rfc/31-the-default-engine-implementation.md#31-the-default-engine-implementation).

```yaml
crypto:
  kms: { type: vault, address: "https://vault:8200", key: reasonr, token_env: VAULT_TOKEN }
  # kms: { type: local, key_env: REASONR_MASTER_KEY }   # 32 bytes in base64: development, air-gapped setups
  cache: { subjects: 100000, ttl: 5m }
  forget_log: audit                                     # a store outside the main database
```

## The keys

- A **master key** lives in a key management service, never in the database: Vault's Transit engine (`type: vault`: `address`, `key`, `token`/`token_env`, `mount`, `namespace`, `timeout`), or a local key from the environment (`type: local`). Test mode uses a random key in memory.
- A **tenant key**, wrapped by the master key, is in the main database.
- A **subject key** per subject, with a version, wrapped by the tenant key. `forget` destroys it.
- **Values** are encrypted with AES-256-GCM under the subject key. **Searches and uniqueness** go through blind indexes, HMAC-SHA-256 of the value.
- The engine caches unwrapped subject keys (`cache.subjects`, `cache.ttl`).

Ciphertexts are wherever the values go: rows, the outbox, timers, idempotent answers, the event store, asynchronous projections. Values never reach logs or the bus. A server whose model has sensitive data does not start without `crypto` (C0007), except in test mode.

## Forgetting

`forget(id)` destroys the subject's key and erases its fields and blind keys in the unit of work's transaction. Its data is unreadable everywhere at once, and its unique values are free.

## Backups

A backup of the main database holds the keys of subjects forgotten after it was taken. So the engine writes every forget to a **forget journal** in a store that is not restored with the main one (`crypto.forget_log`; `reasonrd check` warns when it is missing or in the main database, C0009). After a restore:

1. restore the main database;
2. before starting the servers, `reasonrd sensitive replay --config engine.yaml --model src --since 2026-10-01T03:00:00Z` repeats the forgets written after the backup;
3. start the servers.

## Rotating the master key

```sh
reasonrd sensitive rotate --config engine.yaml --model src --from engine.old.yaml   # to the new crypto.kms
reasonrd sensitive rotate --config engine.yaml --model src                          # to a new version of the same key
```

The tenant keys are rewrapped; the data is not re-encrypted and the servers keep running. For Vault, the new version comes from `vault write -f transit/keys/reasonr/rotate`.

## External models

Everything the engine sends an external model passes its **egress guard**: the apps' assistant's prompts (the conversation, the person's question, the tools' answers) and an agent's tool results over MCP.

- **Sensitive values** — the fields a model marks, and those the compiler knows a query's answer carries whatever its value type marks — become stable placeholders, `⟨Rider.phone#1⟩`, kept in the conversation's session (an MCP session's across its calls).
- **Free text** — `@freetext` fields and parameters, the answers' fields taken from them, what the person typed in the chat — is scanned by a recognizer inside the perimeter, Microsoft Presidio's analyzer, and by the model's own patterns; its findings become `⟨phone#2⟩`, `⟨card#3⟩`.
- The model's answer, and the arguments of the calls it asks for, get the values back before they reach the person or a command; a command the assistant proposes still waits for the person's confirmation.
- Each session is recorded: the way, the tenant, the kinds masked and their counts, never a value (`msg=egress` in the log, `reasonr_egress_masked_total{via, kind}`).

```yaml
egress:
  mode: mask                     # mask (the default), block, allow
  kinds: [phone, email, card, iban, person, location, document, ip]
  threshold: 0.35                # a finding below it is not masked
  recognizer: { type: presidio, url: "http://presidio:5002", languages: [en, de] }   # reasonr-deploy publishes it at 5002
```

| `egress` | |
|---|---|
| `mode` | `mask`: placeholders; `block`: a call that would send a sensitive value or a finding of `kinds` is refused, and the assistant says so; `allow`: nothing is masked. Without `egress`, `mask` — but in test mode, where tests read what agents read |
| `kinds` | the recognized kinds the policy masks (or blocks): `phone`, `email`, `card`, `iban`, `person`, `location`, `document`, `ip`, `crypto`, `url`, `date` |
| `threshold` | the recognizer's score from 0 to 1 below which a finding is not masked; Presidio scores a phone without context words 0.4 |
| `recognizer` | `type: presidio` with the analyzer's `url` (or `url_env`), the `languages` its NLP models cover (a text in another is analyzed as the first one's), `timeout` (5 s) |

Free text no recognizer could scan — none configured, or the analyzer down — is never sent as it is: `mask` replaces it whole with `⟨text, not scanned⟩`, `block` refuses the call. [The delivery](../04-tools/delivery.md) places Presidio's analyzer as the dependency `presidio`.

## A value's sensitive fields

A field that is `@sensitive` in a value object stays encrypted wherever the value goes. A parameter `profile Profile` whose type marks `email` and `phone` keeps those two encrypted in the event store, the calls' journal and the outbox, under the key of the event's or the command's entity, and the profile's other fields plain. The parameter itself needs no mark. After `forget` the two read `none` and the rest of the value stays. The engine looks through value objects nested in values, not through lists of them: a `list<Contact>` parameter is marked `@sensitive` as a whole.

### How to check

**Ask the agent:** "Pass a value with a sensitive field in a plain command parameter, raise an event with it, and show that the store holds the field encrypted and that forgetting erases it."

**In the terminal:**

```sh
reasonr check src            # no W1021 for profile.email: the field is sensitive in Profile
reasonrd test src
```

In PostgreSQL the event's row in `ev_events` holds the profile with `email: null` and a ciphertext named `profile.email` beside it.

## When the marking changes

When a field becomes or stops being `@sensitive`, `reasonrd migrate` (and the server's start) encrypts or decrypts its values in rows and rebuilds the blind indexes. Events already in the outbox and the event store stay as they were: the subject of an old parameter cannot be recovered, so `forget` does not reach those values. If they must go, the journal is cleaned with the database's tools.

During a rollout the previous release still runs on the migrated database and cannot read the new marking, so such a change takes two releases (E1109). An update with downtime makes it in one: every process of the previous release is stopped first, then `reasonrd migrate --stopped --config engine.yaml --model src` changes the marking at once, and the new release starts.

### Finding by a sensitive text

A `@text` index over sensitive fields alone (a person's name, a phone) finds by the **whole text**: the engine keeps a keyed hash of the normalized value — trimmed, lowercased, spaces collapsed — and `byWords.matches(search)` finds the records whose field equals the search the same way. Words of the value are not searchable: a word index of a name would reveal it. A text index that mixes sensitive and ordinary fields is E1241.

### How to check

**Ask the agent:** "Mark the rider's name `@sensitive` with a text index, and show that a search finds them by the whole name and not by a part."

**In the terminal:**

```sh
reasonr check src                                  # E1241 for a text index over sensitive and plain fields
reasonrd test src                                  # the search tests: the whole name finds, a word does not
```

In the database the name is ciphertext, and the index's words column holds one token `x<hex>` per record instead of words.

## Why

- [Crypto-shredding](../07-why/sensitive-data.md#crypto-shredding): forgetting that reaches the backups.
