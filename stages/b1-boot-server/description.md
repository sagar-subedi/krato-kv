# Stage B1 · Boot the node

> Base track · Single-Node Store · difficulty: very_easy

Every distributed system is, at its root, a single process that can start, serve requests, and
stop cleanly. Before any of the interesting distributed machinery, you need a node that boots
reliably and dies politely. That is this stage.

## Background

Krato nodes are long-running servers. In production they are started by an orchestrator (Docker,
systemd, Kubernetes) that expects two things:

1. **A predictable listen address.** The node binds an HTTP port read from configuration, not a
   hard-coded constant.
2. **Graceful shutdown.** When the orchestrator sends `SIGTERM`, the node must stop accepting new
   connections, finish in-flight requests, and exit `0` — otherwise you lose data and leak
   connections on every deploy.

You will also wire up **structured logging** (`log/slog`) now, because every later stage emits
operational logs and the tester reads them to explain failures.

## Your task

1. Read the HTTP port from the `--http` flag / `KRATO_HTTP` env var (default `8080`). A minimal
   config read is fine here; the full Viper loader comes in B6.
2. Start an `http.Server` on that port.
3. Implement `GET /health` → `200 OK` with body `ok`.
4. Initialize a `slog` JSON logger as the default logger and log one line on startup:
   `level=INFO msg="node started" http_port=<port>`.
5. On `SIGINT`/`SIGTERM`, call `server.Shutdown(ctx)` with a timeout (e.g. 5s), then exit.

## Hints

- `signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)` gives you a context
  that cancels on signal — clean and testable.
- Run `ListenAndServe` in a goroutine and block on the signal context's `Done()` channel.
- Treat `http.ErrServerClosed` from `ListenAndServe` as a normal shutdown, not an error.

## How this maps to Krato

The real composition root is `internal/node/app.go` (`App.Start` / `App.Shutdown`) and the
entrypoint is `cmd/node/main.go`. You are building a stripped-down version of those two files;
later stages grow them into the full `App`.

## Tests

See [`tests.md`](./tests.md). The tester builds your program, starts it on a random port, hits
`/health`, then sends `SIGTERM` and asserts the process exits within the shutdown window.
