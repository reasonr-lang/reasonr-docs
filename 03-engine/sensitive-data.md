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

## When the marking changes

When a field becomes or stops being `@sensitive`, `reasonrd migrate` (and the server's start) encrypts or decrypts its values in rows and rebuilds the blind indexes. Events already in the outbox and the event store stay as they were: the subject of an old parameter cannot be recovered, so `forget` does not reach those values. If they must go, the journal is cleaned with the database's tools.

## Why

- [Crypto-shredding](../07-why/sensitive-data.md#crypto-shredding): forgetting that reaches the backups.
