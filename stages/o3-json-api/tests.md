# Tests · O3 · Dashboard JSON API

## Setup

- 3-node cluster, `rf=3`, converged.

## Cases

### 1. /api/nodes shape
- `GET /api/nodes` → `200`; `.nodes` is an array of 3 with `ID` + `Address`; `.metrics` is present.

### 2. /api/cluster/keys lists keys per node  ← headline
- `PUT /keys/k1`, `/keys/k2` (replicate to all at rf=3).
- `GET /api/cluster/keys` → object keyed by all 3 node ids; each replica's list contains `k1` and
  `k2`.

### 3. /api/node/{id} detail
- `GET /api/node/<self-id>` → `is_self == true`, `stats.key_count >= 2`.
- `GET /api/node/<peer-id>` → `is_self == false`.

### 4. Down node degrades gracefully
- Kill node C; `GET /api/cluster/keys` still returns `200` (C's entry may be empty/absent), does not
  500.

## Pass condition

Cases 1, 2, 3 pass; case 4 best-effort.
