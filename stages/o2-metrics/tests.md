# Tests · O2 · Metrics + Prometheus

## Setup

- 1 node on `<PORT>`.

## Cases

### 1. Prometheus endpoint  ← headline
- Issue a few writes/reads.
- `GET /metrics` → `200`, body contains `krato_ops_total` and a line like
  `krato_ops_total{op="write"} N` with `N >= 1`.

### 2. Counter increments per op type
- Record `krato_ops_total{op="read"}`; do 3 more reads; the counter increased by 3.

### 3. Snapshot reports activity
- After traffic, `GET /api/nodes` → `metrics.request_count > 0`, and `p50`/`p99` present
  (non-negative durations).

### 4. Key count tracked
- After `PUT`ing 5 distinct keys, `metrics.key_count >= 5` in `/api/nodes`.

### 5. Uptime advances
- Two `/api/nodes` snapshots a second apart show a non-decreasing `uptime`.

## Pass condition

Cases 1, 2, 3 pass; 4, 5 best-effort depending on snapshot fields.
