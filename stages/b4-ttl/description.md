# Stage B4 · Key expiry (TTL)

> Base track · Single-Node Store · difficulty: medium

Real key-value stores expire data: session tokens, caches, rate-limit counters. Add **per-key
TTL** to Krato with two complementary cleanup strategies — *lazy* (delete on read) and *active*
(a background sweeper) — exactly as Redis does.

> **Improvement over today's repo.** In the current Krato code TTL exists in the storage engine,
> but the HTTP layer never sets it (`handlePut` ignores TTL and the CLI has no `--ttl`). This
> stage wires TTL all the way through the `X-TTL` header so the feature is actually reachable by
> clients — the design the project *should* have.

## Background

A TTL is stored as an **absolute expiry timestamp**, not a duration — otherwise a restart would
reset the clock. Krato stores expiry as `int64` UnixNano in a second bucket, `krato_ttl`, keyed by
the same key.

- **Lazy expiry**: on `Get`, if `now > expiresAt`, delete the key from both buckets and report it
  as missing. This guarantees correctness even if the sweeper is behind.
- **Active expiry**: a goroutine periodically scans `krato_ttl` and deletes expired entries so
  dead keys do not accumulate when nobody reads them.

## Your task

1. Add a `krato_ttl` bucket and `SetWithTTL(key, value []byte, expiresAt int64) error`. When
   `expiresAt <= 0`, clear any existing TTL (the key becomes permanent).
2. In `Get` (and `Scan`), check the TTL bucket; if expired, delete from **both** buckets and
   return `ErrKeyNotFound`. (This makes `Get` a read-write transaction — `db.Update`.)
3. Add `Sweep()` that deletes all expired keys, and run a sweeper goroutine on a ticker
   (e.g. every 1 minute). Stop it cleanly on `Close`.
4. Wire the HTTP layer: parse the **`X-TTL`** request header on `PUT /keys/{key}` (a Go duration
   string like `30s`, `5m`). Convert it to an absolute `expiresAt` and pass it through.

## Hints

- Store the timestamp big-endian: `binary.BigEndian.PutUint64(buf, uint64(expiresAt))`.
- Convert a TTL duration to expiry at write time: `time.Now().Add(ttl).UnixNano()`.
- Parse the header with `time.ParseDuration`; an empty/invalid header means "no TTL".
- The sweeper must select on a `quit` channel so `Close` does not leak the goroutine.

## How this maps to Krato

`internal/store/store.go` (`SetWithTTL`, the TTL check in `Get`/`Scan`, `Sweep`) and
`internal/store/engine.go` (`sweeperLoop`). The `X-TTL` plumbing is the new piece you are adding
to `internal/api/server.go`'s `handlePut`.

## Tests

See [`tests.md`](./tests.md): short-TTL keys must disappear after expiry (lazy path), and a
permanent key must remain.
