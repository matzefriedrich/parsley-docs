---
meta:
  title: "Parsley - Cleanup After Failed Resolve Operations"
description: Learn which service instances Parsley disposes when a resolve operation fails, and which instances it keeps.
icon: file
label: Failed Resolve Cleanup
order: 108
tags: [ resolving, cleanup, disposable, error handling ]
category:
  - Resolving
---
# Cleanup After Failed Resolve Operations

Resolving a service can construct a whole graph of dependencies. If a constructor function fails halfway through, the services constructed up to that point would remain in the cache, although the operation that needed them did not succeed. Since version v1.9.0, Parsley disposes them and removes them from the cache. You do not have to enable this behavior. It applies to failures that are reported as errors; Parsley does not recover from panics.

## Example

In the following example, `newConnection` succeeds and the repository constructor fails on its first call.

:::code language="golang" source="/examples/resolving-services/cmd/failed-resolve/main.go" :::

The example produces the following output:

```text
Attempt 1
Opening connection
Closing connection
Resolve failed: schema migration failed
Attempt 2
Opening connection
Resolved repository
Shutting down
Closing connection
Disposing settings
```

The first attempt closes the connection again. The second attempt opens a new one instead of reusing a cached instance. The `settings` instance was registered with `RegisterInstance`, so it survives the failed attempt and is disposed only when the resolver shuts down.

## What Gets Disposed

| Instance                                                               | After a failed resolve operation |
|------------------------------------------------------------------------|----------------------------------|
| Singleton constructed by the operation                                 | Disposed and removed             |
| Scoped service that depends on such a singleton                        | Disposed and removed             |
| Scoped service that does not depend on such a singleton                | Kept until the scope is disposed |
| Instance resolved by an earlier operation                              | Kept                             |
| Instance that another resolve operation has used in the meantime       | Kept, including its dependencies |
| Instance registered via `RegisterInstance` or passed with `WithInstance` | Kept                             |
| Transient service                                                      | Not tracked, so not disposed     |

Only services that implement `types.Disposable` have a `Dispose` method to call. Parsley removes the other singleton instances from the cache as well.

> **Note:** Parsley never disposes transient services. If a transient service holds a resource and is constructed during a failed operation, its `Dispose` method is not called.

## Disposal Order

Parsley disposes scoped services before singleton services. Within each of the two, it uses the reverse order of creation, or the order declared with [lifecycle groups](lifecycle-groups.md).

## Error Handling

The returned error keeps the original failure as its cause, so `errors.Is` matches the error returned by your constructor function. If disposing an instance fails too, Parsley appends those errors to the cause. They do not replace the original failure:

```text
service activation failed: boom (teardown errors: close failed)
```

Rollback passes the context of the resolve operation to `Dispose`. If that context is canceled, for example because it caused the failure, use `context.WithoutCancel` for cleanup work that must complete.

## Lazy and Named Services

The same rules apply when a `Lazy[T]` value or a named service resolver constructs the instance. Note that `Lazy[T].Value` returns the zero value of `T` if the activation fails, and does not return the error.
