# Tests · Q5 · Deletes with tombstones

## Setup

- 3-node cluster, `rf=3`, short tombstone GC grace period configurable via `--tombstone-ttl` (the
  tester sets it long, e.g. `1h`, except case 4).

## Cases

### 1. Quorum delete
- `PUT /keys/k` `v` on A; `DELETE /keys/k` on A → `200`.
- `GET /keys/k` on B → `404`.

### 2. Delete replicates as a tombstone
- After case 1, direct gRPC `Get{key:"k"}` to node C → returns a value whose decoded
  `VersionedValue.Deleted == true` (a tombstone is present, not a raw absence).

### 3. No resurrection after partition heals  ← headline
- `PUT /keys/k` `v` on A (replicates to A,B,C).
- Partition node C (tester stops delivering to C / pauses it).
- `DELETE /keys/k` on A → `200` (A,B tombstone it; quorum met).
- Heal C and trigger a read/anti-entropy: `GET /keys/k` on A → `404`, and within the convergence
  window C's direct gRPC `Get` shows the tombstone (C did **not** push its stale `v` back as the
  winner).

### 4. Tombstone GC after grace period
- With `--tombstone-ttl 1s`: delete a key, wait `>1.5s`, then assert the tombstone is physically
  gone from a replica's local store (direct gRPC `Get` → `found=false`, and `Keys{}` does not list
  it). The key still reads as `404` via the coordinator.

### 5. Re-create after delete
- After deleting `k`, `PUT /keys/k` body `v2` on A → `201`; `GET /keys/k` → `200` `v2` (a new write
  with a higher clock beats the tombstone).

## Pass condition

Cases 1, 2, 3, 5 pass; case 4 passes when GC is implemented. Case 3 is the headline: it is the bug
the current repo cannot pass.
