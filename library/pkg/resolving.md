# resolving

```go
import "github.com/matzefriedrich/parsley/pkg/resolving"
```

## Index

- [func Activate\[T any\]\(ctx context.Context, resolver types.Resolver, activatorFunc any, options ...types.ResolverOptionsFunc\) \(T, error\)](<#Activate>)
- [func DisposeScope\(ctx context.Context\) error](<#DisposeScope>)
- [func NewResolver\(registry types.ServiceRegistry\) types.Resolver](<#NewResolver>)
- [func NewScopedContext\(ctx context.Context\) context.Context](<#NewScopedContext>)
- [func NewScopedContextWithOptions\(ctx context.Context, options ...ScopeOptionsFunc\) context.Context](<#NewScopedContextWithOptions>)
- [func ResolveRequiredService\[T any\]\(ctx context.Context, resolver types.Resolver\) \(T, error\)](<#ResolveRequiredService>)
- [func ResolveRequiredServices\[T any\]\(ctx context.Context, resolver types.Resolver\) \(\[\]T, error\)](<#ResolveRequiredServices>)
- [func WithInstance\[T any\]\(instance T\) types.ResolverOptionsFunc](<#WithInstance>)
- [type NamedServiceResolverActivatorFunc](<#NamedServiceResolverActivatorFunc>)
  - [func CreateNamedServiceResolverActivatorFunc\[T any\]\(\) NamedServiceResolverActivatorFunc\[T\]](<#CreateNamedServiceResolverActivatorFunc>)
- [type ScopeOptionsFunc](<#ScopeOptionsFunc>)
  - [func WithTeardownOrder\(groups ...string\) ScopeOptionsFunc](<#WithTeardownOrder>)

<a name="Activate"></a>
## func [Activate](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/activate.go#L13>)

```go
func Activate[T any](ctx context.Context, resolver types.Resolver, activatorFunc any, options ...types.ResolverOptionsFunc) (T, error)
```

Activate attempts to create and return an instance of the requested type using the provided resolver. Use this method to instantiate service objects of unregistered types. The specified activator function can have parameters to demand service instances for registered service types. The returned instance is not tracked for disposal; it is owned by the caller.

<a name="DisposeScope"></a>
## func [DisposeScope](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/scope.go#L42>)

```go
func DisposeScope(ctx context.Context) error
```

DisposeScope disposes all services in the given context that implement the Disposable interface.

<a name="NewResolver"></a>
## func [NewResolver](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/resolver.go#L61>)

```go
func NewResolver(registry types.ServiceRegistry) types.Resolver
```

NewResolver creates and returns a new Resolver instance based on the provided ServiceRegistry.

<a name="NewScopedContext"></a>
## func [NewScopedContext](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/scope.go#L26>)

```go
func NewScopedContext(ctx context.Context) context.Context
```

NewScopedContext creates a new context with an associated service instance map, useful for managing service lifetimes within scope.

<a name="NewScopedContextWithOptions"></a>
## func [NewScopedContextWithOptions](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/scope.go#L32>)

```go
func NewScopedContextWithOptions(ctx context.Context, options ...ScopeOptionsFunc) context.Context
```

NewScopedContextWithOptions creates a new context with an associated service instance map and the given scope options. The scoped services disposed via DisposeScope honour the declared lifecycle group teardown order.

<a name="ResolveRequiredService"></a>
## func [ResolveRequiredService](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/resolver.go#L46>)

```go
func ResolveRequiredService[T any](ctx context.Context, resolver types.Resolver) (T, error)
```

ResolveRequiredService resolves a single service instance of the specified type using the given resolver and context. The method can return the following errors: ErrorCannotResolveService, ErrorAmbiguousServiceInstancesResolved.

<a name="ResolveRequiredServices"></a>
## func [ResolveRequiredServices](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/resolver.go#L21>)

```go
func ResolveRequiredServices[T any](ctx context.Context, resolver types.Resolver) ([]T, error)
```

ResolveRequiredServices resolves all registered services of a specified type T using the given resolver and context.

<a name="WithInstance"></a>
## func [WithInstance](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/resolver_options.go#L19>)

```go
func WithInstance[T any](instance T) types.ResolverOptionsFunc
```

WithInstance Creates a ResolverOptionsFunc that registers a specific instance of a type T with a service registry to be resolved as a singleton.

<a name="NamedServiceResolverActivatorFunc"></a>
## type [NamedServiceResolverActivatorFunc](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/named_service_resolver.go#L11>)

NamedServiceResolverActivatorFunc defines a function for resolving named services.

```go
type NamedServiceResolverActivatorFunc[T any] func(context.Context, types.Resolver) func(string) (T, error)
```

<a name="CreateNamedServiceResolverActivatorFunc"></a>
### func [CreateNamedServiceResolverActivatorFunc](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/named_service_resolver.go#L14>)

```go
func CreateNamedServiceResolverActivatorFunc[T any]() NamedServiceResolverActivatorFunc[T]
```

CreateNamedServiceResolverActivatorFunc creates a NamedServiceResolverActivatorFunc for resolving named services.

<a name="ScopeOptionsFunc"></a>
## type [ScopeOptionsFunc](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/scope.go#L14>)

ScopeOptionsFunc configures a scoped context created by NewScopedContextWithOptions.

```go
type ScopeOptionsFunc func(*scopedContextOptions)
```

<a name="WithTeardownOrder"></a>
### func [WithTeardownOrder](<https://github.com/matzefriedrich/parsley/blob/main/pkg/resolving/scope.go#L19>)

```go
func WithTeardownOrder(groups ...string) ScopeOptionsFunc
```

WithTeardownOrder declares the lifecycle group teardown order for a scoped context. Empty group names are ignored and duplicate group names keep their first occurrence position. The order applies to the scoped services of the context only; singleton services are disposed separately by Resolver.Shutdown.
