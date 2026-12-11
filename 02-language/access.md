# Access

Who may call what is part of the model, next to the command it guards, and nowhere else: the API, the interface and the agents' tools all follow it. Access has three layers. **Roles and actors** admit a caller to a method. **Configurable roles** let an organization's administrators decide those permissions as data. **Scopes** restrict which records an admitted caller sees and changes. RFC [§19](../06-specification/rfc/19-access-roles-and-actors.md#19-access-roles-and-actors), [§15.3](../06-specification/rfc/15-timers.md#153-scopes).

## Roles and actors

```rr
role admin
role support

actor Customer
  id uuid
  name string

  command(self) Rename(newName string)
    renamed(newName: newName)

  event renamed(newName string)
    name = newName

aggregate Order
  id uuid
  customer Customer.Id?

  @create
  command(Customer) Place()
    placed(by: me)

  command(customer, support) Cancel()
    cancelled()

  command(admin) Purge()
    cancelled()

  event placed(by Customer.Id)
    customer = by

  event cancelled()
```

A **role** is declared at the top, `role admin`, and comes from sign-in: the engine reads the caller's roles from its credentials. An **actor** is an aggregate that is a user: its identifier is the user's identifier in sign-in.

The list in parentheses admits a caller when **any one** entry does:

| Entry | Admits | Where |
|---|---|---|
| none (no parentheses) | any signed-in caller | everywhere |
| `self` | the actor itself: the caller's id is this record's `id` | actor commands |
| a field, `customer` | the actor whose id is in that field | commands |
| an actor type, `Customer` | any actor of that type; `me` is its id | everywhere |
| a role, `admin` | a caller with the role | everywhere |

A name in parentheses is looked up among `self`, the fields, the actor types and the roles; a role named like a field is an error. A caller who fails gets `forbidden`. An actor may also have roles, so `app(Staff, admin)` admits staff and callers with `admin`.

Access is written once, on the method. The interface hides a node whose method the caller may not call ([apps and screens](apps-and-screens.md)), the API refuses it, and MCP does not list it as a tool.

## Configurable roles

An organization usually wants its own roles: a "dispatcher" in one company may suspend drivers and in another may not. An actor marked **`@configurable`** gets its permissions from data, and its administrators define them.

```rr continue
# file: roles.rr
## A role an administrator defines: its permissions and scopes
aggregate Role(std.Role<admin>)
  id uuid

## An employee whose permissions are the roles assigned to them
@configurable
actor Employee(std.HasRoles<Role, admin>)
  id uuid

aggregate Driver
  id uuid
  suspended bool

  command(Employee) Suspend()
    suspendedSet(flag: true)

  command(Employee) Reinstate()
    suspendedSet(flag: false)

  event suspendedSet(flag bool)
    suspended = flag

permissions(DriverDesk, [Driver.Suspend, Driver.Reinstate])
```

- A configurable actor's call is admitted when the access in parentheses passes **and** the method's permission, or a group that holds it, is among its grants.
- A **`Permission`** is the path of a public command or query, `Driver.Suspend`, checked by the compiler (E1254). `permissions(Name, [...])` names a group; a group holds permissions, not other groups.
- The standard traits give the usual shape. `std.Role<admin>` gives a role its `name`, `permissions` and `scopes`, and the commands `Define`, `Grant`, `Revoke`, `GrantScope` and `RevokeScope` for the role in brackets. `std.HasRoles<Role, admin>` gives the actor its `roles`, its own scopes, the commands `AssignRoles`, `GrantOwnScope` and `RevokeOwnScope`, and the private query `grants` that joins them.
- Without the traits, the actor declares the private query `grants(actorId)` whose value has `permissions set<Permission>` and, optionally, `scopes set<Scope>` (E1253).
- The API accepts only the model's permissions, groups and scopes. A released API version keeps them, so removing one is reported (E1108), and a renamed command keeps its permission with `@was`.

The interface has `PermissionTree` and `ScopeInput` to edit them.

## Scopes

A **scope** restricts what an actor's calls see and change: an employee sees the drivers of their own bases.

```rr
value EmployeeAccess
  all bool
  bases set<string>

actor Employee
  id uuid
  bases set<string>
  everything bool

  query access(employeeId Employee.Id) EmployeeAccess
    let e = [employeeId]
    return EmployeeAccess(all: e?.everything ?? false, bases: e?.bases ?? [])

aggregate Driver
  id uuid
  base string
  active bool

## Employees see the active drivers of their bases
@default
scope EmployeeDrivers(me Employee) Driver
  let a = Employee.access(employeeId: me)
  if a.all
    return true
  return base in a.bases && active
```

1. **The body is pure**, as a query's, and reads by identifier only: `[x]`, queries and ACL queries; a search is E1250. A private query, such as `Employee.access`, is how a record answers without showing its fields.
2. **The result** is `true` (everything), `false` (nothing) or a **filter**: conditions joined by `&&`, each comparing a field of the type with a value the body computed (`==`, `!=`, `<`, `<=`, `>`, `>=`, `in`, a bool field, `!field`). Every filter return has the same conditions (E1251).
3. **Where it applies**, for a caller of the actor type: every search of the type gets the conditions; `[id]` of a record outside them is `none`; a command on an existing record outside them is `forbidden`. Timers, ACL reactions and migrations are not restricted.
4. **`@default` scopes** apply to every caller of the actor type and join with `&&`. The others are **granted**: a configurable actor holds them in the `scopes` of its grants, the granted ones join with `||` and then with the defaults by `&&`. When a type has granted scopes for the actor type and the caller holds none, it sees nothing.
5. A **`Scope`** value is a scope's name, `North` or `Drivers.North` (E1255).

The engine runs a scope once per call and type, and adds its conditions to the search the database runs, so a scope costs no extra reads of records.

## In tests

A test calls as a role, `.as(admin)`, or as an actor, `.as(e1)` with `e1` an identifier variable. Configurable actors are set up by the commands of their roles in `given`, as in production.

## Why

- [Access in the model](../07-why/model.md#access-in-the-model): one place for the API, the interface and the agents.
- [Scopes as filters](../07-why/model.md#scopes-as-filters-configurable-roles-as-data): row-level security the database runs.

## In the guide

For product engineers, by task: [4.1. Who may do what: roles and actors](../08-guide/4-people/1-roles-and-actors.md), [4.2. Who sees what: scopes](../08-guide/4-people/2-scopes.md), [4.3. Roles set by the administrator](../08-guide/4-people/3-configurable-roles.md).
