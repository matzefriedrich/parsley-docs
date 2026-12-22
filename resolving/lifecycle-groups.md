---
meta:
  title: "Parsley - Lifecycle Groups: Control the Teardown Order of Services"
description: Group services and declare the order in which Parsley disposes them, independent of the order in which they were resolved.
icon: file
label: Lifecycle Groups
order: 105
tags: [ registration, resolving, cleanup, lifetime management ]
category:
  - Registration
  - Resolving
---
# Lifecycle Groups

By default, Parsley disposes services in the reverse order of their creation. Lifecycle groups, introduced in version v1.8.0, let you declare a teardown order that does not depend on the resolution order. A typical case is stopping message consumers before closing the database they write to.

## When You Need Groups

The default order already disposes a service before its dependencies, because dependencies are created first. You do not need groups for that. Use them if the order matters between services that do not depend on each other in code, for example:

* A telemetry or log exporter that must be flushed after all other services have stopped.
* A message consumer that must stop before an outbound connection closes, although neither one references the other.
* Services whose order of creation varies, for instance because they are resolved lazily or on demand.

The [graceful shutdown walkthrough](graceful-shutdown.md) shows groups in a complete application.

## Assigning Services to a Group

There are two ways to assign a service to a lifecycle group:

* Pass the `types.InLifecycleGroup` option to `RegisterWithOptions`, `RegisterSingletonWithOptions`, `RegisterScopedWithOptions`, or `RegisterTransientWithOptions`.
* Register services through a view created with `registration.InGroup`. The view assigns every registration made through it to the group, so you can use it with the existing registration functions and modules.

A service belongs to exactly one group. Services registered without a group belong to `types.DefaultLifecycleGroup` (`default`). An empty group name or two different group names for the same registration result in a registry error.

### Groups and Modules

A view created with `InGroup` passes its group on to the modules registered through it, so a module does not have to know about lifecycle groups. Linked registries and scopes created from a view keep the group.

```go
_ = registration.InGroup(registry, "persistence").RegisterModule(persistenceModule)
```

Registering a service through a view with a different `InLifecycleGroup` option results in an error.

### Registration Errors

Check the errors returned by the registration functions. You can tell the two group-related errors apart with `errors.Is`:

| Error                            | Cause                                      |
|----------------------------------|--------------------------------------------|
| `types.ErrEmptyLifecycleGroupName` | The group name is empty.                   |
| `types.ErrMultipleLifecycleGroups` | The registration names two different groups. |

## Declaring the Teardown Order

Call `SetTeardownOrder` on the registry to list the groups in the order in which they shall be disposed.

:::code language="golang" source="/examples/resolving-services/cmd/lifecycle-groups/main.go" :::

The example produces the following output, although the database is resolved last:

```text
Stopping message consumer
Closing database
```

The following rules apply:

* Services within the same group are disposed in the reverse order of their creation.
* Services of the `default` group and of groups that are not listed are disposed together at the position of `default`, or last if `default` is not listed.
* The resolver reads the order when it is created. Call `SetTeardownOrder` before `NewResolver`.
* Each call to `SetTeardownOrder` replaces the previous order. Empty names are ignored, and a repeated name keeps its first position.
* Linked registries and scopes take over the order that is declared at the time they are created.

## Scoped Services

A scoped context does not take over the order from the registry. Declare it when you create the context, as the following example does:

:::code language="golang" source="/examples/resolving-services/cmd/scoped-teardown/main.go" :::

The example produces the following output:

```text
Flushing outbox
Committing transaction
```

`bootstrap.RunParsleyApplication` does this for the application context.

> **Note:** The teardown order applies within singleton services and within scoped services, but not across the two. `Resolver.Shutdown` disposes singletons and `DisposeScope` disposes scoped services. Listing the group of a singleton service before the group of a scoped service does not dispose the singleton service first.
