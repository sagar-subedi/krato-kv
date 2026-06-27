# Stage B5 · Write-ahead log + recovery

> Base track · Single-Node Store · difficulty: medium

bbolt already commits transactions to disk, so why add a write-ahead log? Because the WAL is the
foundation for the *distributed* durability story later: a sequential, append-only record of every
mutation that you can replay, ship to peers, or compact. In this stage you put a WAL in front of
every write and prove that replaying it rebuilds state.

## Background

A **write-ahead log** records each mutation *before* it is applied, as a length-prefixed,
append-only sequence of records. On startup you replay the log from the beginning, re-applying
each record, so the store is reconstructed even if the main file was a step behind.

Krato's WAL record is a JSON `LogEntry`:
```go
type LogEntry struct {
    Op        Operation `json:"op"`         // "SET" | "DELETE"
    Key       []byte    `json:"key"`
    Value     []byte    `json:"value,omitempty"`
    ExpiresAt int64     `json:"expires_at,omitempty"`
}
```
written as `[4-byte little-endian length][json bytes]`. The append is followed by `file.Sync()` so
an acknowledged write is durable even if power is lost immediately after.

## Your task

1. Implement a `WAL` with:
   - `NewWAL(path)` — open the file `O_APPEND|O_CREATE|O_WRONLY`.
   - `Append(entry LogEntry) error` — marshal, write 4-byte length prefix + payload, then
     `Sync()`. Guard with a mutex.
   - `ReplayWAL(path, applyFn func(LogEntry) error) error` — read records until EOF, calling
     `applyFn` for each. A missing file replays as a no-op.
2. Build an `Engine` that owns a `BoltStore` **and** a `WAL`:
   - `NewEngine(dbPath, walPath)` opens both, then **replays the WAL into the store** before
     returning.
   - `Set`/`SetWithTTL`/`Delete` append to the WAL first, then apply to the store.
   - Move the sweeper goroutine onto the `Engine`.
3. Point the HTTP handlers at the `Engine` instead of the raw `BoltStore`.
4. WAL path comes from `--wal` / `KRATO_WAL` (default `krato.wal`).

## Hints

- Use `io.ReadFull` to read the length prefix and the payload; treat `io.EOF` on the prefix read
  as a clean end of log.
- `Append` must `Sync` — without it the durability test can fail under abrupt termination.
- Replay order matters: apply entries in the order written (a later `DELETE` must win over an
  earlier `SET`).

## How this maps to Krato

`internal/store/wal.go` (`WAL`, `LogEntry`, `ReplayWAL`) and `internal/store/engine.go`
(`NewEngine` replay + `sweeperLoop`). These are reproduced very closely.

## Tests

See [`tests.md`](./tests.md). The headline test corrupts/loses the bbolt file's freshness by
killing the process abruptly and proves the WAL replay restores acknowledged writes.
