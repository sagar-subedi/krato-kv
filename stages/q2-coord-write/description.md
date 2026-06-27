# Stage Q2 · Quorum write

> Extension: Replication & Quorum · difficulty: hard

Time to make data redundant. A write must land on a **quorum** of the key's replicas before the
client is told it succeeded. That single rule — combined with quorum reads in Q3 — is what lets
Krato lose a node without losing data or serving stale reads.

## Background

For replication factor `N`, a **write quorum** `W = N/2 + 1`. If a write reaches `W` replicas and a
read consults `R` replicas with `W + R > N`, then every read is guaranteed to see at least one
replica that has the latest write. With `N=3`, `W=2`, `R=2`: any read and any write overlap on at
least one node.

The **coordinator** is the node that received the client request. It:
1. Finds the replica set (`ring.GetNodes(key, N)`).
2. Reads the current vector clock (from the primary replica) and **increments its own entry** — this
   stamps the write with causal provenance.
3. Fans the write out to *all* replicas concurrently (local engine for itself, gRPC `Set` for
   peers), passing the new clock.
4. Waits until `W` acknowledge, then returns success. (`async` consistency returns after firing,
   without waiting — see Q6.)

## Your task

1. Build `Coordinator` with `rf int`, a lazy `map[nodeID]*rpc.Client`, and
   `NewCoordinator(...)`.
2. Implement `Write(ctx, key, value, consistency) error`:
   - `nodes := ring.GetNodes(key, rf)`; if empty → `ErrNoNodes`.
   - Fetch current clock from `nodes[0]` (local or via gRPC `Get`), `Increment(c.nodeID)`.
   - Fan out with a `sync.WaitGroup`; count successes under a mutex.
   - `W = quorumSize(len(nodes), consistency)`; if `successes < W` → `ErrQuorumFailed`.
   - Use a `context.WithTimeout` (≈2s) so a dead replica can't hang the write.
3. Re-point `handlePut` / `POST /api/keys` at `coordinator.Write` (the handlers from B2 don't
   change shape — only what they call).

## Hints

- The local replica is written via `engine.SetVersioned`; remote replicas via
  `client.Set(ctx, key, value, ttlMs, clock)`.
- Count a success only when the call returns `nil`. A replica that times out simply doesn't count —
  the write still succeeds if `W` others did.
- Define `ErrNoNodes`, `ErrQuorumFailed`, `ErrNotFound` as package sentinels and map them to
  HTTP `503`/`503`/`404` in the API layer.

## How this maps to Krato

`internal/coordinator/coordinator.go` — `Coordinator`, `NewCoordinator`, `quorumSize`, `Write`,
`ConnectPeer`/`getClient`. Reproduced directly.

## Tests

See [`tests.md`](./tests.md): a 3-node cluster; a write on the coordinator must be readable from a
**different** replica (proving it actually replicated), and a write must fail when too few replicas
are up.
