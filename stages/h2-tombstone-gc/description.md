# Stage H2 · Tombstone GC + hardening notes

> Extension: Production Hardening · difficulty: medium

This stage finalizes the tombstone garbage collector you sketched in Q5 and walks through the
remaining production gaps so you understand the boundaries of what you've built.

## Background

Tombstones (Q5) fix resurrection but, left forever, they leak storage — a high-churn keyspace would
accumulate dead markers indefinitely. GC removes tombstones once they are *safely* past the window
in which any partitioned replica could still need them. The grace period must exceed the maximum
time a node can be partitioned and still rejoin (bounded by your failure-detection + anti-entropy
behavior).

## Your task

1. Implement the tombstone GC pass properly (if you stubbed it in Q5):
   - A ticker scans local versioned values; any with `Deleted == true` and
     `now - DeletedAt > graceperiod` is hard-removed from the store.
   - Grace period is configurable (`--tombstone-ttl`, default e.g. 1h) and must be `>>` the
     anti-entropy interval and dead-timeout.
2. Write a short `HARDENING.md` documenting the remaining limitations and *why* they're acceptable
   for a teaching system, with a suggested fix for each:
   - **No auth** — every endpoint is open. Fix: an API token middleware / mTLS for gRPC.
   - **No snapshot handoff on join** — a new replica back-fills only via anti-entropy, which is slow
     for large datasets. Fix: stream a bbolt snapshot to a joining node.
   - **Single-writer WAL / no cross-node WAL** — acceptable; each node is independently durable.

## Hints

- Make GC safe under concurrent reads: removing a tombstone the coordinator already treats as
  "not found" is invisible to clients.
- Don't GC a tombstone that anti-entropy might still need to propagate — that's exactly what the
  grace period protects.

## How this maps to Krato

Completes the Q5 design. The hardening notes correspond to the *Known Limitations* section of the
project spec; this stage turns them from surprises into documented, bounded trade-offs.

## Tests

See [`tests.md`](./tests.md): a tombstone past its grace period is physically gone; one within it
remains.
