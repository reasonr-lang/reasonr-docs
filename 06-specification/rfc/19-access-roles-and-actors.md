## 19. Access: roles and actors

A **role** is declared at the top level: `role admin`. Roles come from authentication, which the engine performs.

An **actor** (`actor`) is an entity that is a user of the system. Its identifier is the user's identifier in authentication.

Access to a public command, query or app is a list in parentheses; any one condition is enough:

| Element | Who may call | Where it applies |
|---|---|---|
| *(no parentheses)* | Any authenticated caller | everywhere |
| `self` | The actor itself (caller = `id`) | actor commands |
| `<field>` | The actor whose id is in the field, for example `customer` | commands |
| `<Actor>` | Any actor of this type; `me` is available inside | everywhere |
| `<role>` | A user with the role | everywhere |

The compiler resolves a name in parentheses among `self`, fields, actors and declared roles. A role named like a field is a compile error. If access fails, the client gets `forbidden`.
