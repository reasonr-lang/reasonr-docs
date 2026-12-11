# 4.3. Roles set by the administrator

## The task

The clinic's administrator decides, without asking a developer, which staff may cancel visits and which may only look. Today: "Senior receptionist" may cancel, "Receptionist" may not.

## The tool

A staff member is a **configurable actor**: what they may do is data, kept in **role** records the administrator edits. The standard library has both ready: `std.Role` and `std.HasRoles`.

```rr
role admin

value VisitCard
  cancelled bool

## A role the administrator defines: its name and permissions
aggregate StaffRole(std.Role<admin>)
  id uuid

## A member of staff, whose permissions are their roles'
@configurable
actor Staff(std.HasRoles<StaffRole, admin>)
  id uuid

aggregate Appointment
  id uuid
  cancelled bool

  command(Staff) Cancel()
    cancelledSet()

  event cancelledSet()
    cancelled = true

  query(Staff) Card(appointmentId Appointment.Id) VisitCard
    return VisitCard(cancelled: [appointmentId]?.cancelled ?? false)
```

## Read it

- `aggregate StaffRole(std.Role<admin>)`: a role is a record with a name, permissions and the commands to change them (`Define`, `Grant`, `Revoke`), which an `admin` may call. The part in parentheses is a **trait**: ready fields and commands the record takes in ([lesson 7.6](../7-growing/6-reuse.md)).
- `@configurable actor Staff(std.HasRoles<StaffRole, admin>)`: a staff member has roles, assigned by `AssignRoles`.
- `command(Staff) Cancel()`: a staff member may call it **if** one of their roles grants the permission `Appointment.Cancel`.

A permission is the name of a public command or query: `Appointment.Cancel`. An administrator's screen lists them all as a tree (`PermissionTree`).

## The limit and why

**What a permission may be is fixed by the model; who has which is data.** An administrator can give "cancel visits" to a role, but cannot invent a permission the model does not have, and the parentheses still apply: only `Staff` can be granted `Appointment.Cancel`.

Why: an organization changes its roles every month, and should not need a release for it. The model still says what can be done at all, so a mistaken role can give too much of what exists, never something that does not.

## Check it

**Ask the agent:** "add this test and run the tests" (the [`test`](../../04-tools/mcp-tools.md#the-tools) tool). **In the terminal:** `reasonrd test .` ([the loop](../0-start/3-install-and-loop.md#in-the-terminal)).

```rr continue test
# file: roles.test.rr
test "A senior receptionist cancels, a receptionist cannot"
  let senior = new StaffRole.Id
  let junior = new StaffRole.Id
  let s1 = new Staff.Id
  let s2 = new Staff.Id
  let a1 = new Appointment.Id
  given
    [senior].Define(roleName: "Senior receptionist", rolePermissions: [Appointment.Cancel, Appointment.Card], roleScopes: []).as(admin)
    [junior].Define(roleName: "Receptionist", rolePermissions: [Appointment.Card], roleScopes: []).as(admin)
    [s1].AssignRoles(assigned: [senior]).as(admin)
    [s2].AssignRoles(assigned: [junior]).as(admin)
    [a1].Cancel().as(s1)
  when
    [a1].Cancel().as(s2)
  then
    error(forbidden())
```

## When it goes wrong

A permission that is not a public command or query of the model:

```rr fails E1254
role admin

aggregate StaffRole(std.Role<admin>)
  id uuid

@configurable
actor Staff(std.HasRoles<StaffRole, admin>)
  id uuid

permissions(Desk, [Appointment.Cancel])
```

**Ask the agent:** "check the model and fix it"; for a code it does not know, it reads the explanation (the [`check`](../../04-tools/mcp-tools.md#the-tools), [`explain_code`](../../04-tools/mcp-tools.md#the-tools) tools). **In the terminal:** `reasonr check .`, `reasonr diag explain E1254`.

## Try it

Name a group of permissions, "the reception desk", with `permissions(Desk, [Appointment.Cancel, Appointment.Card])`, and define the senior role with `[Desk]` instead of the two names. Answer: [appendix E, 4.3](../appendix/e-answers.md#43-roles-set-by-the-administrator).

Next: [medical data and "forget me"](4-sensitive-data.md).
