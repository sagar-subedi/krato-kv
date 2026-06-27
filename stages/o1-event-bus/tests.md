# Tests · O1 · Event bus

## Setup

- 1 node (rf=1 is fine) on `<PORT>`.

## Cases

### 1. Write emits a key_op event  ← headline
- `PUT /keys/k` body `v` → `201`.
- `GET /api/events/history` → `200`, JSON array containing an event with `type == "key_op"` and
  `metadata.op == "write"` and `metadata.key == "k"`.

### 2. Read emits an event
- `GET /keys/k`; history now also contains a `key_op` with `metadata.op == "read"`.

### 3. History is bounded
- Issue more writes than `maxHistory`; `GET /api/events/history` returns at most `maxHistory`
  entries, newest retained.

### 4. Metadata shape
- A `key_op` event's metadata includes `key_hash`, `replica_nodes` (array), `consistency`, and
  `success: true`.

## Pass condition

Cases 1, 2, 4 pass; case 3 if `maxHistory` is small enough to exercise (tester sets it via flag if
supported, else best-effort).
