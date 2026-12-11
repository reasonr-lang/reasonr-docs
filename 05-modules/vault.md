# Vault

`reasonr-vault` keeps the sensitive data's master key in HashiCorp Vault's Transit engine: a Transit key that never leaves Vault wraps the tenant keys, with each key's context as associated data. It uses only `net/http`, no SDK. The standard `reasonrd` links it.

```yaml
crypto:
  kms: { type: vault, address: "https://vault:8200", key: reasonr, token_env: VAULT_TOKEN }
```

| Key | |
|---|---|
| `address` | Vault's address |
| `key` | the Transit key's name |
| `token`, `token_env` | the token, or the variable holding it |
| `mount` | the Transit engine's mount, `transit` by default |
| `namespace` | a Vault Enterprise namespace |
| `timeout` | a call's deadline, `10s` |

## Rotation

`vault write -f transit/keys/reasonr/rotate` makes a new version of the key; `reasonrd sensitive rotate --config engine.yaml --model src` then rewraps every tenant key with it, while the servers run. Moving to another key service is `reasonrd sensitive rotate --from old.yaml` ([sensitive data](../03-engine/sensitive-data.md)).

The engine caches unwrapped keys (`crypto.cache`), so Vault is called when a tenant's or a subject's key is first needed, not on every value.
