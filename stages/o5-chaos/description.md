# Stage O5 · Chaos injection

> Extension: Observability & API · difficulty: medium

The best way to learn (and to prove) that your fault-tolerance works is to *cause* faults on
demand. Chaos mode lets you inject latency or "kill" a node at runtime through an API, then watch —
on the dashboard — the cluster detect the failure and route around it. This is chaos engineering in
miniature.

## Background

Chaos is enforced at the top of the coordinator's hot path: before serving a read/write/delete, the
node consults its `ChaosStatus`. If `Killed`, it returns an error as if it were down; if `Latency`
is set, it sleeps that long first. Toggling "killed" should also pause the node's gossip so peers
genuinely mark it dead — making the failover observable end-to-end.

## Your task

1. Add `ChaosStatus{Latency time.Duration, Killed bool}` to the coordinator with `SetChaos`,
   `GetChaos`, and `applyChaos() error` (called first in `Read`/`Write`/`Delete`).
   - `Killed` → return an error immediately.
   - `Latency > 0` → `time.Sleep(latency)` before proceeding.
2. `GET /api/chaos` → current status; `POST /api/chaos` body `{ "latency": "200ms", "killed": true }`
   → set it (`time.ParseDuration` the latency).
3. When `killed` is toggled on, call `gossip.SetEnabled(false)` so peers detect the death; toggling
   off calls `SetEnabled(true)` (which bumps generation and rejoins, per M2).
4. Emit a `node_status` event so the UI can animate it.

## Hints

- `applyChaos` must run *before* the metrics timer and ring lookup so a "killed" node behaves like a
  genuinely dead one.
- Pairing `killed` with `SetEnabled(false)` is what makes the failover real rather than cosmetic —
  without it, gossip would keep advertising the node as alive.
- Keep the latency injection per-node so you can build asymmetric, realistic scenarios.

## How this maps to Krato

`internal/coordinator/coordinator.go` — `ChaosStatus`, `SetChaos`, `GetChaos`, `applyChaos`; and
`internal/api/server.go` `handleChaos`. Reproduced directly.

## Tests

See [`tests.md`](./tests.md): a killed node fails its own ops and is detected dead by peers; latency
injection delays responses.
