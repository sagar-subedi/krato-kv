# Stage Q5 · Deletes with tombstones

> Extension: Replication & Quorum · difficulty: hard

This is the stage where the course deliberately teaches a **better design than today's Krato**.
Naive distributed delete is a trap: if you simply remove a key from each replica, a replica that
was offline during the delete will, on rejoining, *resurrect* the key by replicating its old copy
back to everyone. The fix is a **tombstone** — a delete is not an absence, it's a special version
that says "deleted at clock X", and it propagates and wins by the exact same vector-clock rules as
any other write.

> **Why this differs from the repo.** Krato today does hard deletes (`engine.Delete` drops the
> key), and the *Known Limitations* section of the spec calls out resurrection as an unsolved bug.
> You are going to solve it.

## Background

A tombstone is a `VersionedValue` with a `Deleted bool` flag (and a `DeletedAt` timestamp for GC).
- A delete becomes a `SetVersioned` of a tombstone with an incremented clock.
- Reads treat "winning version is a tombstone" as **not found**.
- Replication, quorum, and read-repair all work unchanged — a tombstone is just a version. A
  resurrecting replica's old value has a *lower* clock than the tombstone, so the tombstone wins
  and the key stays deleted.
- Tombstones can't live forever (they'd leak storage), so a background GC removes tombstones older
  than a **grace period** that comfortably exceeds the worst-case partition/anti-entropy window.

## Your task

1. Extend `VersionedValue` with `Deleted bool` and `DeletedAt int64` (UnixNano).
2. `Coordinator.Delete(ctx, key, consistency)`:
   - Fetch + increment the clock (like `Write`).
   - Fan out a **tombstone** write (`Deleted:true`, `DeletedAt:now`) to all replicas, requiring a
     write quorum. Reuse the `Write` fan-out machinery.
3. `Read`: if the resolved winner has `Deleted == true`, return `ErrNotFound`.
4. `engine.Get` used internally still returns the tombstone bytes (so the coordinator can resolve
   it); only the coordinator interprets the flag.
5. Add a GC pass (a ticker, or fold into the sweeper) that hard-removes tombstones whose
   `DeletedAt` is older than the grace period (e.g. 1h; tunable).

## Hints

- Keep `DELETE /keys/{key}` and the API shape identical — only the coordinator's behavior changes.
- A tombstone must still be returned by gRPC `Get` with its clock, or read-repair can't propagate
  the deletion to a lagging replica.
- Set the grace period >> anti-entropy interval, so a partitioned replica is guaranteed to learn of
  the tombstone before it is GC'd.

## How this maps to Krato

Builds on `internal/coordinator/coordinator.go` `Delete` and `internal/store/vclock.go`. **This is
net-new design** relative to the current repo's hard-delete; `solutions/go/q5-delete-tombstones`
documents the diff from the existing `Delete`.

## Tests

See [`tests.md`](./tests.md): the headline test partitions a replica across a delete and proves the
key does **not** resurrect.
