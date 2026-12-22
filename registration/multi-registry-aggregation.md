---
meta:
  title: Parsley - Multi-Registry Aggregation
description: Combine multiple service registries into a single accessor for service resolution in Parsley.
icon: file
label: Multi-Registry Aggregation
tags: [ registration, registry ]
order: 93
category:
  - Registration
---
# Multi-Registry Aggregation

In some scenarios, you may need to combine multiple service registries to resolve dependencies. Parsley provides the `NewMultiRegistryAccessor` function to aggregate several registries into a single accessor.

## Combining Registries

The `NewMultiRegistryAccessor` function takes one or more objects that implement the `types.ServiceRegistryAccessor` interface and returns a new accessor that can query all of them.

```golang
func NewMultiRegistryAccessor(registries ...types.ServiceRegistryAccessor) types.ServiceRegistryAccessor
```

When looking up a service through a multi-registry accessor, Parsley searches the registries in the order they were provided. The first registry that contains a registration for the requested service type wins.

> **Note:** A multi-registry accessor only provides read access to registrations. `resolving.NewResolver` requires a `types.ServiceRegistry`, so you cannot create a resolver from the accessor.

## Example

The following example shows how to combine two separate registries:

```golang
package main

import (
    "fmt"

    "github.com/matzefriedrich/parsley/pkg/registration"
    "github.com/matzefriedrich/parsley/pkg/types"
)

type Cache struct{}

type Database struct{}

func main() {
    registry1 := registration.NewServiceRegistry()
    _ = registration.RegisterInstance(registry1, &Cache{})

    registry2 := registry1.CreateLinkedRegistry()
    _ = registration.RegisterInstance(registry2, &Database{})

    // Aggregate registries
    accessor := registration.NewMultiRegistryAccessor(registry1, registry2)

    // Look up a registration across both registries
    _, found := accessor.TryGetSingleServiceRegistration(types.MakeServiceType[*Database]())
    fmt.Println(found)
}
```

## Use Cases

Multi-registry aggregation is useful in modular applications where different components maintain their own service registries. It also facilitates scenarios where you want to override certain service registrations by placing a specialized registry before a general one in the aggregation list.
