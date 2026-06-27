# Tests · Q6 · Tunable consistency

## Setup

- 3-node cluster, `rf=3`.

## Cases

### 1. quorum is the default
- No header/param: `PUT /keys/k` then `GET /keys/k` behave as the quorum tests in Q2/Q3.

### 2. async write succeeds below quorum  ← headline
- Stop nodes B and C (only A up).
- `PUT /keys/ak` body `v` with `X-Consistency: async` → `201` (W=1, no quorum required).
- For contrast, `PUT /keys/qk` with `X-Consistency: quorum` → `503` (W=2 not met).

### 3. async read returns from one replica
- With only A up, `GET /keys/ak?consistency=async` → `200` `v` (R=1).
- `GET /keys/ak?consistency=quorum` → `503`.

### 4. /api/keys honors the field/param
- `POST /api/keys` `{"key":"jk","value":"jv","consistency":"async"}` with B,C down → `201`.
- `GET /api/keys?key=jk&consistency=async` → `200` `.value=="jv"`.

### 5. async still propagates
- Bring B and C back up; after a moment, `GET /keys/ak?consistency=quorum` → `200` `v`
  (the async write did reach the other replicas, it just didn't wait).

## Pass condition

Cases 1–4 pass. Case 2's contrast (async `201` vs quorum `503` under the same failure) is the proof.
