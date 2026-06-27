# Tests · Q2 · Quorum write

## Setup

- **3-node** cluster, `rf=3`, all seeded to each other, ~2s to converge.
- The tester can read a replica's *local* copy via gRPC `Get` (bypassing the coordinator) to prove
  replication actually happened.

## Cases

### 1. Write replicates to peers  ← headline
- `PUT /keys/rk` body `rv` on node A (the coordinator) → `201`.
- Via direct gRPC `Get{key:"rk"}` to node B and node C → both return `found=true`, `value="rv"`.
  (At rf=3 every node is a replica, so all three hold it.)

### 2. Write carries an incremented clock
- After case 1, the gRPC `GetResponse.vector_clock` on node B is non-empty and contains an entry
  for the coordinator node's id with value `>= 1`.

### 3. Quorum still met with one node down
- Stop node C. `PUT /keys/rk2` body `v2` on node A → `201` (2 of 3 ≥ W=2).
- gRPC `Get` on node B → `found=true`.

### 4. Write fails without quorum
- Stop nodes B **and** C (only A up). `PUT /keys/rk3` on A → `503` (`ErrQuorumFailed`; 1 < W=2).

### 5. No replicas ⇒ 503
- (Edge) With an empty ring / unknown placement, the coordinator returns `ErrNoNodes` → `503`.

## Pass condition

Cases 1–4 pass. Case 1 is the proof of replication; case 4 proves quorum is actually enforced.
