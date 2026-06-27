# Stage O2 · Metrics + Prometheus

> Extension: Observability & API · difficulty: medium

Events tell you *what* happened; metrics tell you *how the system is performing*. This stage adds
latency tracking with percentiles plus a Prometheus endpoint so Krato plugs into standard
monitoring.

## Background

Two kinds of measurement:
- **Application metrics** (`internal/observe/metrics.go`): a rolling window of request latencies
  from which you compute P50/P99 and throughput, plus a key count. The dashboard reads these from
  `/api/nodes`.
- **Prometheus metrics**: a `krato_ops_total{op=...}` counter exposed at `/metrics` in the standard
  text format, for scraping.

Percentiles matter more than averages in distributed systems: a P99 of 2s means 1% of users have a
terrible time even if the average looks fine.

## Your task

1. Build `Metrics` with `RecordRequest(latency)`, `UpdateKeyCount(n)`, and
   `GetSnapshot() MetricsSnapshot` returning `{RequestCount, P50, P99, KeyCount, StartTime,
   Uptime}`.
   - Keep the last ~1000 latencies; compute P50/P99 by sorting a copy.
   - `RequestCount` via `atomic`.
2. Call `RecordRequest(time.Since(start))` in the coordinator's `Read`/`Write`/`Delete`, and
   `UpdateKeyCount(engine.Count())` after writes.
3. Register a Prometheus `CounterVec` `krato_ops_total` with an `op` label; increment it in the API
   handlers; serve `promhttp.Handler()` at `/metrics`.

## Hints

- Compute percentiles on a **copy** of the latency slice so concurrent records don't race the sort.
- P99 index ≈ `int(0.99 * len)`, clamped.
- `prometheus.MustRegister` in an `init()`; the registration is process-global.

## How this maps to Krato

`internal/observe/metrics.go` (`Metrics`, `MetricsSnapshot`, `GetSnapshot`) and the `opsTotal`
counter + `/metrics` handler in `internal/api/server.go`. Reproduced directly.

## Tests

See [`tests.md`](./tests.md): `/metrics` exposes `krato_ops_total`, and `/api/nodes` reports a
request count and percentiles after traffic.
