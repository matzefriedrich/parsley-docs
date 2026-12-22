---
meta:
  title: "Parsley - Service Disposal & Cleanup: Manage Service Lifecycles and Resource Disposal"
description: Learn how to manage resource cleanup and lifecycle disposal for singleton and scoped services using the Disposable interface in Parsley.
icon: file
label: Service Disposal
order: 110
tags: [ resolving, cleanup, disposable, lifetime management ]
category:
  - Resolving
---

# Service Disposal & Cleanup in Parsley

When building robust Go applications, managing the lifecycle of resources such as database connections, file handles, or network clients is critical. Parsley provides built-in support for explicit resource cleanup and automatic service disposal through the `Disposable` interface and resolver shutdown methods.

## The `Disposable` Interface

Any service that requires explicit cleanup when it is no longer needed can implement the `types.Disposable` interface:

```go
type Disposable interface {
    Dispose(ctx context.Context) error
}
```

When services managed by Parsley implement `Dispose(ctx context.Context) error`, the framework can automatically track them and invoke their cleanup routines during application shutdown or scope disposal.

## Singleton Service Disposal: `Resolver.Shutdown`

Singleton services remain valid for the lifetime of the resolver. To clean up all resolved singleton services that implement `Disposable`, you can call the `Shutdown` method on the `Resolver` interface:

```go
err := resolver.Shutdown(ctx)
```

### Example

Consider a disposable service registered as a singleton:

```go
type DatabaseClient struct {
    closed bool
}

func (db *DatabaseClient) Dispose(ctx context.Context) error {
    db.closed = true
    return nil
}

func NewDatabaseClient() *DatabaseClient {
    return &DatabaseClient{}
}
```

Register, resolve, and shut down the singleton service:

```go
registry := registration.NewServiceRegistry()
_ = registration.RegisterSingleton(registry, NewDatabaseClient)

resolver := resolving.NewResolver(registry)
ctx := resolving.NewScopedContext(context.Background())

// Resolve the singleton service
client, _ := resolving.ResolveRequiredService[*DatabaseClient](ctx, resolver)

// Shut down the resolver to clean up singletons
err := resolver.Shutdown(ctx)
if err != nil {
    // Handle the error
}
```

## Scoped Service Disposal: `DisposeScope`

For services registered with a scoped lifetime, instances are tied to a specific context (such as an HTTP request or task scope). You can dispose of all scoped services associated with a context by calling `DisposeScope`:

```go
err := resolving.DisposeScope(ctx)
```

### Example

```go
registry := registration.NewServiceRegistry()
_ = registration.RegisterScoped(registry, NewDatabaseClient)

resolver := resolving.NewResolver(registry)
ctx := resolving.NewScopedContext(context.Background())

// Resolve scoped service
client, _ := resolving.ResolveRequiredService[*DatabaseClient](ctx, resolver)

// Dispose the scope when the request or task completes
err := resolving.DisposeScope(ctx)
```

## Failed Resolve Operations

If a resolve operation fails, Parsley disposes the singleton services that the operation has constructed, along with the scoped services that depend on them. See [Cleanup After Failed Resolve Operations](failed-resolve-cleanup.md) for details.

## Lazy and Named Services

Instances obtained through `features.Lazy[T]` or a named service resolver are disposed according to the lifetime scope and lifecycle group of their registration.

## Instances Owned by the Caller

Parsley does not dispose the following instances. The caller is responsible for cleaning them up if needed:

* Transient services.
* Instances created with `resolving.Activate`.

## Disposal Order and Thread Safety

- **Reverse Order of Creation:** By default, Parsley disposes singleton or scoped instances in the **reverse order of their creation**. This ensures that dependencies created earlier outlive their dependents during teardown.
- **Explicit Order:** Use [lifecycle groups](lifecycle-groups.md) to declare a teardown order that does not depend on the creation order.
- **Thread Safety:** Service disposal is thread-safe, protecting against concurrent shutdown or scope disposal requests.
- **Error Aggregation:** If multiple services return an error during `Dispose`, Parsley aggregates them in a resolver error.

## Automatic Application Shutdown

When bootstrapping applications using `bootstrap.RunParsleyApplication`, Parsley disposes scoped services first and singleton services second when the application exits, so that scoped services can still use their singleton dependencies during teardown. No manual `Shutdown` call is needed.
