# Stage R2 · Replica sets

> Extension: Consistent Hashing · difficulty: medium

One owner per key is a single point of failure. For fault tolerance, every key must live on **N
nodes** (the replication factor). In this stage you extend the ring to return an ordered set of N
*distinct* replicas for a key, and expose the ring's layout to the dashboard.

## Background

The replica set for a key is found the same way as the single owner — walk clockwise from the
key's hash — but you keep walking, collecting **distinct physical nodes** until you have N of them.
Because of virtual nodes, consecutive points on the ring often belong to the same physical node, so
you must skip duplicates. The first node found is the **primary** (coordinator) for that key; the
rest are followers.

## Your task

1. `GetNodes(key string, count int) []Node` — clockwise scan from `hash(key)`, collecting distinct
   physical nodes until you have `count` (or have wrapped the whole ring). Order is significant:
   index 0 is the primary.
2. `GetSnapshot() map[uint64]string` — the full `vnodeHash → nodeID` map, for visualizing the ring.
3. `GetKeyInfo(key string, replicas int) (uint64, []string)` — the key's hash and the IDs of its
   replica set (handy for event metadata later).
4. Expose `GET /api/cluster/ring` returning the snapshot as JSON (a `{ "<hash>": "<nodeID>" }`
   object).

## Hints

- Reuse the binary-search start index from `GetNode`, then iterate forward with wraparound,
  tracking a `seen map[string]bool` of physical node IDs.
- If the ring has fewer than `count` distinct nodes, return all of them (don't loop forever) — the
  termination condition is "collected count" **or** "visited every vnode".
- JSON object keys must be strings, so format the `uint64` hash with `strconv.FormatUint(h, 10)`.

## How this maps to Krato

`internal/ring/ring.go` — `GetNodes`, `GetSnapshot`, `GetKeyInfo`; and `internal/api/server.go`
`handleGetRing`. Reproduced directly.

## Tests

See [`tests.md`](./tests.md): the probe checks replica-set size, distinctness, and primary
stability; the HTTP test checks `/api/cluster/ring` shape.
