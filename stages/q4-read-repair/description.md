# Stage Q4 · Read repair

> Extension: Replication & Quorum · difficulty: medium

When a quorum read discovers that some replicas are behind, it would be wasteful to throw that
knowledge away. **Read repair** uses the read path to opportunistically heal stale replicas: after
returning the winning value to the client, the coordinator pushes that value to any replica that
was stale or missing it — in the background, off the client's critical path.

## Background

Read repair is the cheapest of Krato's three consistency mechanisms (the others being quorum writes
and the anti-entropy sweeper in the next extension). It costs nothing extra to *detect* staleness —
you already gathered every replica's clock during the read — so repairing it is nearly free and
keeps frequently-read keys consistent without any background scanning.

## Your task

Extend `Read` (after the winner is chosen, before returning):

1. For each replica result whose clock is **strictly less** than the winner's
   (`best.clock.Compare(res.clock) > 0`), spawn a goroutine that writes the winning
   `(value, clock)` back to that replica:
   - local replica → `engine.SetVersioned(key, best.val, best.clock, 0)`
   - remote replica → `client.Set(context.Background(), key, best.val, 0, best.clock)`
2. Do **not** block the client response on these repairs — fire and forget.
3. Because `SetVersioned` drops stale writes (Q1), repair is safe even if it races with a newer
   write: the newer clock wins.

## Hints

- Use `context.Background()` for the repair RPC, not the request context — the request may be
  cancelled the instant you return to the client, which would abort the repair.
- Track which replica index produced the winner so you don't "repair" the source.
- Replicas that returned *not found* are also stale (clock `{}` < winner) and get repaired — that's
  how a replica that missed a write catches up on the next read.

## How this maps to Krato

`internal/coordinator/coordinator.go` — the read-repair loop at the end of `Read` (the
`go func(targetNode ring.Node){...}` block). Reproduced directly.

## Tests

See [`tests.md`](./tests.md): make a replica stale, read the key, then prove that replica's *local*
copy has been upgraded.
