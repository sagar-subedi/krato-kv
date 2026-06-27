# Tests · Q4 · Read repair

## Setup

- 3-node cluster, `rf=3`. The tester uses direct gRPC `Get`/`Set` against individual replicas to
  set up divergence and to observe local state.

## Cases

### 1. Stale replica is repaired after a read  ← headline
- `PUT /keys/k` body `v2` on A (replicates to all, advanced clock).
- Directly gRPC-`Set` stale `v0` with clock `{A:1}` onto node C only (C is now behind).
- `GET /keys/k` on A → `200` `v2` (returns immediately).
- Poll node C's **direct** gRPC `Get{key:"k"}` for up to 2s → eventually `value="v2"` with the
  advanced clock. The read repaired C in the background.

### 2. Missing replica is filled
- gRPC-`Delete` key `k` on node C only (simulating a replica that never received the write).
- `GET /keys/k` on A → `200` `v2`.
- Within 2s, direct gRPC `Get` on C → `found=true` `v2`.

### 3. Repair does not block the client
- The `GET` in case 1 returns in well under the 2s repair-observation window (assert latency
  `< 500ms`).

### 4. No spurious repair when consistent
- All replicas already equal; after a read, no replica's clock changes (a best-effort assertion via
  clock equality before/after).

## Pass condition

Cases 1–3 pass.
