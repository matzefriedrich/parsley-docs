package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/matzefriedrich/parsley/pkg/bootstrap"
	"github.com/matzefriedrich/parsley/pkg/registration"
	"github.com/matzefriedrich/parsley/pkg/types"
)

const shutdownTimeout = 10 * time.Second

// shutdownContext detaches from the cancellation of ctx, which is already canceled during shutdown.
func shutdownContext(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
}

// telemetry stands for an exporter which has to be flushed last.
type telemetry struct{}

func (t *telemetry) Dispose(_ context.Context) error {
	log.Println("Flushing telemetry")
	return nil
}

func newTelemetry() *telemetry {
	return &telemetry{}
}

// database stands for a connection pool.
type database struct{}

func (d *database) Dispose(_ context.Context) error {
	log.Println("Closing database")
	return nil
}

func newDatabase() *database {
	return &database{}
}

// consumer processes messages in the background and writes to the database.
type consumer struct {
	stop context.CancelFunc
	done chan struct{}
}

func newConsumer(_ *database) *consumer {
	ctx, cancel := context.WithCancel(context.Background())
	c := &consumer{stop: cancel, done: make(chan struct{})}
	go c.run(ctx)
	return c
}

func (c *consumer) run(ctx context.Context) {
	defer close(c.done)
	<-ctx.Done() // a real consumer would receive and process messages here
}

func (c *consumer) Dispose(ctx context.Context) error {
	log.Println("Stopping consumer")
	c.stop()
	waitCtx, cancel := shutdownContext(ctx)
	defer cancel()
	select {
	case <-c.done:
		return nil
	case <-waitCtx.Done():
		log.Println("Consumer did not stop in time")
		return waitCtx.Err()
	}
}

type application struct {
	server *http.Server
}

func newApplication(_ *telemetry, _ *consumer) bootstrap.Application {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /health", func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
	})
	return &application{server: &http.Server{Addr: "localhost:5505", Handler: mux}}
}

// Run serves requests until ctx is canceled, and then waits for in-flight requests to complete.
func (a *application) Run(ctx context.Context) error {
	serveErr := make(chan error, 1)
	go func() { serveErr <- a.server.ListenAndServe() }()
	log.Println("Listening on", a.server.Addr)

	select {
	case err := <-serveErr:
		return err
	case <-ctx.Done():
	}

	log.Println("Stopping HTTP server")
	stopCtx, cancel := shutdownContext(ctx)
	defer cancel()
	if err := a.server.Shutdown(stopCtx); err != nil && !errors.Is(err, http.ErrServerClosed) {
		return err
	}
	return nil
}

func servicesModule(registry types.ServiceRegistry) error {
	registry.SetTeardownOrder("messaging", "storage", "telemetry")
	return errors.Join(
		registration.RegisterSingletonWithOptions(registry, newTelemetry, types.InLifecycleGroup("telemetry")),
		registration.RegisterSingletonWithOptions(registry, newDatabase, types.InLifecycleGroup("storage")),
		registration.RegisterSingletonWithOptions(registry, newConsumer, types.InLifecycleGroup("messaging")),
	)
}

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Restore the default signal handling, so that a second signal terminates the process
	context.AfterFunc(ctx, stop)

	if err := bootstrap.RunParsleyApplication(ctx, newApplication, servicesModule); err != nil {
		log.Fatal(err)
	}
}
