# Stage O3 · Dashboard JSON API

> Extension: Observability & API · difficulty: easy

The dashboard needs a handful of read-only JSON endpoints to render cluster topology and per-node
detail. You've already built the data (ring, metrics, gossip, engine) — this stage exposes it in
the shapes the frontend expects.

## Background

These endpoints are pure projections over state you already have. Keeping them thin and stable lets
the frontend evolve independently. They are also what the tester and CLI use to introspect a
running cluster.

## Your task

Implement:

1. `GET /api/nodes` → `{ "nodes": [{ "ID":.., "Address":.. }, ...], "metrics": <snapshot> }`
   (ring's `GetAllNodes()` + `metrics.GetSnapshot()`).
2. `GET /api/cluster/keys` → `{ "<nodeID>": ["key1", "key2", ...] }` — fan out a `Keys` scan to
   every node (local + gRPC) and collect per-node key lists (`coordinator.ListClusterKeys`).
3. `GET /api/node/{id}` → per-node detail: `{ status, stats:{key_count, db_size}, is_self }`
   (`coordinator.GetNodeDetails`).

## Hints

- `ListClusterKeys` runs the per-node scans concurrently and keyed by node id; a node that's down
  contributes an empty list rather than failing the whole call.
- `is_self` is `id == coordinator.NodeID()`.
- These are all `GET`; return `405` for other methods if you like, but the dashboard only does GET.

## How this maps to Krato

`internal/api/server.go` — `handleGetNodes`, `handleGetClusterKeys`, `handleNodeDetails`; and
`internal/coordinator/coordinator.go` — `ListClusterKeys`, `GetNodeDetails`. Reproduced directly.

## Tests

See [`tests.md`](./tests.md): shapes and cross-node key visibility on a small cluster.
