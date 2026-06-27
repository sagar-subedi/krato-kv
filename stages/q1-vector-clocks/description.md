# Stage Q1 · Vector clocks

> Extension: Replication & Quorum · difficulty: hard

When a key lives on several nodes and writes can land on any of them, two replicas can disagree.
"Which value is newer?" cannot be answered with wall-clock time — clocks drift and network delays
reorder events. The principled answer is a **vector clock**: a compact summary of causality that
tells you whether one version *happened before* another, or whether they are genuinely
*concurrent* (a conflict).

## Background

A vector clock is `map[nodeID]int64`: how many writes each node has contributed to this key's
lineage. Comparing two clocks `A` and `B` yields one of four outcomes:

| Result | Meaning |
|---|---|
| `A > B` (`1`) | A descends from B — A is strictly newer |
| `A < B` (`-1`) | B descends from A |
| `A == B` (`0`) | identical |
| concurrent (`2`) | neither descends from the other — a real conflict |

Krato resolves concurrent writes with last-writer-wins **by merge** (it keeps one value and merges
the clocks), which is simple and good enough for a teaching store; production systems sometimes keep
siblings.

## Your task

1. Implement `VectorClock = map[string]int64` with:
   - `Increment(nodeID)` — bump this node's counter.
   - `Merge(other)` — take the element-wise max.
   - `Compare(other) int` — return `1 / -1 / 0 / 2` per the table.
   - `Copy()`.
2. Implement `VersionedValue{Value []byte; Clock VectorClock}` with JSON
   `EncodeVersionedValue` / `DecodeVersionedValue`. `Decode` of a non-versioned blob returns the raw
   bytes with an empty clock (so old data degrades gracefully).
3. Add `Engine.SetVersioned(key, value, clock, ttl)`:
   - Read any existing versioned value. If its clock is **strictly greater** than the incoming
     clock, **drop the write** (a stale write must not clobber newer data).
   - Otherwise `Merge` the existing clock into the incoming one and store the encoded
     `VersionedValue`.

## Hints

- `Compare` must handle keys present in one clock but not the other: a missing entry counts as `0`.
- The "drop stale write" rule (`existing.Compare(incoming) > 0 → return nil`) is what makes
  replaying writes and read-repair **idempotent and safe**.
- Keep `Get` returning the raw stored bytes (the encoded `VersionedValue`); decoding happens in the
  coordinator and `SetVersioned`.

## How this maps to Krato

`internal/store/vclock.go` (`VectorClock`, `VersionedValue`, encode/decode) and
`internal/store/engine.go` (`SetVersioned`). Reproduced directly — study the `Compare`
implementation, it is subtle.

## Tests

See [`tests.md`](./tests.md): a probe exercises `Compare`/`Merge` truth tables, and an HTTP test
proves a stale write is rejected.
