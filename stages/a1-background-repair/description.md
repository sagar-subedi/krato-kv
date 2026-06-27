# Stage A1 · Background repair loop

> Extension: Anti-Entropy · difficulty: medium

Read repair only fixes keys that someone happens to read. Keys that are written once and never read
again can stay divergent forever after a transient failure. **Anti-entropy** is the safety net: a
background process that continuously reconciles replicas regardless of client traffic. It is the
third and final consistency mechanism, after quorum writes and read repair.

## Background

The classic anti-entropy approach is a periodic comparison of replica contents. Krato's
implementation is intentionally simple: every interval, a node scans its local keys and, for each
key it should hold, pushes its version to the *other* replicas via `Set`. Because `SetVersioned`
drops stale writes (Q1), pushing a version a peer already has (or has a newer copy of) is a safe
no-op — the vector clock decides. Over time this drives all replicas to agree.

(Production systems optimize this with Merkle trees so they only transfer differing ranges; that's
a great stretch goal but out of scope here.)

## Your task

1. Build `AntiEntropy{coordinator, interval, quit}` with `NewAntiEntropy(coord, interval)`,
   `Start()`, `Stop()`.
2. `run()` (called each tick):
   - Scan local keys (`engine.Scan(nil)`).
   - For each key, compute its replica set (`ring.GetNodes(key, rf)`).
   - For every replica that isn't self, push the local `(value, clock)` via the coordinator's
     `RepairKey(ctx, nodeID, key, value, clock)` (a thin gRPC `Set`).
3. Add `Coordinator.RepairKey(...)`.
4. Wire `AntiEntropy.Start()` into the composition root; `Stop()` in shutdown.

## Hints

- Keep the interval modest (the repo uses ~30s); the tester will use a short one.
- Decode the local stored bytes to get the clock before pushing, so the receiver can compare.
- This loop should be cheap and interruptible — select on `quit` so shutdown is clean.

## How this maps to Krato

`internal/replication/antientropy.go` (`AntiEntropy`, `Start`, `Stop`, `loop`, `run`) and
`internal/coordinator/coordinator.go` (`RepairKey`). Reproduced directly.

## Tests

See [`tests.md`](./tests.md): a replica that missed a write and is *never read* still converges
purely from the background loop.
