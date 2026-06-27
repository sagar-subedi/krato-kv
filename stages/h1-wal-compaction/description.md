# Stage H1 · Snapshot + WAL compaction

> Extension: Production Hardening · difficulty: hard

Your write-ahead log (B5) grows forever: every write appends a record, and replay time grows with
it. A node that's been up for months would take ages to restart. Production WAL-based systems solve
this with **snapshotting and compaction** — periodically persist a checkpoint of current state and
truncate the log up to that point.

> **Improvement over today's repo.** The *Known Limitations* call out "WAL grows unboundedly" as
> unsolved. This stage fixes it.

## Background

Since bbolt is already a durable, on-disk snapshot of current state, the WAL's only job is to
capture writes that happened since the last bbolt sync. Compaction can therefore be simple:
periodically (or when the WAL exceeds a size threshold) ensure bbolt is synced, then **truncate the
WAL** and start a fresh segment. On restart, replay only the live segment. The invariant to protect:
never truncate a WAL record whose write isn't durably in bbolt.

## Your task

1. Track WAL size (bytes written since last compaction).
2. Add a compaction trigger: a ticker and/or a size threshold (e.g. 8MB).
3. `Compact()`:
   - Ensure all applied writes are durable in bbolt (bbolt commits per `Update`, so this is mostly
     a barrier/sync).
   - Atomically rotate the WAL: create a new empty segment, then remove the old one (write the new,
     fsync the dir, swap, delete old — order matters for crash safety).
4. Replay logic now reads the current (post-compaction) segment.

## Hints

- The safe rotation order: (1) confirm store durability, (2) open/rename to a new active segment,
  (3) only then delete the old one. A crash between steps must never lose un-applied records.
- Guard compaction against concurrent appends with the WAL mutex.
- Keep it observable: log `msg="wal compacted" bytes_freed=..`.

## How this maps to Krato

**Net-new** relative to the repo (the current `WAL` only appends). It extends
`internal/store/wal.go` and `internal/store/engine.go`. `solutions/go/h1-wal-compaction` sketches
the additions.

## Tests

See [`tests.md`](./tests.md): drive enough writes to trigger compaction, confirm the WAL file
shrinks, and confirm a restart still recovers all data.
