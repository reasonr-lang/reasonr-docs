# Modules

A **module** is a part of a model another project uses: authentication, geometry, a payment flow. It has bounded contexts, apps and primitives like a project, and may come with Go code (native functions, engine plugins) and the implementations of its primitives. A project requires it by version, and its contexts join the project's program. RFC [§23.3](../06-specification/rfc/23-project-parts-and-directories.md#233-modules).

```yaml
# reasonr.yaml of the project
src: src
requires:
  github.com/reasonr-lang/reasonr-auth: v0.7.11
replace:                                   # a local checkout while changing it
  github.com/reasonr-lang/reasonr-auth: ../reasonr-auth
```

```rr skip
# src/contexts/Riders/auth.acl.rr
acl Auth
  ## A signed-in user acts as a rider with the same identifier
  actor Rider = Auth.User
```

## The rules

- **A module** is a directory with `reasonr.yaml`, whose `module` key is its path, and `src` with the same parts as a project.
- **Its contexts compile into the project's program**: one unit of work, one store. Its tests are not the project's.
- **A project does not change a module's model.** It translates it into its own in an [ACL](contexts-and-acl.md) (`actor Rider = Auth.User`, reactions to the module's events, ACL queries), and replaces its rules or reacts to it with an [extension](tenants-and-extensions.md).
- **Apps** may combine the screens of the project and the module: `app(Auth.User) Rider` with the rider's screens and the account's.

## Versions

```sh
reasonr mod download   # the modules into the module cache, versions and sums into reasonr.lock
reasonr mod verify     # the cache against reasonr.lock
```

Modules are fetched by git tag into the module cache (`REASONR_MODCACHE`, by default `<user cache>/reasonr/mod`), read-only, as Go does. `replace` substitutes a local directory, without the cache and the checksum.

## The standard modules

| Module | What it gives |
|---|---|
| [Authentication](../05-modules/README.md) (`reasonr-auth`) | the `Auth` context: users, people's sign-in through Keycloak by password or phone, invitations, machines and agents, the realm generated from the model |
| [Pilot geometry](https://github.com/reasonr-lang/pilot-geo) (`pilot-geo`) | the native modules `Earth` and `H3` |

[Part 5](../05-modules/README.md) describes each.

## Why

- [Modules translated, not edited](../07-why/structure.md#modules-translated-not-edited): a module upgrades without breaking the projects that use it.

## In the guide

For product engineers, by task: [7.6. Reuse: traits and modules](../08-guide/7-growing/6-reuse.md).
