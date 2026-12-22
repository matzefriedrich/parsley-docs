package main

import (
	"context"
	"fmt"

	"github.com/matzefriedrich/parsley/pkg/registration"
	"github.com/matzefriedrich/parsley/pkg/resolving"
	"github.com/matzefriedrich/parsley/pkg/types"
)

type transaction struct{}

func (t *transaction) Dispose(_ context.Context) error {
	fmt.Println("Committing transaction")
	return nil
}

func newTransaction() *transaction {
	return &transaction{}
}

type outbox struct{}

func (o *outbox) Dispose(_ context.Context) error {
	fmt.Println("Flushing outbox")
	return nil
}

func newOutbox() *outbox {
	return &outbox{}
}

// persistenceModule does not know about lifecycle groups; the caller assigns one.
func persistenceModule(registry types.ServiceRegistry) error {
	return registration.RegisterScoped(registry, newTransaction)
}

func main() {

	registry := registration.NewServiceRegistry()
	_ = registration.InGroup(registry, "persistence").RegisterModule(persistenceModule)
	_ = registration.RegisterScopedWithOptions(registry, newOutbox, types.InLifecycleGroup("messaging"))
	registry.SetTeardownOrder("messaging", "persistence")

	resolver := resolving.NewResolver(registry)

	// Each request gets its own scope with the declared teardown order
	ctx := resolving.NewScopedContextWithOptions(context.Background(),
		resolving.WithTeardownOrder(registry.GetTeardownOrder()...))

	_, _ = resolving.ResolveRequiredService[*outbox](ctx, resolver)
	_, _ = resolving.ResolveRequiredService[*transaction](ctx, resolver)

	if err := resolving.DisposeScope(ctx); err != nil {
		fmt.Println(err)
	}
}
