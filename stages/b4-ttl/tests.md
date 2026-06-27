# Tests · B4 · Key expiry (TTL)

## Setup

- 1 node on `<PORT>`, fresh db.
- Timing tolerance: assertions wait with a 500ms grace margin around expiry boundaries.

## Cases

### 1. Key with TTL expires (lazy path)  ← headline
- `PUT /keys/sess` body `tok` with header `X-TTL: 1s` → `201`.
- Immediately `GET /keys/sess` → `200`, body `tok`.
- Wait `1.5s`, then `GET /keys/sess` → `404`.

### 2. No TTL ⇒ permanent
- `PUT /keys/perm` body `v` with **no** `X-TTL` header → `201`.
- Wait `1.5s`, `GET /keys/perm` → `200`, body `v`.

### 3. Overwrite clears TTL
- `PUT /keys/k` body `a` with `X-TTL: 1s` → `201`.
- `PUT /keys/k` body `b` with **no** TTL → `201`.
- Wait `1.5s`, `GET /keys/k` → `200`, body `b` (the TTL was cleared by the second write).

### 4. TTL survives restart as absolute time
- `PUT /keys/r` body `v` with `X-TTL: 30s` → `201`.
- Restart the node (same db).
- `GET /keys/r` → `200` (still well within 30s — the clock did **not** reset).

### 5. Invalid X-TTL is treated as no TTL
- `PUT /keys/bad` body `v` with `X-TTL: not-a-duration` → `201` (write still succeeds, key is
  permanent). Wait `1.5s`, `GET` → `200`.

## Pass condition

All 5 cases pass.
