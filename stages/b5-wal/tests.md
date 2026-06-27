# Tests · B5 · Write-ahead log + recovery

## Setup

- 1 node on `<PORT>`, fresh `--db` and `--wal` paths in a temp dir, reused across restarts.

## Cases

### 1. WAL replay rebuilds state  ← headline
- `PUT /keys/a` body `1`, `PUT /keys/b` body `2`, `DELETE /keys/a` (all acknowledged).
- Hard-kill the process (`SIGKILL` / `Process.Kill`) — no graceful shutdown.
- **Delete the bbolt db file** but keep the WAL file.
- Start a new node with the same `--db` and `--wal`.
- `GET /keys/b` → `200` body `2`; `GET /keys/a` → `404`.
- This proves state was reconstructed from the WAL alone.

### 2. Replay order (delete wins)
- After case 1's restart, the deleted key `a` must remain absent (the `DELETE` record was
  replayed after the `SET`).

### 3. Append is synced (durability)
- `PUT /keys/durable` body `v`, receive `201`.
- Hard-kill immediately (no graceful shutdown).
- Restart (db file removed, WAL kept) → `GET /keys/durable` → `200` body `v`.

### 4. Missing WAL replays cleanly
- Start a node pointing at a non-existent `--wal` path → node boots, `GET /keys/x` → `404`
  (replay of an absent log is a no-op, not an error).

### 5. TTL preserved through replay
- `PUT /keys/t` body `v` with `X-TTL: 30s`, hard-kill, remove db, restart.
- `GET /keys/t` → `200` (expiry timestamp was logged and replayed).

## Pass condition

All 5 cases pass. Removing the db file before restart is what forces recovery to come from the WAL.
