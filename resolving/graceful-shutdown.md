---
meta:
  title: "Parsley - Walkthrough: Graceful Shutdown"
description: Shut down an application cleanly on SIGTERM and dispose its services in a declared order with Parsley.
icon: file
label: "Walkthrough: Graceful Shutdown"
order: 103
tags: [ resolving, cleanup, lifetime management, guide, walkthrough, examples ]
category:
  - Resolving
---
# Walkthrough: Graceful Shutdown

This walkthrough builds an application that stops cleanly on `SIGINT` or `SIGTERM`. It consists of an HTTP server, a background consumer, a database, and a telemetry exporter. On shutdown, the following shall happen in this order:

1. The HTTP server stops accepting requests and completes the pending ones.
2. The consumer stops processing messages.
3. The database closes.
4. The telemetry exporter flushes, so that it captures everything that happened before.

The complete code is available at [examples/resolving-services/cmd/graceful-shutdown](https://github.com/matzefriedrich/parsley-docs/tree/main/examples/resolving-services/cmd/graceful-shutdown).

## Turn Signals Into Context Cancellation

`signal.NotifyContext` returns a context that is canceled when the process receives one of the given signals. Pass it to `bootstrap.RunParsleyApplication`.

:::code language="golang" source="/examples/resolving-services/cmd/graceful-shutdown/main.go" range="123-133" :::

## Return From Run

Parsley disposes services after the `Run` method of the application returns. `Run` therefore has to watch the context, stop the HTTP server, and return. The server is stopped here rather than in a `Dispose` method, so that no request is in progress when the services it uses are disposed.

:::code language="golang" source="/examples/resolving-services/cmd/graceful-shutdown/main.go" range="93-112" :::

## Do Not Use the Canceled Context for Cleanup

The context passed to `Dispose` is derived from the application context, which is already canceled at this point. Code that respects the context, such as `http.Server.Shutdown` or a database flush, would abort immediately. Derive a context that ignores the cancellation and has its own deadline:

:::code language="golang" source="/examples/resolving-services/cmd/graceful-shutdown/main.go" range="20-23" :::

The consumer uses it to wait for its goroutine to finish:

:::code language="golang" source="/examples/resolving-services/cmd/graceful-shutdown/main.go" range="49-79" :::

## Declare the Teardown Order

The module assigns each service to a [lifecycle group](lifecycle-groups.md) and declares the order of the groups.

:::code language="golang" source="/examples/resolving-services/cmd/graceful-shutdown/main.go" range="114-121" :::

The consumer depends on the database, so Parsley would dispose it first anyway. No service depends on the telemetry exporter, however. Without a declared order, its position would be determined by the order of creation alone.

## Run the Application

Start the application from the `examples/resolving-services` directory and press `Ctrl+C`:

```bash
go run ./cmd/graceful-shutdown
```

The output looks as follows (timestamps omitted):

```text
Listening on localhost:5505
Stopping HTTP server
Stopping consumer
Closing database
Flushing telemetry
```

## Things to Keep in Mind

* **Log disposal errors in `Dispose`.** `RunParsleyApplication` does not return errors from disposing services.
* **Check module errors.** `RunParsleyApplication` does not return the errors of module functions either. A failed registration surfaces only when a service cannot be resolved.
* **Stay within the grace period.** Orchestrators terminate a process that takes too long to stop. The timeouts add up, so keep their sum below the grace period.
