# Tests · Q3 · Quorum read

## Setup

- 3-node cluster, `rf=3`. The tester can inject a **stale** version onto one replica via direct
  gRPC `Set` with a low clock to simulate divergence.

## Cases

### 1. Read-your-write through the coordinator
- `PUT /keys/k` body `v1` on A → `201`.
- `GET /keys/k` on B → `200` body `v1`.

### 2. Freshest version wins  ← headline
- `PUT /keys/k` body `v1` on A (clock advances).
- `PUT /keys/k` body `v2` on A again (clock advances further).
- Directly gRPC-`Set` a *stale* `v0` with clock `{A:1}` onto node C only.
- `GET /keys/k` on B → `200` body `v2` (the stale `v0` on C must not win).

### 3. Read quorum enforced
- Stop B and C (only A up). `GET /keys/k` on A → `503` (`ErrQuorumFailed`, 1 < R=2).

### 4. Quorum met, key absent ⇒ 404
- With ≥2 nodes up and a never-written key, `GET /keys/ghost` → `404` (`ErrNotFound`), not `503`.

### 5. async consistency reads from one
- `GET /keys/k?consistency=async` (or `X-Consistency: async`) succeeds with only 1 replica up
  (R=1). (Fully specified in Q6; included here as a forward check if implemented.)

## Pass condition

Cases 1–4 pass. Case 2 is the proof that vector-clock resolution works.
