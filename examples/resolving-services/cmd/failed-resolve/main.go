package main

import (
	"context"
	"errors"
	"fmt"

	"github.com/matzefriedrich/parsley/pkg/registration"
	"github.com/matzefriedrich/parsley/pkg/resolving"
)

var errMigrationFailed = errors.New("schema migration failed")

type settings struct{}

func (s *settings) Dispose(_ context.Context) error {
	fmt.Println("Disposing settings")
	return nil
}

type connection struct{}

func (c *connection) Dispose(_ context.Context) error {
	fmt.Println("Closing connection")
	return nil
}

func newConnection(_ *settings) *connection {
	fmt.Println("Opening connection")
	return &connection{}
}

type repository struct{}

// newRepositoryFactory returns a constructor function which fails on the first call.
func newRepositoryFactory() func(*connection) (*repository, error) {
	attempts := 0
	return func(_ *connection) (*repository, error) {
		attempts++
		if attempts == 1 {
			return nil, errMigrationFailed
		}
		return &repository{}, nil
	}
}

func main() {

	registry := registration.NewServiceRegistry()
	_ = registration.RegisterInstance(registry, &settings{})
	_ = registration.RegisterSingleton(registry, newConnection, newRepositoryFactory())

	resolver := resolving.NewResolver(registry)
	ctx := resolving.NewScopedContext(context.Background())

	for attempt := 1; attempt <= 2; attempt++ {
		fmt.Printf("Attempt %d\n", attempt)
		_, err := resolving.ResolveRequiredService[*repository](ctx, resolver)
		if errors.Is(err, errMigrationFailed) {
			fmt.Println("Resolve failed:", errMigrationFailed)
			continue
		}
		fmt.Println("Resolved repository")
	}

	fmt.Println("Shutting down")
	_ = resolver.Shutdown(ctx)
}
