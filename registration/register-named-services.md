---
meta:
  title: Parsley - Registering Named Services to Manage Multiple Implementations
description: Use named service registration in Parsley to manage multiple implementations of the same interface with precise control.
icon: file
label: Named Services
tags: [ registration, multiple registrations, service factory ]
order: 85
category:
  - Registration
---
# Register Named Services

In Parsley, you can register services with specific names to support more granular control and flexible resolution of service instances. Named services are beneficial when you need to manage multiple implementations of the same interface or provide different configurations for different contexts.

When registering named services, you associate a unique name with each implementation. This allows you to resolve and retrieve the correct service based on its name, enhancing your application's flexibility and configurability.

Suppose you have an interface `DataService` with two implementations: `remoteDataService` and `localDataService`.

:::code language="golang" source="/examples/registration-concepts/internal/data_services.go" :::

## Register Named Services

Register each service with a unique name using `RegisterNamed`. This allows you to specify different names for each implementation and control their lifecycle.

:::code language="golang" source="/examples/registration-concepts/cmd/named-services/main.go" range="18-22" :::

In this example, `RegisterNamed` is used to register the constructor functions `NewRemoteDataService` and `NewLocalDataService` with the names `remote` and `local`, respectively. The `LifetimeTransient` parameter indicates that each service instance is transient and will be created anew each time it is resolved.

> **Note:** Implementation types with names are automatically registered as an unnamed service with the desired interface type and lifetime scope. So, named services can be resolved (separately) by name or as a list of service instances per interface type.

For singleton and scoped lifetimes, resolving by name and resolving by service type yield the same instance. If you register the same constructor function under a second name, that name gets its own instance.

## Resolve and Use Named Services

To resolve a named service, you use a factory function that takes the name of the service (a `string` parameter) and returns an instance of the service along with any errors. This resolution is performed using the `ResolveRequiredService` function:

:::code language="golang" source="/examples/registration-concepts/cmd/named-services/main.go" range="25-34" :::

> **Note:** You can combine the concepts of factory functions and named services, but you must ensure the signature of the factory function is the same for all named services.
