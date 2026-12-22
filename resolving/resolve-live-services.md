---
meta:
  title: Parsley - Dynamic Dependency Creation with Live Services
description: Create instances of unregistered dependencies dynamically in Parsley while leveraging existing registered services.
icon: file
label: Activating Unregistered Dependencies
order: 80
tags: [ resolving, instances ]
category:
  - Resolving
---
# Live Services: Activating Unregistered Dependencies

The `Activate` method allows you to dynamically create instances using registered services, even if the requested service type is not registered. This approach is helpful for scenarios where you need to instantiate objects on the fly with specific dependencies provided by registered services.

:::code language="golang" source="/examples/resolving-services/cmd/resolve-live-services/main.go" :::

In this example, a `Greeter` service is registered with a transient lifetime. The `Activate` method is used to create an instance of the `ouchie` struct on the fly, consuming the `Greeter` dependency within the factory function.

Parsley does not track the returned instance for [disposal](service-disposal.md); it is owned by the caller.

This is useful for use cases such as:

* **Dynamic Object Creation:** When you need to create objects that depend on registered services without having to register those objects themselves.
* **Complex Dependencies:** For scenarios where objects require a complex set of dependencies that are not straightforward to register individually.
* **Third-Party Integrations:** When integrating with third-party libraries that require on-the-fly object creation based on dynamically resolved dependencies.

The `Activate` method allows for flexible and efficient dependency injection by dynamically pulling registered instances from the resolver and injecting them into your factory function, ensuring that your dynamically created objects have the necessary dependencies.
