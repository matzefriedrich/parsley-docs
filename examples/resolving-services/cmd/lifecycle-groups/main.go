package main

import (
	"context"
	"fmt"

	"github.com/matzefriedrich/parsley/pkg/registration"
	"github.com/matzefriedrich/parsley/pkg/resolving"
	"github.com/matzefriedrich/parsley/pkg/types"
)

type database struct{}

func (d *database) Dispose(_ context.Context) error {
	fmt.Println("Closing database")
	return nil
}

func newDatabase() *database {
	return &database{}
}

type messageConsumer struct{}

func (c *messageConsumer) Dispose(_ context.Context) error {
	fmt.Println("Stopping message consumer")
	return nil
}

func newMessageConsumer() *messageConsumer {
	return &messageConsumer{}
}

func main() {

	registry := registration.NewServiceRegistry()

	// Assign services to lifecycle groups
	storage := registration.InGroup(registry, "storage")
	_ = registration.RegisterSingleton(storage, newDatabase)
	_ = registration.RegisterSingletonWithOptions(registry, newMessageConsumer, types.InLifecycleGroup("messaging"))

	// Declare the teardown order before the resolver is created
	registry.SetTeardownOrder("messaging", "storage")

	resolver := resolving.NewResolver(registry)
	ctx := resolving.NewScopedContext(context.Background())

	// The database is resolved last and would be disposed first without a teardown order
	_, _ = resolving.ResolveRequiredService[*messageConsumer](ctx, resolver)
	_, _ = resolving.ResolveRequiredService[*database](ctx, resolver)

	if err := resolver.Shutdown(ctx); err != nil {
		panic(err)
	}
}
