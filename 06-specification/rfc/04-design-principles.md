## 4. Design principles

1. **Business logic is the first-level abstraction.** Whatever can be derived from the model, the engine derives.
2. **Commands return nothing.** The result of a command is events, notifications, errors and deferred effects. Only queries (`query`) read data — CQRS by construction.
3. **Only events change state.** The command decides, the event applies.
4. **All or nothing.** If a command ends with at least one error, none of its effects are applied.
5. **Outside only after commit.** Notifications and requests to external systems leave after the engine has committed the changes.
6. **Determinism.** With the same input and state, a command gives the same result. The engine provides `now` and `new`.
7. **Explicitness.** Arguments are passed by name only. Fields, arguments and variables do not shadow each other. No implicit conversions, no `null`.
8. **Minimal punctuation.** Structure comes from indentation and keywords. A colon means only "argument: value".
9. **Implementation is not the model's business.** How entities and events are stored, whether there is a command journal, which bus, which protocol, how data is encrypted and tenants are isolated — the engine decides.
