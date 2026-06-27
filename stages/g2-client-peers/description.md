# Stage G2 · Peer client + composition root

> Extension: Inter-Node RPC · difficulty: medium

The server half lets *others* call this node. Now build the **client** half so this node can call
others — and introduce the single place where all the pieces are wired together: the composition
root, `internal/node/app.go`.

## Background

By now the node has grown: an engine, a ring, an HTTP server, a gRPC server, and soon a
coordinator and a gossiper. Scattering that wiring across `main()` becomes unmaintainable. A
**composition root** is one type (`App`) that constructs every component, injects dependencies, and
owns the start/stop lifecycle. It is the difference between a script and an application.

You also need lazily-established, reused gRPC client connections — opening a fresh connection per
request would be slow and leak sockets.

## Your task

1. Build `rpc.Client`:
   ```go
   func NewClient(addr string) (*Client, error)
   func (c *Client) Get(ctx, key string) (value []byte, found bool, clock map[string]int64, err error)
   func (c *Client) Set(ctx, key string, value []byte, ttlMs int64, clock map[string]int64) error
   func (c *Client) Delete(ctx, key string) error
   func (c *Client) Ping(ctx, sourceID string) (string, error)
   func (c *Client) Keys(ctx) ([]string, error)
   func (c *Client) Close() error
   ```
2. Introduce `internal/node/app.go`:
   - `NewApp(cfg *config.Config) (*App, error)` constructs engine, ring (adding *self* as a node),
     gRPC server, HTTP server.
   - `Start()` launches the gRPC and HTTP listeners.
   - `Shutdown(ctx)` gracefully stops both and closes the engine.
   - `cmd/node/main.go` shrinks to: load config → `NewApp` → `Start` → wait for signal →
     `Shutdown`.
3. Seed a **static peer list** for now: parse `--seeds` into the ring as additional nodes and open
   a `rpc.Client` to each. (Dynamic membership replaces this in `cluster-membership`.)
4. Add a debug endpoint `GET /api/nodes` returning the ring's nodes (used to assert peer wiring).

## Hints

- Use `grpc.NewClient(addr, grpc.WithTransportCredentials(insecure.NewCredentials()))`.
- Store clients in a `map[nodeID]*rpc.Client` guarded by a mutex; create on first use.
- The node must add **itself** to the ring (id = `cfg.ID`, address = `advertise:grpc`) so it can be
  a replica for its own keys.

## How this maps to Krato

`internal/rpc/client.go` (`Client`) and `internal/node/app.go` (`App`, `NewApp`, `Start`,
`Shutdown`), plus `cmd/node/main.go`. The lazy client map mirrors the coordinator's `rpcConns` in
`internal/coordinator/coordinator.go` (`ConnectPeer`, `getClient`).

## Tests

See [`tests.md`](./tests.md): two nodes, and a write on one is reachable via gRPC from the tester
to the other once wired.
