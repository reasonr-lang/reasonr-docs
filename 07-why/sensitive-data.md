# Why: sensitive data

All from the engine's plan 0004 unless said otherwise.

## Sensitive, not personal

**Chosen:** the annotation is `@sensitive`, and the commands `reasonr sensitive` and `reasonrd sensitive`. **Instead of** `@personal` and `pii`, the names before v0.7.4. **Because** a card's payment token or a partner's API key needs the same encryption, masking and forgetting, and is not personal data. (Plan 0040, decisions M5–M6.)

## Crypto-shredding

**Chosen:** each subject's data is encrypted with its own key; forgetting destroys the key. **Instead of** erasing data everywhere it went, which never reaches backups and queues. (RFC [§20](../06-specification/rfc/20-sensitive-data-and-crypto-shredding.md#20-sensitive-data-and-crypto-shredding).)

## Taint checking in the compiler

**Chosen:** the model marks whose data is what, and the compiler checks every explicit flow: a sensitive value reaches only a sensitive place of the same subject. Implicit flows through conditions are not tracked, a known limitation. **Because** an agent cannot leak a phone number into a log or a plain field. (Plan 0001, decision 10; RFC §20.2.)

## Encrypt in the engine

**Chosen:** in a shared library the store adapters call: ciphertext is what reaches the database and the outbox. **Instead of** the database's encryption, which has no per-subject shredding. (Decision 1.)

## Three levels of keys

**Chosen:** a master key in a key service wraps a tenant key, which wraps the subject keys; the key service is called once per tenant and process. **Instead of** wrapping subject keys in the key service directly, which puts its latency on the command path. (Decision 2.)

## Subject keys in the main store

**Chosen:** keys live in the main store, so creating one and destroying it are atomic with the data. **Instead of** a separate key store, which leaves a window when forgotten data can be read. (Decision 3.)

## A ciphertext per value

**Chosen:** each sensitive value is encrypted separately, a value or a collection whole, marked `{"$p": …}` in the JSON. **Instead of** one envelope per row and subject, which a partial write and a read of one field would decrypt whole. (Decision 4.)

## The algorithms

**Chosen:** AES-256-GCM with a random nonce and the owner, member, subject and key version as associated data, so a ciphertext cannot move; blind indexes as HMAC-SHA-256 truncated to 16 bytes, keyed per tenant and field; HKDF for derived keys; the Go standard library only. **Instead of** an external dependency in the kernel. (Decisions 5–6.)

## Data after forgetting

**Chosen:** a forgotten subject may get data again, under a new key version; old ciphertexts read as `none` forever. **Instead of** a tombstone that never stores the subject again, unexpected for a model that accepts a new sign-up. (Decision 7.)

## Forgetting is strict

**Chosen:** a unit of work that writes a subject's data checks its keys' versions at commit, and a mismatch reruns it; `forget` erases the subject's fields and blind keys in its transaction, found by a `subjects` column, so unique values are free at once. **Instead of** a deferred sweep, or destroying the key only. (Decisions 8–9.)

## Values that leave a command

**Chosen:** the compiler knows each sensitive value's subject and passes it with the unit of work, so requests and notifications stored by the engine are encrypted too; an error takes no sensitive value at all (E0908), since it goes back to the caller as it is; a projection's sensitive field sets its subject's field (E0906). The integration service gets plain values (it processes them); the bus gets `none` (its storage is out of `forget`'s reach). (Decisions 10–11.)

## Key services, backups, logs

**Chosen:** `memory`, `local` and `vault` key services first, cloud ones later; a forget journal in a store outside the main database, and `reasonrd sensitive replay` after a restore; the in-memory engine encrypts the same way; sensitive arguments masked in every log and trace; keys cached with an eviction broadcast after forget; existing plain data encrypted by a migration. (Decisions 12–17.)
