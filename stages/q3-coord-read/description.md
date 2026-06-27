# Stage Q3 · Quorum read

> Extension: Replication & Quorum · difficulty: hard

A write quorum alone doesn't guarantee fresh reads — you also have to *read* from enough replicas
to be sure you've seen the latest write. This stage implements the quorum read and the vector-clock
resolution that picks the winning version when replicas return different answers.

## Background

The coordinator queries all replicas concurrently, waits for `R = N/2 + 1` responses, then chooses
the value with the **greatest** vector clock. Because `W + R > N`, the read quorum and the most
recent write quorum overlap on at least one node, so the freshest value is guaranteed to be among
the responses.

If replicas are concurrent (a genuine conflict), the comparison returns `2`; Krato keeps the
current "best" deterministically (it does not downgrade on a concurrent result), yielding
last-writer-wins-by-merge.

## Your task

Implement `Read(ctx, key, consistency) ([]byte, error)`:

1. `nodes := ring.GetNodes(key, rf)`; empty → `ErrNoNodes`.
2. Fan out `Get` to every replica concurrently (local engine for self, gRPC for peers). Collect
   `readResult{val, clock}` for each replica that **found** the key; also count total `successes`.
3. If `successes < R` → `ErrQuorumFailed`. If `R` met but **no** replica had the key →
   `ErrNotFound`.
4. Pick the winner: iterate results, replacing `best` whenever `best.clock.Compare(res.clock) < 0`.
   Return `best.val`.
5. Re-point `handleGet` / `GET /api/keys` at `coordinator.Read`.

## Hints

- Decode each replica's bytes with `DecodeVersionedValue` to get `(value, clock)`. A raw
  (un-versioned) value decodes to an empty clock and still participates.
- "Found but quorum not reached" vs "quorum reached but key absent" are different errors — keep the
  `successes` counter separate from `len(results)`.
- Use the same ≈2s `context.WithTimeout` so one slow replica can't stall the read past the quorum.

## How this maps to Krato

`internal/coordinator/coordinator.go` — `Read`, `readResult`, `quorumSize`. Reproduced directly
(the read-repair tail is added in Q4).

## Tests

See [`tests.md`](./tests.md): read the freshest value even when a stale replica exists, and enforce
the read quorum.
