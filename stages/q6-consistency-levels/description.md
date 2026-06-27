# Stage Q6 · Tunable consistency

> Extension: Replication & Quorum · difficulty: medium

Not every write needs the same guarantee. A financial update wants strong consistency; a "last seen
online" timestamp can be fire-and-forget. Krato exposes this as a **per-request** choice between
`quorum` (the default, strongly consistent) and `async` (low-latency, best-effort).

## Background

The only thing that changes between consistency levels is the quorum size and whether the
coordinator waits:

- **`quorum`**: `W = R = N/2 + 1`; the coordinator blocks until the quorum acks. Strong.
- **`async`**: `W = R = 1`; the coordinator fires writes at all replicas but returns after the
  local write (with a tiny grace delay), and reads return as soon as one replica answers. Fast, but
  a read may miss a very recent write.

This is the `W + R > N` knob from Q2/Q3 made user-facing.

## Your task

1. `quorumSize(nodes, consistency)` returns `1` for `"async"`, else `nodes/2 + 1`.
2. Plumb the consistency string through:
   - `/keys/{key}` reads the `X-Consistency` header (default `quorum`).
   - `/api/keys` reads the `consistency` query param (GET) / JSON field (POST), default `quorum`.
3. In `Write`, when `consistency == "async"`, do **not** `wg.Wait()` for all replicas — return
   after a short grace (`~10ms`) without enforcing `W`. In `quorum` mode, wait and enforce `W`.
4. In `Read`, `async` means `R=1`: return as soon as one replica responds.

## Hints

- An unknown/empty consistency value defaults to `quorum` — fail safe, not fast.
- Keep `async` honest: it still *attempts* all replicas (so data does propagate); it just doesn't
  *wait* or *require* a quorum.
- This stage is mostly threading a parameter you already plumbed — the value is in the tests that
  prove the two modes behave differently under failure.

## How this maps to Krato

`internal/coordinator/coordinator.go` — `quorumSize` and the `consistency != "async"` branches in
`Write`; `internal/api/server.go` — `X-Consistency` header and `consistency` param handling.
Reproduced directly.

## Tests

See [`tests.md`](./tests.md): `async` succeeds where `quorum` fails (too few replicas up), proving
the levels genuinely differ.
