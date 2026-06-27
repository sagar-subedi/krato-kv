# Tests · H2 · Tombstone GC + hardening notes

## Setup

- 3-node cluster, `rf=3`, `--tombstone-ttl 1s` (short, for the test).

## Cases

### 1. Tombstone GC'd after grace period  ← headline
- `PUT /keys/k` `v`; `DELETE /keys/k`.
- Within grace (`<1s`): a replica's direct gRPC `Get{key:"k"}` still returns a tombstone
  (`Deleted==true`).
- After `>1.5s`: that replica's direct `Get` → `found=false` and `Keys{}` does not list `k`
  (physically gone).
- Throughout, the coordinator `GET /keys/k` → `404`.

### 2. Tombstone within grace is retained
- With `--tombstone-ttl 1h`, after a delete the tombstone persists (direct `Get` shows it) — not
  GC'd early.

### 3. HARDENING.md present
- A `HARDENING.md` exists at the attempt root and mentions auth, snapshot handoff, and WAL scope.

## Pass condition

Cases 1, 2 pass; case 3 is a file-presence check.
