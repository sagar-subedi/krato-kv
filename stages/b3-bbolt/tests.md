# Tests · B3 · Persist with bbolt

## Setup

- 1 node on `<PORT>`, with `--db <TMPDIR>/krato.db` (the tester picks a fresh temp dir and reuses
  it across the restart in case 1).

## Cases

### 1. Survives restart  ← headline
- `PUT /keys/persist` body `value-1` → `201`.
- Stop the node (graceful `SIGTERM`).
- Start a **new** node process with the **same** `--db` path.
- `GET /keys/persist` → `200`, body equals `value-1`.

### 2. Still passes B2 contract
- Re-run B2 cases 1–6 against the persistent store (round-trip, 404, delete, JSON API,
  cross-API). All must pass.

### 3. Delete is durable
- `PUT /keys/d` body `x`, then `DELETE /keys/d` → `200`.
- Restart node (same db).
- `GET /keys/d` → `404`.

### 4. Fresh db starts empty
- Start a node with a brand-new `--db` path.
- `GET /keys/anything` → `404`.

## Pass condition

All 4 cases pass. The restart in case 1 is the proof of persistence — an in-memory map cannot pass
it.
