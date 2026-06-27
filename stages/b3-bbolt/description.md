# Stage B3 · Persist with bbolt

> Base track · Single-Node Store · difficulty: easy

A KV store that forgets everything on restart is a cache, not a database. Swap your in-memory map
for **bbolt**, an embedded, file-backed B+tree, so data survives process restarts. Crucially, you
will hide it behind a `Store` interface — the seam that lets the tester (and you) reason about
storage independently of the rest of the node.

## Background

[bbolt](https://github.com/etcd-io/bbolt) is a single-file, transactional key-value store used by
etcd and many Go databases. Keys and values are `[]byte`. Data lives in **buckets**; Krato uses a
bucket named `krato_kv` for values (a second `krato_ttl` bucket arrives in B4).

All reads and writes happen inside transactions:
- `db.Update(func(tx) error { ... })` — read-write, committed atomically.
- `db.View(func(tx) error { ... })` — read-only.

A subtlety bbolt newcomers hit: a value returned by `bucket.Get` is **only valid inside the
transaction**. You must copy it before returning.

## Your task

1. Define the interface:
   ```go
   type Store interface {
       Get(key []byte) ([]byte, error)
       Set(key, value []byte) error
       Delete(key []byte) error
       Scan(prefix []byte) (map[string][]byte, error)
       Count() (int, error)
       Close() error
   }
   ```
2. Implement `BoltStore` with `NewBoltStore(path string) (*BoltStore, error)` that opens the db
   (with a 1s open timeout) and creates the `krato_kv` bucket if absent.
3. `Get` returns `ErrKeyNotFound` (a package sentinel) when the key is absent; **copy** the value
   out of the transaction.
4. Wire your B2 handlers to a `BoltStore` instead of the map. A `404` now corresponds to
   `errors.Is(err, ErrKeyNotFound)`.
5. The db path comes from `--db` / `KRATO_DB` (default `krato.db`).

## Hints

- `bbolt.Open(path, 0600, &bbolt.Options{Timeout: time.Second})`.
- Create buckets once in `NewBoltStore` via `tx.CreateBucketIfNotExists`.
- `Count` can use `bucket.Stats().KeyN`.
- `Scan(prefix)` uses a cursor: `c.Seek(prefix)` then iterate while `bytes.HasPrefix(k, prefix)`.

## How this maps to Krato

`internal/store/store.go` — the `Store` interface and `BoltStore` are reproduced almost verbatim.
(The real `Get` uses `db.Update` rather than `View` because it lazily deletes expired keys; you
will add that in B4.)

## Tests

See [`tests.md`](./tests.md): the headline assertion **restarts the process** and checks the value
is still there.
