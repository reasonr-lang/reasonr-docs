## 34. Safety guarantees for "vibe coding"

Mistakes a product engineer or an agent **cannot** make at the model level:

| A mistake in ordinary code | Why ReasonR does not have it |
|---|---|
| A partially applied operation on several objects | With errors the effects are not applied; the engine ensures it |
| An external call (charging money) before commit and a rollback after it | External requests leave only after commit |
| Changing state bypassing the logic | Fields change only in events |
| `NullPointerException`, accessing an object that does not exist | No `null`; `[x]?.cmd()` is safe; the compiler checks optional values |
| A mixed-up argument or identifier | Arguments are named only, id types are nominal |
| Duplicates (two accounts for one phone) | Uniqueness is declared in the model and enforced by the engine |
| Sensitive data in the clear or in logs | `@sensitive` + leak control at compile time + encryption in the engine |
| Being unable to "forget" a user | `forget` is crypto-shredding everywhere, events and backups included |
| A full table scan | W1240 when no declared index covers a search |
| Dumping a million rows | Only by pages or `limit` ≤ 100 |
| Leaking internal state | Only value objects from queries go out |
| A customization for one client broke the others | Extensions are isolated from each other, base tests run for each extension |
| Infinite recursion | Recursion of one command is forbidden |
| A public method without authorization | Visibility is set by the name case, the compiler checks access |

What remains are **logic** errors in business rules. Against them — readability, acceptance tests at every level, `explain` and review.
