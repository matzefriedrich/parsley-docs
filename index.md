---
meta:
  title: Parsley - Learn about the Parsley dependency injection framework for Go and its key features
description: Learn about the Parsley library and its key features.
icon: home
tags: [ guide ]
order: 2000
category:
  - Introduction
---
# Welcome to Parsley

Parsley is an easy-to-use, reflection-based dependency injection package that fits seamlessly into any Go application. It bridges the gap between dependency configuration and service activation, providing automated lifetime management and a clean, organized way to handle dependencies.

## Key Features

### Type Registration & Resolution

- **Constructor Functions:** [Register types via constructor functions](registration/register-constructor-functions.md) and automatically inject dependencies into constructors.
- **Resolve by Type:** Support for both interfaces and pointer types.
- **Safe Casting:** Use `ResolveRequiredService[T]` for type-safe resolutions.
- **Lifetime Management:** [Register types with singleton, scoped, or transient lifetimes](resolving/lifetime-scopes.md).
- **Service Cleanup:** [Automatically dispose singleton and scoped services](resolving/service-disposal.md) implementing the `Disposable` interface during application shutdown or scope disposal. [Services constructed by a failed resolve operation](resolving/failed-resolve-cleanup.md) are disposed immediately.
- **Lifecycle Groups:** [Declare the teardown order of services](resolving/lifecycle-groups.md) independently of the resolution order.
- **Graceful Shutdown:** [Stop an application cleanly on `SIGTERM`](resolving/graceful-shutdown.md) and dispose its services in order.
- **Validate Service Registrations:** Parsley now includes [built-in validation for service registrations](advanced-features/service-registration-validation.md) to prevent runtime errors due to missing or circular dependencies.

### Advanced Registrations

- **Modular Registrations:** [Bundle registrations into modules](registration/register-module.md) for cleaner organization.
- **Lazy Loading:** [Dependencies are injected only when needed](resolving/resolve-lazy-proxy.md) using `Lazy[T]`.
- **Custom Factories:** [Define custom factory functions](registration/register-factory-functions.md) for dynamic resolution.
- **Provide Service Instances to the Resolver:** [Provide service instances to the resolver](resolving/resolve-with.md) that cannot be automatically constructed.

### Multiple Registrations

- **Named Services:** [Register and resolve multiple services for the same interface](registration/register-named-services.md).
- **Service Lists:** [Resolve services as a list](registration/register-lists.md).

### Proxy & Mocking Support

- **Proxy Services:** [Generate proxies as drop-in replacements with method interception](advanced-features/generate-proxy-services.md).
- **Mock Generation:** [Create configurable mocks](advanced-features/generate-mocks.md) to enhance testing.

Want to know more? Read on to discover how Parsley can enhance your Go application's architecture and maintainability.
